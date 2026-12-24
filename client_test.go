package klaracase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// newTestClient starts a server with the handler and returns a client that does not sleep.
func newTestClient(t *testing.T, h http.HandlerFunc, opts ...Option) (*Client, *[]time.Duration) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	var mu sync.Mutex
	slept := &[]time.Duration{}
	base := []Option{
		WithBaseURL(srv.URL + "/api/v1"),
		withSleep(func(ctx context.Context, d time.Duration) error {
			mu.Lock()
			*slept = append(*slept, d)
			mu.Unlock()
			return ctx.Err()
		}),
	}
	c, err := New("klc_test_token", append(base, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return c, slept
}

func writeProblem(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("X-Klaracase-Api-Release", "0.95.0")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func fixture(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", rel))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestBackoffStaysInsideTheCap(t *testing.T) {
	for n := range 12 {
		ceiling := min(8*time.Second, 500*time.Millisecond<<n)
		var max time.Duration
		for range 300 {
			d := backoff(n)
			if d < 0 || d > ceiling {
				t.Fatalf("backoff(%d) = %v, want between 0 and %v", n, d, ceiling)
			}
			max = max2(max, d)
		}
		if max == 0 {
			t.Fatalf("backoff(%d) never left zero: no jitter", n)
		}
	}
}

func max2(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}

func TestConstructionErrors(t *testing.T) {
	cases := map[string][]Option{
		"negative retries": {WithMaxRetries(-1)},
		"negative timeout": {WithTimeout(-time.Second)},
		"nil http client":  {WithHTTPClient(nil)},
		"bad base url":     {WithBaseURL("not a url")},
		"ftp base url":     {WithBaseURL("ftp://klaracase.de/api/v1")},
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := New("klc_test_token", opts...)
			var cfg *ConfigurationError
			if !errors.As(err, &cfg) {
				t.Fatalf("got %v, want *ConfigurationError", err)
			}
			base, ok := AsError(err)
			if !ok || base.Code != CodeConfiguration || base.Status != 0 || base.Detail != cfg.Message {
				t.Errorf("AsError must find the configuration problem, got %+v, %v", base, ok)
			}
		})
	}
	if _, err := New("has space"); err == nil || strings.Contains(err.Error(), "has space") {
		t.Errorf("a token with whitespace must be refused without echoing it, got %v", err)
	}
}

func TestEnvTokenWhitespaceIsTrimmed(t *testing.T) {
	t.Setenv(EnvToken, "klc_test_token\n")
	if _, err := NewFromEnv(); err != nil {
		t.Fatal(err)
	}
}

func TestEveryErrorClassIsAnErrorAndKeepsItsTypedFields(t *testing.T) {
	type tc struct {
		status int
		body   string
		check  func(t *testing.T, err error)
	}
	cases := map[string]tc{
		"401": {401, `{"status":401,"code":"unauthenticated","detail":"d"}`, func(t *testing.T, err error) {
			var e *AuthenticationError
			mustAs(t, err, &e)
		}},
		"402": {402, `{"status":402,"code":"insufficient_credits","cost":5,"balance":3}`, func(t *testing.T, err error) {
			var e *InsufficientCreditsError
			mustAs(t, err, &e)
			if e.Cost != 5 || e.Balance != 3 {
				t.Errorf("cost %d balance %d", e.Cost, e.Balance)
			}
		}},
		"403": {403, `{"status":403,"code":"token_ability_missing","required_ability":"read"}`, func(t *testing.T, err error) {
			var e *PermissionError
			mustAs(t, err, &e)
			if e.RequiredAbility != "read" {
				t.Errorf("ability %q", e.RequiredAbility)
			}
		}},
		"404": {404, `{"status":404,"code":"not_found"}`, func(t *testing.T, err error) {
			var e *NotFoundError
			mustAs(t, err, &e)
		}},
		"409": {409, `{"status":409,"code":"token_org_missing"}`, func(t *testing.T, err error) {
			var e *ConflictError
			mustAs(t, err, &e)
		}},
		"422": {422, `{"status":422,"code":"validation_failed","errors":{"query":["too short","bad"]}}`, func(t *testing.T, err error) {
			var e *ValidationError
			mustAs(t, err, &e)
			if got := e.Errors["query"]; len(got) != 2 || got[1] != "bad" {
				t.Errorf("errors %v", e.Errors)
			}
		}},
		"429": {429, `{"status":429,"code":"rate_limited","retry_after_seconds":42}`, func(t *testing.T, err error) {
			var e *RateLimitError
			mustAs(t, err, &e)
			if e.RetryAfterSeconds != 42 {
				t.Errorf("retry after %d", e.RetryAfterSeconds)
			}
		}},
		"503": {503, `{"status":503,"code":"backend_unavailable"}`, func(t *testing.T, err error) {
			var e *ServiceUnavailableError
			mustAs(t, err, &e)
		}},
		"418": {418, `{"status":418,"code":"teapot"}`, func(t *testing.T, err error) {
			var e *APIError
			mustAs(t, err, &e)
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeProblem(w, c.status, c.body) }, WithMaxRetries(0))
			_, err := client.Corpus.Coverage(context.Background(), CoverageParams{})
			if err == nil {
				t.Fatal("expected an error")
			}
			c.check(t, err)
			base, ok := AsError(err)
			if !ok || base.Status != c.status || base.APIRelease != "0.95.0" {
				t.Errorf("AsError = %+v, %v", base, ok)
			}
			var viaAs *Error
			if !errors.As(err, &viaAs) || viaAs != base {
				t.Error("errors.As(*Error) and AsError disagree")
			}
			if !strings.HasPrefix(err.Error(), "klaracase:") || strings.Contains(err.Error(), "klc_test_token") {
				t.Errorf("error text %q", err.Error())
			}
		})
	}
}

func mustAs[T error](t *testing.T, err error, target *T) {
	t.Helper()
	if !errors.As(err, target) {
		t.Fatalf("%T (%v) is not the expected type", err, err)
	}
}

func TestTimeoutIsATransportErrorAndATimeoutError(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}, WithMaxRetries(0), WithTimeout(50*time.Millisecond))
	_, err := client.Corpus.Coverage(context.Background(), CoverageParams{})
	var te *TimeoutError
	var tr *TransportError
	if !errors.As(err, &te) || !errors.As(err, &tr) {
		t.Fatalf("got %T %v, want both *TimeoutError and *TransportError", err, err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("the cause should be reachable with errors.Is")
	}
	if base, ok := AsError(err); !ok || base.Status != 0 {
		t.Errorf("AsError = %v, %v", base, ok)
	}
}

func TestCancelledContextIsNotRetriedAndStaysReachable(t *testing.T) {
	var calls atomic.Int32
	client, slept := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		<-r.Context().Done()
	}, WithMaxRetries(3))
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_, err := client.Corpus.Coverage(ctx, CoverageParams{})
	var tr *TransportError
	if !errors.As(err, &tr) || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %T %v", err, err)
	}
	var te *TimeoutError
	if errors.As(err, &te) {
		t.Error("a cancel is not a timeout")
	}
	if calls.Load() != 1 || len(*slept) != 0 {
		t.Errorf("calls %d, sleeps %v: a cancelled call must not retry", calls.Load(), *slept)
	}
}

func TestContextDeadlineEndsTheCall(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, WithMaxRetries(0))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := client.Corpus.Coverage(ctx, CoverageParams{})
	var te *TimeoutError
	if !errors.As(err, &te) {
		t.Fatalf("got %T %v, want *TimeoutError", err, err)
	}
}

func TestUnknownKeysSurviveInNestedRows(t *testing.T) {
	body := fixture(t, "conformance/bodies/decisions.search.future_key.json")
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
	res, err := client.Decisions.Search(context.Background(), SearchDecisionsParams{Query: "Untreue"})
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Results[0].Extra["future_result_key"]) != "true" {
		t.Errorf("row extra = %v", res.Results[0].Extra)
	}
	if string(res.Extra["another_future_key"]) != `"x"` {
		t.Errorf("top level extra = %v", res.Extra)
	}
	if _, known := res.Extra["results"]; known {
		t.Error("a modelled key must not appear in Extra")
	}
	if !bytes.Equal(bytes.Join(bytes.Fields(res.Raw), nil), bytes.Join(bytes.Fields(body), nil)) {
		t.Error("Raw must be the body unchanged")
	}
	if res.Results[0].Snippets[0].Rn == nil || *res.Results[0].Snippets[0].Rn != 21 {
		t.Error("the nested snippet rn is not typed")
	}
}

func TestCitationCheckResponseIsTyped(t *testing.T) {
	body := fixture(t, "examples/citation-checks.store.json")
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
	run, err := client.CitationChecks.Create(context.Background(), CreateCitationCheckParams{Text: strings.Repeat("a", 60)})
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != RunComplete || run.VerdictCounts[VerdictNotFound] != 1 || run.VerdictCounts[VerdictVerifiedCorpus] != 1 {
		t.Errorf("status %q counts %v", run.Status, run.VerdictCounts)
	}
	if run.UniqueCitations[1].Verdict != VerdictNotFound || run.UniqueCitations[1].TargetArtifactID != nil {
		t.Errorf("unique citation %+v", run.UniqueCitations[1])
	}
	if f := run.Findings[0]; f.MatchedDecision == nil || f.MatchedDecision.Court != "BGH" || f.Evidence.MatchStrength != "exact" {
		t.Errorf("finding %+v", f)
	}
	if run.Credits == nil || *run.Credits.Cost != 5 {
		t.Errorf("credits %+v", run.Credits)
	}
}

func TestDeprecationDefaultHandlerLogsOnce(t *testing.T) {
	var mu sync.Mutex
	var lines []string
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(writerFunc(func(p []byte) (int, error) {
		mu.Lock()
		lines = append(lines, string(p))
		mu.Unlock()
		return len(p), nil
	}), nil)))
	defer slog.SetDefault(old)

	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Sunset", "Sat, 01 Aug 2026 00:00:00 GMT")
		_, _ = io.WriteString(w, "{}")
	})
	for range 3 {
		if _, err := client.Corpus.Coverage(context.Background(), CoverageParams{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := client.Corpus.Facets(context.Background(), FacetCourtName, FacetsParams{}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(lines) != 2 {
		t.Fatalf("want one warning per endpoint (2), got %d: %v", len(lines), lines)
	}
	if !strings.Contains(lines[0], "GET /corpus/coverage") || !strings.Contains(lines[0], "WARN") {
		t.Errorf("warning %q", lines[0])
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestUploadRetrySendsTheWholeFileAgain(t *testing.T) {
	var bodies [][]byte
	var n atomic.Int32
	client, slept := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		bodies = append(bodies, data)
		if n.Add(1) == 1 {
			writeProblem(w, 429, `{"status":429,"code":"rate_limited","retry_after_seconds":3}`)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, `{"id":"d1","status":"uploaded"}`)
	})
	doc, err := client.CitationCheckDocuments.Upload(context.Background(), UploadParams{
		File: strings.NewReader("hello file"), Filename: `we"ird.txt`, ContentType: "text/plain",
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Meta.Status != 202 || doc.Status != DocumentUploaded {
		t.Errorf("doc %+v", doc)
	}
	if len(bodies) != 2 || !bytes.Equal(bodies[0], bodies[1]) || !bytes.Contains(bodies[1], []byte("hello file")) {
		t.Errorf("the retry must resend the same body, got %d bodies", len(bodies))
	}
	if len(*slept) != 1 || (*slept)[0] != 3*time.Second {
		t.Errorf("slept %v, want [3s]", *slept)
	}
}

func TestClientSideValidationSendsNothing(t *testing.T) {
	var calls atomic.Int32
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	ctx := context.Background()
	calls0 := []func() error{
		func() error { _, err := client.Decisions.Search(ctx, SearchDecisionsParams{}); return err },
		func() error { _, err := client.Search(ctx, CrossTypeSearchParams{}); return err },
		func() error { _, err := client.Decisions.Get(ctx, "", GetDecisionParams{}); return err },
		func() error { _, err := client.Decisions.Citations(ctx, "", CitationsParams{}); return err },
		func() error { _, err := client.Norms.Get(ctx, "", GetNormParams{}); return err },
		func() error { _, err := client.Datapackages.Create(ctx, CreateDatapackageParams{}); return err },
		func() error { _, err := client.CitationChecks.Get(ctx, ""); return err },
		func() error { _, err := client.CitationCheckDocuments.Get(ctx, ""); return err },
		func() error {
			_, err := client.CitationCheckDocuments.Upload(ctx, UploadParams{Filename: "a.pdf"})
			return err
		},
		func() error {
			_, err := client.CitationCheckDocuments.Upload(ctx, UploadParams{File: strings.NewReader("x")})
			return err
		},
		func() error { _, err := client.Corpus.Facets(ctx, "", FacetsParams{}); return err },
		func() error {
			_, err := client.ReferenceValues.SearchTatbestandskatalog(ctx, TatbestandskatalogSearchParams{})
			return err
		},
		func() error {
			_, err := client.ReferenceValues.GetTatbestandskatalog(ctx, "", TatbestandskatalogGetParams{})
			return err
		},
	}
	for i, f := range calls0 {
		var ve *ValidationError
		err := f()
		if !errors.As(err, &ve) || ve.Code != "client_validation" || ve.Status != 0 {
			t.Errorf("call %d: got %v", i, err)
		}
	}
	if calls.Load() != 0 {
		t.Errorf("the server saw %d requests", calls.Load())
	}
}

func TestCustomHTTPClientIsUsedAndNotChanged(t *testing.T) {
	var used atomic.Int32
	custom := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		used.Add(1)
		return &http.Response{
			StatusCode: http.StatusOK, Header: http.Header{"X-Klaracase-Api-Release": {"0.95.0"}},
			Body: io.NopCloser(strings.NewReader(`{"total_decisions":{"value":7,"is_floor":true}}`)), Request: r,
		}, nil
	})}
	c, err := New("klc_test_token", WithHTTPClient(custom), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Corpus.Coverage(context.Background(), CoverageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if used.Load() != 1 || res.TotalDecisions.Value != 7 || !res.TotalDecisions.IsFloor {
		t.Errorf("used %d, res %+v", used.Load(), res.TotalDecisions)
	}
	if custom.Timeout != 0 {
		t.Error("the client must not change the http.Client it was given")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClientIsSafeForConcurrentUse(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("query") == "boom" {
			writeProblem(w, 404, `{"status":404,"code":"not_found"}`)
			return
		}
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q := "ok"
			if i%2 == 0 {
				q = "boom"
			}
			_, err := client.Decisions.Search(context.Background(), SearchDecisionsParams{Query: q})
			if (err != nil) != (q == "boom") {
				t.Errorf("query %s: err %v", q, err)
			}
		}()
	}
	wg.Wait()
}

func TestBodyOfAnInvalidSuccessIsADecodeError(t *testing.T) {
	long := `{"total_decisions":{"value":"seven"},"pad":"` + strings.Repeat("ä", 1500) + `"}`
	for name, body := range map[string]string{"not json": "<html>", "type mismatch": long} {
		t.Run(name, func(t *testing.T) {
			client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Klaracase-Api-Release", "0.95.0")
				_, _ = io.WriteString(w, body)
			})
			res, err := client.Corpus.Coverage(context.Background(), CoverageParams{})
			if res != nil {
				t.Error("a decode error returns no response")
			}
			var de *DecodeError
			if !errors.As(err, &de) {
				t.Fatalf("got %T %v, want *DecodeError", err, err)
			}
			if de.Status != 200 || de.Code != "invalid_response" || de.APIRelease != "0.95.0" || de.Err == nil {
				t.Errorf("decode error %+v", de)
			}
			if string(de.Raw) != body {
				t.Error("Raw must hold the whole body, so a paid answer is not lost")
			}
			if n := len([]rune(de.Body)); n > 1000 || (len([]rune(body)) > 1000 && n != 1000) {
				t.Errorf("Body has %d runes, want at most 1000 and exactly 1000 for a long body", n)
			}
			if base, ok := AsError(err); !ok || base.Code != "invalid_response" {
				t.Errorf("AsError = %v, %v", base, ok)
			}
			var typeErr *json.UnmarshalTypeError
			if name == "type mismatch" && !errors.As(err, &typeErr) {
				t.Errorf("the decoder error must stay reachable: %v", err)
			}
		})
	}
}

func TestPathEscapeFollowsRFC3986(t *testing.T) {
	cases := map[string]string{
		"VIII ZR 271/17":   "VIII%20ZR%20271%2F17",
		"§ 535 BGB":        "%C2%A7%20535%20BGB",
		"a!*'():@&=+$,;b":  "a%21%2A%27%28%29%3A%40%26%3D%2B%24%2C%3Bb",
		"keep-._~":         "keep-._~",
		"ECLI:DE:BGH:2001": "ECLI%3ADE%3ABGH%3A2001",
	}
	for in, want := range cases {
		if got := escapeSegment(in); got != want {
			t.Errorf("escapeSegment(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJSONBodyOmitsUnsetFieldsButKeepsFalse(t *testing.T) {
	var got map[string]any
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = io.WriteString(w, "{}")
	})
	_, err := client.Datapackages.Create(context.Background(), CreateDatapackageParams{
		IDs: []string{"a"}, IncludeCitations: Bool(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := got["include_citations"]; !ok || v != false {
		t.Errorf("include_citations missing or wrong: %v", got)
	}
	for _, key := range []string{"max_chars", "full_text"} {
		if _, ok := got[key]; ok {
			t.Errorf("%s must be absent: %v", key, got)
		}
	}
}

func TestGuidanceGet(t *testing.T) {
	var seenPath, seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.EscapedPath()
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.122.0")
		_, _ = w.Write(fixture(t, "examples/guidance.show.json"))
	})
	res, err := client.Guidance.Get(context.Background(), "R 4.5 EStR", GetGuidanceParams{
		Section:  "R 4.5",
		MaxChars: 2000,
	})
	if err != nil {
		t.Fatalf("Guidance.Get: %v", err)
	}
	if seenPath != "/api/v1/guidance/R%204.5%20EStR" {
		t.Errorf("path = %q, want /api/v1/guidance/R%%204.5%%20EStR", seenPath)
	}
	wantQuery := "section=R%204.5&max_chars=2000"
	if seenQuery != wantQuery {
		t.Errorf("query = %q, want %q", seenQuery, wantQuery)
	}
	if res.ID != "01a1af08-3e92-7003-a911-da35965dec12" || res.ArtifactType != ArtifactTypeAdminGuidance || res.Issuer != "BMF" {
		t.Errorf("unexpected guidance response: %+v", res)
	}
	if res.Section == nil || res.Section.Anchor != "R 4.5" || res.Section.Title != "Einnahmenüberschussrechnung" {
		t.Errorf("unexpected section: %+v", res.Section)
	}
	if res.Version == nil || res.Version.ID != "01a1af08-3ea6-72d0-93a8-60822d418bc9" {
		t.Errorf("unexpected version: %+v", res.Version)
	}
}

func TestResearchRoomsCreatePreviewAndStored(t *testing.T) {
	var seenMethod, seenPath string
	var seenBody map[string]any
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method
		seenPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&seenBody)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.122.0")
		_, _ = w.Write(fixture(t, "examples/research-rooms.store.json"))
	})
	res, err := client.ResearchRooms.Create(context.Background(), CreateResearchRoomParams{
		Question: "Wann darf der Vermieter wegen Eigenbedarfs kündigen?",
		Sources:  []string{"VIII ZR 45/19", "§ 573 BGB"},
		Connections: []ResearchRoomConnection{
			{From: "VIII ZR 45/19", To: "§ 573 BGB", Kind: "applies_norm", ReasonCode: "legal_basis"},
		},
		Order:     "time",
		Groups:    []ResearchRoomGroup{{ID: "line-1", Lead: "VIII ZR 45/19", Members: []string{"VIII ZR 45/19"}}},
		Curate:    "passed",
		Confirmed: Bool(false),
	})
	if err != nil {
		t.Fatalf("ResearchRooms.Create: %v", err)
	}
	if seenMethod != http.MethodPost || seenPath != "/api/v1/research-rooms" {
		t.Errorf("seen %s %s", seenMethod, seenPath)
	}
	if seenBody["question"] != "Wann darf der Vermieter wegen Eigenbedarfs kündigen?" || seenBody["confirmed"] != false {
		t.Errorf("seenBody = %v", seenBody)
	}
	if res.Status != "preview" || res.Counts == nil || res.Counts.SourcesPassed != 3 {
		t.Errorf("unexpected response: %+v", res)
	}
	if res.Price == nil || !res.Price.CoveredByPlan || res.Price.Allowance == nil || res.Price.Allowance.Left != 2 {
		t.Errorf("unexpected price/allowance: %+v", res.Price)
	}
}

func TestSearchTypesParameter(t *testing.T) {
	var seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.122.0")
		_, _ = w.Write(fixture(t, "examples/search.json"))
	})
	_, err := client.Search(context.Background(), CrossTypeSearchParams{
		Query: "Untreue",
		Types: []string{"laws", "guidance"},
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if !strings.Contains(seenQuery, "types%5B%5D=laws") || !strings.Contains(seenQuery, "types%5B%5D=guidance") {
		t.Errorf("query %q should have types[]=laws and types[]=guidance", seenQuery)
	}
}

func TestNormsGetAsOf(t *testing.T) {
	var seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.122.0")
		_, _ = w.Write(fixture(t, "examples/norms.show.json"))
	})
	res, err := client.Norms.Get(context.Background(), "§ 535 BGB", GetNormParams{
		Jurisdiction: JurisdictionDE,
		AsOf:         "2024-01-01",
	})
	if err != nil {
		t.Fatalf("Norms.Get: %v", err)
	}
	if !strings.Contains(seenQuery, "as_of=2024-01-01") || !strings.Contains(seenQuery, "jurisdiction=DE") {
		t.Errorf("query = %q, want as_of=2024-01-01 and jurisdiction=DE", seenQuery)
	}
	if res.CorpusURL != "https://klaracase.de/laws/0193b0c4-5f1e-7a2b-9c3d-4e5f6a7b8c9d" {
		t.Errorf("CorpusURL = %q", res.CorpusURL)
	}
	if res.Statutes == nil || res.Statutes.Remaining != 299 || res.Statutes.Cap != 300 {
		t.Errorf("Statutes = %+v", res.Statutes)
	}
}

func TestCorpusFacetsNewFields(t *testing.T) {
	for _, field := range []FacetField{FacetIssuer, FacetGuidanceKind, FacetSubjectArea} {
		var seenPath string
		client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			seenPath = r.URL.Path
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Klaracase-Api-Release", "0.122.0")
			_, _ = w.Write(fixture(t, "examples/corpus.facets.json"))
		})
		_, err := client.Corpus.Facets(context.Background(), field, FacetsParams{})
		if err != nil {
			t.Fatalf("Facets(%s): %v", field, err)
		}
		want := "/api/v1/corpus/facets/" + string(field)
		if seenPath != want {
			t.Errorf("path = %q, want %q", seenPath, want)
		}
	}
}

func TestReferenceValuesSearchTatbestandskatalog(t *testing.T) {
	var seenMethod, seenPath, seenQuery, seenAuth, seenAccept, seenUA string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method
		seenPath = r.URL.EscapedPath()
		seenQuery = r.URL.RawQuery
		seenAuth = r.Header.Get("Authorization")
		seenAccept = r.Header.Get("Accept")
		seenUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.125.0")
		_, _ = w.Write(fixture(t, "examples/reference-values.tatbestandskatalog.json"))
	})
	res, err := client.ReferenceValues.SearchTatbestandskatalog(context.Background(), TatbestandskatalogSearchParams{
		Query: "Rotlicht",
		AsOf:  "2026-12-16",
		Limit: 10,
	})
	if err != nil {
		t.Fatalf("SearchTatbestandskatalog: %v", err)
	}
	if seenMethod != http.MethodGet || seenPath != "/api/v1/reference-values/tatbestandskatalog" {
		t.Errorf("seen %s %s", seenMethod, seenPath)
	}
	wantQuery := "query=Rotlicht&as_of=2026-12-16&limit=10"
	if seenQuery != wantQuery {
		t.Errorf("query = %q, want %q", seenQuery, wantQuery)
	}
	if seenAuth != "Bearer klc_test_token" || seenAccept != "application/json" || !strings.HasPrefix(seenUA, "klaracase-go/"+Version) {
		t.Errorf("headers auth=%q accept=%q ua=%q", seenAuth, seenAccept, seenUA)
	}
	if res.Meta.APIRelease != "0.125.0" || res.TotalReturned != 1 || res.HasMore || res.AsOf != "2026-12-16" {
		t.Errorf("unexpected response metadata: %+v", res)
	}
	if len(res.Entries) != 1 || res.Entries[0].TBNR != "137618" || res.Entries[0].RegelsatzEUR == nil || *res.Entries[0].RegelsatzEUR != 200 {
		t.Errorf("unexpected entries: %+v", res.Entries)
	}
	if res.FiltersApplied == nil || res.FiltersApplied.Query != "Rotlicht" || res.FiltersApplied.Limit != 10 {
		t.Errorf("unexpected filters_applied: %+v", res.FiltersApplied)
	}
	if res.Source == nil || res.Source.Edition != "15.1 Auflage" || res.Source.AsOf != "2026-10-08" {
		t.Errorf("unexpected source: %+v", res.Source)
	}
	if cost, ok := res.Cost(); !ok || cost != 0 {
		t.Errorf("Cost = %d, %v", cost, ok)
	}
	if left, ok := res.CreditsRemaining(); !ok || left != 30 {
		t.Errorf("CreditsRemaining = %d, %v", left, ok)
	}

	// Searching by TBNR alone is also valid.
	if _, err := client.ReferenceValues.SearchTatbestandskatalog(context.Background(), TatbestandskatalogSearchParams{TBNR: "137618"}); err != nil {
		t.Fatalf("SearchTatbestandskatalog by TBNR: %v", err)
	}
	if seenQuery != "tbnr=137618" {
		t.Errorf("query = %q, want tbnr=137618", seenQuery)
	}
}

func TestReferenceValuesGetTatbestandskatalog(t *testing.T) {
	var seenMethod, seenPath, seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenMethod = r.Method
		seenPath = r.URL.EscapedPath()
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.125.0")
		_, _ = w.Write(fixture(t, "examples/reference-values.tatbestandskatalog.show.json"))
	})
	res, err := client.ReferenceValues.GetTatbestandskatalog(context.Background(), "137618", TatbestandskatalogGetParams{
		AsOf: "2026-12-16",
	})
	if err != nil {
		t.Fatalf("GetTatbestandskatalog: %v", err)
	}
	if seenMethod != http.MethodGet || seenPath != "/api/v1/reference-values/tatbestandskatalog/137618" {
		t.Errorf("seen %s %s", seenMethod, seenPath)
	}
	if seenQuery != "as_of=2026-12-16" {
		t.Errorf("query = %q, want as_of=2026-12-16", seenQuery)
	}
	if res.Entry == nil || res.Entry.TBNR != "137618" || res.Entry.Points == nil || *res.Entry.Points != "2" {
		t.Errorf("unexpected entry: %+v", res.Entry)
	}
	if res.Entry.DrivingBan == nil || *res.Entry.DrivingBan != "1 Monat" || res.Entry.ProbationCategory == nil || *res.Entry.ProbationCategory != "A" {
		t.Errorf("unexpected penalties: %+v", res.Entry)
	}
	if res.Source == nil || res.Source.Name != "Kraftfahrt-Bundesamt (KBA)" {
		t.Errorf("unexpected source: %+v", res.Source)
	}

	// Verify single-segment percent-encoding for path characters.
	if _, err := client.ReferenceValues.GetTatbestandskatalog(context.Background(), "137 618/a", TatbestandskatalogGetParams{}); err != nil {
		t.Fatalf("GetTatbestandskatalog escaped: %v", err)
	}
	if seenPath != "/api/v1/reference-values/tatbestandskatalog/137%20618%2Fa" {
		t.Errorf("escaped path = %q", seenPath)
	}
	if seenQuery != "" {
		t.Errorf("query = %q, want empty", seenQuery)
	}
}

func TestNormsGetTreaty(t *testing.T) {
	var seenPath string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.125.0")
		_, _ = w.Write(fixture(t, "examples/norms.show.treaty.json"))
	})
	res, err := client.Norms.Get(context.Background(), "§ 4 GlüStV 2021", GetNormParams{})
	if err != nil {
		t.Fatalf("Norms.Get treaty: %v", err)
	}
	if seenPath != "/api/v1/norms/%C2%A7%204%20Gl%C3%BCStV%202021" {
		t.Errorf("path = %q", seenPath)
	}
	if res.Law == nil || res.Law.LawLevel != "LAND" || res.Law.Jurisdiction != "DE-SH" || res.Law.UpstreamLastSeenAt != nil {
		t.Errorf("unexpected law: %+v", res.Law)
	}
	if res.Version == nil || res.Version.SourceFetchedAt == nil || *res.Version.SourceFetchedAt != "2026-10-05" || res.Version.SourceLastSeenAt != nil {
		t.Errorf("unexpected version: %+v", res.Version)
	}
	if res.Treaty == nil {
		t.Fatal("expected Treaty block on interstate treaty norm")
	}
	if res.Treaty.Key != "glustv/2021/§4" || res.Treaty.EditionSelectedBy != "citation" || res.Treaty.DateUsed != "2026-10-05" {
		t.Errorf("unexpected treaty header: %+v", res.Treaty)
	}
	if res.Treaty.Work == nil || res.Treaty.Work.Key != "glustv" || res.Treaty.Work.Abbreviation != "GlüStV" {
		t.Errorf("unexpected work: %+v", res.Treaty.Work)
	}
	if res.Treaty.Edition == nil || res.Treaty.Edition.Key != "2021" || len(res.Treaty.Edition.Lands) != 16 || len(res.Treaty.Edition.RelatedInstruments) != 2 {
		t.Errorf("unexpected edition: %+v", res.Treaty.Edition)
	}
	if res.Treaty.Edition.Stand == nil || res.Treaty.Edition.Stand.InForceFrom == nil || *res.Treaty.Edition.Stand.InForceFrom != "2023-01-01" {
		t.Errorf("unexpected stand: %+v", res.Treaty.Edition.Stand)
	}
	if res.Treaty.ServedCopy == nil || res.Treaty.ServedCopy.StateCode == nil || *res.Treaty.ServedCopy.StateCode != "SH" || res.Treaty.ServedCopy.PinnedAs != "reference_land" {
		t.Errorf("unexpected served_copy: %+v", res.Treaty.ServedCopy)
	}
	if len(res.Treaty.OtherEditions) != 1 || res.Treaty.OtherEditions[0].Edition != "2012" || !res.Treaty.OtherEditions[0].HoldsProvision {
		t.Errorf("unexpected other_editions: %+v", res.Treaty.OtherEditions)
	}
	if res.Statutes == nil || res.Statutes.Remaining != 299 || res.Statutes.Cap != 300 {
		t.Errorf("unexpected statutes: %+v", res.Statutes)
	}
}

func TestWidenedCitedStatutes(t *testing.T) {
	var seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.125.0")
		if strings.HasSuffix(r.URL.Path, "/decisions/search") {
			_, _ = w.Write(fixture(t, "examples/decisions.search.json"))
			return
		}
		_, _ = w.Write(fixture(t, "examples/search.json"))
	})
	statutes := []Statute{
		StatuteFeV, StatuteStVZO, StatuteFZV, StatutePflVG, StatuteBKatV, StatuteKfzPflVV, Statute("CustomLaw"),
	}
	if _, err := client.Decisions.Search(context.Background(), SearchDecisionsParams{
		Query:         "Fahrerlaubnis",
		CitedStatutes: statutes,
	}); err != nil {
		t.Fatalf("Decisions.Search: %v", err)
	}
	for _, st := range statutes {
		want := "cited_statutes%5B%5D=" + string(st)
		if !strings.Contains(seenQuery, want) {
			t.Errorf("decisions search query %q missing %s", seenQuery, want)
		}
	}
	if _, err := client.Search(context.Background(), CrossTypeSearchParams{
		Query:         "Fahrerlaubnis",
		CitedStatutes: []Statute{StatuteFeV, StatuteBKatV, StatuteKfzPflVV},
	}); err != nil {
		t.Fatalf("Search: %v", err)
	}
	for _, st := range []Statute{StatuteFeV, StatuteBKatV, StatuteKfzPflVV} {
		want := "cited_statutes%5B%5D=" + string(st)
		if !strings.Contains(seenQuery, want) {
			t.Errorf("cross-type search query %q missing %s", seenQuery, want)
		}
	}
}

func TestDecisionsSearchSpruchkoerperAreaSort(t *testing.T) {
	var seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.126.0")
		_, _ = io.WriteString(w, `{"results":[],"page":1,"limit":20,"sort":"most_cited","mode":"hybrid"}`)
	})
	res, err := client.Decisions.Search(context.Background(), SearchDecisionsParams{
		Query:         "Eigenbedarfskündigung",
		Spruchkoerper: "VIII. Zivilsenat",
		Area:          "Mietrecht",
		Sort:          DecisionSortMostCited,
	})
	if err != nil {
		t.Fatalf("Decisions.Search: %v", err)
	}
	for _, want := range []string{"spruchkoerper=VIII.%20Zivilsenat", "area=Mietrecht", "sort=most_cited"} {
		if !strings.Contains(seenQuery, want) {
			t.Errorf("query %q missing %q", seenQuery, want)
		}
	}
	if res.Sort != DecisionSortMostCited {
		t.Errorf("Sort = %q, want %q", res.Sort, DecisionSortMostCited)
	}
}

func TestDecisionsGetPassagesForAndOfficialReporter(t *testing.T) {
	var seenPath, seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.EscapedPath()
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.126.0")
		_, _ = w.Write(fixture(t, "examples/decisions.show.json"))
	})
	// Official reporter citation without passages_for (passages_for is optional).
	if _, err := client.Decisions.Get(context.Background(), "BVerfGE 1, 14", GetDecisionParams{}); err != nil {
		t.Fatalf("Decisions.Get official reporter: %v", err)
	}
	if seenPath != "/api/v1/decisions/BVerfGE%201%2C%2014" || seenQuery != "" {
		t.Errorf("path=%q query=%q", seenPath, seenQuery)
	}
	// With passages_for serialized as passages_for[]=.
	if _, err := client.Decisions.Get(context.Background(), "VIII ZR 271/17", GetDecisionParams{
		PassagesFor: []string{"Fristlose Kündigung Mietvertrag", "Eigenbedarf § 573 BGB"},
	}); err != nil {
		t.Fatalf("Decisions.Get passages_for: %v", err)
	}
	wantA := "passages_for%5B%5D=Fristlose%20K%C3%BCndigung%20Mietvertrag"
	wantB := "passages_for%5B%5D=Eigenbedarf%20%C2%A7%20573%20BGB"
	if !strings.Contains(seenQuery, wantA) || !strings.Contains(seenQuery, wantB) {
		t.Errorf("query = %q, want both %q and %q", seenQuery, wantA, wantB)
	}
}

func TestCorpusCoverageFoldedFacetsPreservesTrailingSpace(t *testing.T) {
	var seenQuery string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.126.0")
		_, _ = w.Write(fixture(t, "examples/corpus.facets.json"))
	})
	res, err := client.Corpus.Coverage(context.Background(), CoverageParams{
		FacetField:  FacetCourtName,
		FacetType:   ArtifactKindDecision,
		FacetPrefix: "AG ",
	})
	if err != nil {
		t.Fatalf("Corpus.Coverage facet: %v", err)
	}
	wantQuery := "facet_field=court_name&facet_type=decision&facet_prefix=AG%20"
	if seenQuery != wantQuery {
		t.Errorf("query = %q, want %q (trailing space must be preserved)", seenQuery, wantQuery)
	}
	if res.Field != FacetCourtName || len(res.Values) == 0 {
		t.Errorf("unexpected folded facet response: %+v", res)
	}
	// With cited_norms and facet_norm.
	if _, err := client.Corpus.Coverage(context.Background(), CoverageParams{
		FacetField: FacetCitedNorms,
		FacetNorm:  "§ 543 BGB",
	}); err != nil {
		t.Fatalf("Corpus.Coverage cited_norms: %v", err)
	}
	if !strings.Contains(seenQuery, "facet_field=cited_norms&facet_norm=%C2%A7%20543%20BGB") {
		t.Errorf("cited_norms query = %q", seenQuery)
	}
}

func TestCitationChecksAndResearchRoomsProjectIDAndIssueSeal(t *testing.T) {
	var seenBody map[string]any
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenBody = nil
		_ = json.NewDecoder(r.Body).Decode(&seenBody)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Klaracase-Api-Release", "0.126.0")
		if strings.HasSuffix(r.URL.Path, "/citation-checks") {
			_, _ = w.Write(fixture(t, "examples/citation-checks.store.json"))
			return
		}
		_, _ = w.Write(fixture(t, "examples/research-rooms.store.json"))
	})

	projectID := "01900000-0000-7000-8000-000000000099"
	if _, err := client.CitationChecks.Create(context.Background(), CreateCitationCheckParams{
		Text:      strings.Repeat("Der BGH hat entschieden § 573 BGB. ", 3),
		IssueSeal: Bool(true),
		ProjectID: projectID,
	}); err != nil {
		t.Fatalf("CitationChecks.Create: %v", err)
	}
	if seenBody["issue_seal"] != true || seenBody["project_id"] != projectID {
		t.Errorf("citation-checks body = %v", seenBody)
	}

	if _, err := client.ResearchRooms.Create(context.Background(), CreateResearchRoomParams{
		Question:  "Wann darf der Vermieter wegen Eigenbedarfs kündigen?",
		ProjectID: projectID,
	}); err != nil {
		t.Fatalf("ResearchRooms.Create: %v", err)
	}
	if seenBody["project_id"] != projectID {
		t.Errorf("research-rooms body = %v", seenBody)
	}
}
