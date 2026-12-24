package klaracase

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func decodeExample[T any](t *testing.T, name string) *T {
	t.Helper()
	out := new(T)
	if err := json.Unmarshal(fixture(t, "examples/"+name+".json"), out); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

func TestCrossTypeSearchSplitsLawAndDecisionRows(t *testing.T) {
	res := decodeExample[CrossTypeSearchResponse](t, "search")
	law := res.Sections.Laws[0]
	if law.ArtifactType != ArtifactTypeLaw || law.Abbreviation != "StGB" || law.Jurisdiction != JurisdictionDE || law.Confidence != ConfidenceHigh {
		t.Errorf("law row %+v", law)
	}
	for _, key := range []string{"aktenzeichen", "court", "date", "document_type"} {
		if string(law.Extra[key]) != "null" {
			t.Errorf("the always null key %q should stay in Extra, got %v", key, law.Extra)
		}
	}
	dec := res.Sections.Decisions[0]
	if dec.ArtifactType != ArtifactTypeDecision || dec.Date != "2001-11-15" || dec.DocumentType != DocumentTypeUrteil || dec.Confidence != ConfidenceMedium {
		t.Errorf("decision row %+v", dec)
	}
	if res.Mode != ModeHybrid || res.TopConfidence != ConfidenceHigh {
		t.Errorf("mode %q top confidence %q", res.Mode, res.TopConfidence)
	}
	if got, ok := res.CreditsRemaining(); !ok || got != 28 {
		t.Errorf("CreditsRemaining = %d, %v", got, ok)
	}
	if got, ok := res.Cost(); !ok || got != 1 {
		t.Errorf("Cost = %d, %v", got, ok)
	}
}

func TestCreditAccessorsReportAnAbsentBalance(t *testing.T) {
	var e Envelope
	if _, ok := e.CreditsRemaining(); ok {
		t.Error("no credits key must report false")
	}
	if _, ok := e.Cost(); ok {
		t.Error("no credits key must report false")
	}
	res := decodeExample[CoverageResponse](t, "../conformance/bodies/corpus.coverage.not_metered")
	if _, ok := res.CreditsRemaining(); ok {
		t.Error("a call that is not metered has a null balance")
	}
	if _, ok := res.Cost(); ok {
		t.Error("a call that is not metered has a null cost")
	}
	if res.Credits == nil || res.Credits.Metered {
		t.Errorf("credits %+v", res.Credits)
	}
	free := decodeExample[CoverageResponse](t, "corpus.coverage")
	if cost, ok := free.Cost(); !ok || cost != 0 {
		t.Errorf("a free call costs 0, got %d, %v", cost, ok)
	}
}

func TestFacetValuesKeepTheServerOrder(t *testing.T) {
	body := `{"field":"court_name","values":{"b":{"value":2,"is_floor":false},"a":{"value":1,"is_floor":true},"§ 543 Abs. 1 BGB":{"value":9,"is_floor":false}}}`
	var res FacetsResponse
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Values) != 3 || res.Values[0].Key != "b" || res.Values[1].Key != "a" || res.Values[2].Key != "§ 543 Abs. 1 BGB" {
		t.Fatalf("values %+v", res.Values)
	}
	if c, ok := res.Values.Lookup("a"); !ok || c.Value != 1 || !c.IsFloor {
		t.Errorf("Lookup(a) = %+v, %v", c, ok)
	}
	if _, ok := res.Values.Lookup("missing"); ok {
		t.Error("Lookup found a missing key")
	}
	out, err := json.Marshal(res.Values)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"b":{"value":2,"is_floor":false},"a":{"value":1,"is_floor":true},"§ 543 Abs. 1 BGB":{"value":9,"is_floor":false}}`
	if string(out) != want {
		t.Errorf("marshal\n got %s\nwant %s", out, want)
	}
	var empty FacetValues
	if err := json.Unmarshal([]byte("null"), &empty); err != nil || empty != nil {
		t.Errorf("null: %v %v", empty, err)
	}
	if err := json.Unmarshal([]byte("[]"), &empty); err == nil {
		t.Error("an array is not a facet object")
	}
	if err := json.Unmarshal([]byte(`{"a":"x"}`), &empty); err == nil {
		t.Error("a bad count must fail")
	}
}

func TestFindingCoverageNullIsNilAndExcerptCutsByRunes(t *testing.T) {
	run := decodeExample[CitationCheckRun](t, "citation-checks.store")
	f := run.Findings[0]
	if f.Coverage != nil || f.CoverageBoundary != nil {
		t.Errorf("null must read as nil, got %q %q", f.Coverage, f.CoverageBoundary)
	}
	if f.Type != ReferenceTypeCase || f.ExternalStatus != ExternalStatusSkipped || f.SubdivisionCheck != SubdivisionNotChecked ||
		f.Evidence.MatchStrength != MatchStrengthExact || f.MatchedDecision.Date != "2001-11-15" {
		t.Errorf("finding %+v", f)
	}
	if run.UniqueCitations[0].KeyBasis != KeyBasisMatchedDecision || run.UniqueCitations[0].ReferenceType != ReferenceTypeCase {
		t.Errorf("unique citation %+v", run.UniqueCitations[0])
	}
	if got := run.VerdictCounts[VerdictVerifiedCorpus]; got != 1 {
		t.Errorf("verdict counts %v", run.VerdictCounts)
	}

	// Offsets count code points. The text starts with 4 letters that take 2 bytes each.
	text := "ääää " + f.RawText + " Ende"
	g := Finding{StartOffset: 5, EndOffset: 5 + len([]rune(f.RawText))}
	if got := g.Excerpt(text); got != f.RawText {
		t.Errorf("Excerpt = %q, want %q", got, f.RawText)
	}
	if text[5:5+len(f.RawText)] == f.RawText {
		t.Fatal("the test text does not tell bytes from runes")
	}
	for _, bad := range []Finding{{StartOffset: -1, EndOffset: 2}, {StartOffset: 3, EndOffset: 2}, {StartOffset: 0, EndOffset: 999}} {
		if bad.Excerpt(text) != "" {
			t.Errorf("offsets %d-%d should give an empty excerpt", bad.StartOffset, bad.EndOffset)
		}
	}
}

func TestTimestampsAreParsed(t *testing.T) {
	run := decodeExample[CitationCheckRun](t, "citation-checks.store")
	want := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	if !run.SubmittedAt.Equal(want) || run.CompletedAt == nil || !run.CompletedAt.Equal(want) || !run.CreatedAt.Equal(want) {
		t.Errorf("times %v %v %v", run.SubmittedAt, run.CompletedAt, run.CreatedAt)
	}
	if run.FindingsPurgedAt != nil {
		t.Error("a null time must be nil")
	}
	doc := decodeExample[CitationCheckDocument](t, "citation-check-documents.store")
	if !doc.ExpiresAt.Equal(time.Date(2026, 10, 2, 10, 0, 0, 0, time.UTC)) || doc.CharCount != nil {
		t.Errorf("document %+v", doc)
	}
	norm := decodeExample[NormResponse](t, "norms.show")
	if norm.Law.UpstreamLastSeenAt == nil || !norm.Law.UpstreamLastSeenAt.Equal(time.Date(2026, 10, 5, 4, 17, 0, 0, time.UTC)) || norm.Version.LastAmendmentDate != "2024-12-20" {
		t.Errorf("norm %+v %+v", norm.Law, norm.Version)
	}
	if norm.Version.SourceFetchedAt == nil || *norm.Version.SourceFetchedAt != "2026-10-05T04:17:00Z" || norm.Version.SourceLastSeenAt == nil {
		t.Errorf("norm version timestamps %+v", norm.Version)
	}
	if _, err := norm.Version.LastAmendmentDate.Time(); err != nil {
		t.Error(err)
	}
	var bad CitationCheckDocument
	if err := json.Unmarshal([]byte(`{"expires_at":"tomorrow"}`), &bad); err == nil {
		t.Error("an unparsable time must fail, not turn into the zero time")
	}
}

func TestCoveragePointerFieldsTellMissingFromZero(t *testing.T) {
	res := decodeExample[CoverageResponse](t, "corpus.coverage")
	branch := res.Branches[0]
	if branch.CourtFoundingYear == nil || *branch.CourtFoundingYear != 1950 || branch.HasDatesBelowFloor == nil || *branch.HasDatesBelowFloor {
		t.Errorf("branch %+v", branch)
	}
	top := branch.TopCourts[0]
	if top.CourtFoundingYear != nil || top.HasDatesBelowFloor != nil || top.Branch != "" {
		t.Errorf("a top_courts row has no founding year and no floor flag, got %+v", top)
	}
	if res.Courts[0].Branch != BranchOrdentlich || res.Courts[0].Earliest != "1950-10" {
		t.Errorf("court %+v", res.Courts[0])
	}
	if got, err := res.Courts[0].Earliest.Time(); err != nil || got.Month() != time.October {
		t.Errorf("Earliest.Time = %v, %v", got, err)
	}
	if res.CoverageRanges.Ranges[0].Until != nil || res.CoverageRanges.VerifiedAt != "2026-08-13" || res.CoverageRanges.Ranges[0].From != "1950-10-02" {
		t.Errorf("ranges %+v", res.CoverageRanges)
	}
}

func TestCitationEdgeHopIsOmittedWhenZero(t *testing.T) {
	pkg := decodeExample[DatapackageResponse](t, "datapackages.store")
	out, err := json.Marshal(pkg.CitationEdges[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"hop"`) {
		t.Errorf("an edge without a hop must not marshal a hop: %s", out)
	}
	if pkg.CitationEdges[0].ResolutionStatus != ResolutionResolved || pkg.TextMode != TextModeExcerpt {
		t.Errorf("package %+v", pkg.CitationEdges[0])
	}
	graph := decodeExample[CitationsResponse](t, "decisions.citations")
	if graph.References[0].Hop != 1 || graph.ServedDirection != DirectionBoth {
		t.Errorf("graph %+v", graph.References[0])
	}
}

func TestDecisionKeysFromTheContractProse(t *testing.T) {
	body := `{"id":"x","returned_range":{"rn_from":20,"rn_to":30,"rn_source":"printed"},"date_source":{"basis":"ocr"},"date_confidence":0.4}`
	var res DecisionResponse
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	if res.ReturnedRange == nil || res.ReturnedRange.RnFrom != 20 || res.ReturnedRange.RnSource != RnSourcePrinted {
		t.Errorf("returned range %+v", res.ReturnedRange)
	}
	if string(res.DateSource) != `{"basis":"ocr"}` || string(res.DateConfidence) != "0.4" {
		t.Errorf("date keys %s %s", res.DateSource, res.DateConfidence)
	}
	if len(res.Extra) != 0 {
		t.Errorf("these keys are modeled, extra = %v", res.Extra)
	}
	var cross CrossTypeSearchResponse
	if err := json.Unmarshal([]byte(`{"filters_applied_sections":{"jurisdiction":["laws"]}}`), &cross); err != nil {
		t.Fatal(err)
	}
	if string(cross.FiltersAppliedSections) != `{"jurisdiction":["laws"]}` || len(cross.Extra) != 0 {
		t.Errorf("filters_applied_sections %s extra %v", cross.FiltersAppliedSections, cross.Extra)
	}
}

func TestCreditsAPIBudget(t *testing.T) {
	res := decodeExample[DecisionSearchResponse](t, "../conformance/bodies/decisions.search.api_budget")
	budget := res.Credits.APIBudget
	if budget == nil || budget.Cents != 4991 || budget.RateCentsPerCredit != 9 || budget.CreditsAtRate != 554 {
		t.Fatalf("api budget %+v", budget)
	}
	if cost, _ := res.Cost(); cost != 1 {
		t.Errorf("cost %d", cost)
	}
	if left, ok := res.CreditsRemaining(); !ok || left != 0 {
		t.Errorf("credits remaining counts plan credits only, got %d, %v", left, ok)
	}
	// Absent is nil, never a zero budget.
	plain := decodeExample[DecisionSearchResponse](t, "decisions.search")
	if plain.Credits == nil || plain.Credits.APIBudget != nil {
		t.Errorf("a body without api_budget must read nil: %+v", plain.Credits)
	}
	null := Credits{}
	if err := json.Unmarshal([]byte(`{"metered":true,"cost":1,"credits_remaining":2,"api_budget":null}`), &null); err != nil || null.APIBudget != nil {
		t.Errorf("api_budget null: %v %+v", err, null.APIBudget)
	}
}

func TestCreditsAPIBudgetKeepsUnknownKeys(t *testing.T) {
	var c Credits
	body := `{"metered":true,"cost":1,"credits_remaining":2,"api_budget":{"cents":-5,"rate_cents_per_credit":9,"credits_at_rate":0,"held":true},"future":1}`
	if err := json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatal(err)
	}
	if c.APIBudget == nil || c.APIBudget.Cents != -5 || string(c.APIBudget.Extra["held"]) != "true" || string(c.Extra["future"]) != "1" {
		t.Errorf("credits %+v budget %+v", c, c.APIBudget)
	}
}

func TestGuidanceResponseDecoding(t *testing.T) {
	res := decodeExample[GuidanceResponse](t, "guidance.show")
	if res.ID != "01a1af08-3e92-7003-a911-da35965dec12" {
		t.Errorf("ID = %q", res.ID)
	}
	if res.ArtifactType != ArtifactTypeAdminGuidance {
		t.Errorf("ArtifactType = %q", res.ArtifactType)
	}
	if res.RequestedReference != "R 4.5 EStR" || res.Fundstelle != "R 4.5 EStR" {
		t.Errorf("references: %q %q", res.RequestedReference, res.Fundstelle)
	}
	if res.Issuer != "BMF" || res.GuidanceKind != "directive" || res.SubjectArea != "Einkommensteuer" {
		t.Errorf("metadata: %q %q %q", res.Issuer, res.GuidanceKind, res.SubjectArea)
	}
	if res.Section == nil || res.Section.Anchor != "R 4.5" || res.Section.Title != "Einnahmenüberschussrechnung" {
		t.Errorf("section: %+v", res.Section)
	}
	if res.Version == nil || res.Version.ID != "01a1af08-3ea6-72d0-93a8-60822d418bc9" {
		t.Errorf("version: %+v", res.Version)
	}
	if cost, ok := res.Cost(); !ok || cost != 1 {
		t.Errorf("Cost = %d, %v", cost, ok)
	}
	if left, ok := res.CreditsRemaining(); !ok || left != 19 {
		t.Errorf("CreditsRemaining = %d, %v", left, ok)
	}
}

func TestResearchRoomResponseDecoding(t *testing.T) {
	res := decodeExample[ResearchRoomResponse](t, "research-rooms.store")
	if res.Status != "preview" {
		t.Errorf("Status = %q", res.Status)
	}
	if res.Organization == nil || res.Organization.Name != "Beispiel Kanzlei" {
		t.Errorf("Organization = %+v", res.Organization)
	}
	if res.Question != "Wann darf der Vermieter wegen Eigenbedarfs kündigen?" {
		t.Errorf("Question = %q", res.Question)
	}
	if res.Counts == nil || res.Counts.SourcesPassed != 3 || res.Counts.Decisions != 2 || res.Counts.Norms != 1 {
		t.Errorf("Counts = %+v", res.Counts)
	}
	if len(res.DroppedConnections) != 1 || res.DroppedConnections[0].Reason != "not_in_graph" {
		t.Errorf("DroppedConnections = %+v", res.DroppedConnections)
	}
	if res.Price == nil || res.Price.Credits != 0 || !res.Price.CoveredByPlan {
		t.Errorf("Price = %+v", res.Price)
	}
	if res.Price.Allowance == nil || res.Price.Allowance.Included != 3 || res.Price.Allowance.Left != 2 {
		t.Errorf("Allowance = %+v", res.Price.Allowance)
	}
}

func TestNormTreatyDecoding(t *testing.T) {
	federal := decodeExample[NormResponse](t, "norms.show")
	if federal.Treaty != nil {
		t.Errorf("federal norm must have nil Treaty, got %+v", federal.Treaty)
	}
	treaty := decodeExample[NormResponse](t, "norms.show.treaty")
	if treaty.Treaty == nil {
		t.Fatal("treaty norm must decode Treaty")
	}
	if treaty.Law.UpstreamLastSeenAt != nil || treaty.Version.SourceLastSeenAt != nil {
		t.Errorf("treaty unchecked timestamps should be nil: %+v %+v", treaty.Law, treaty.Version)
	}
	if treaty.Version.SourceFetchedAt == nil || *treaty.Version.SourceFetchedAt != "2026-10-05" {
		t.Errorf("treaty source_fetched_at = %v", treaty.Version.SourceFetchedAt)
	}
	if treaty.Treaty.Reading != "unofficial_consolidated_reading" || treaty.Treaty.WordingUncertain {
		t.Errorf("unexpected treaty reading/wording: %+v", treaty.Treaty)
	}
	if treaty.Treaty.Version == nil || treaty.Treaty.Version.From != "2021-07-01" || treaty.Treaty.Version.Until != nil {
		t.Errorf("unexpected treaty version window: %+v", treaty.Treaty.Version)
	}
	if treaty.Treaty.Edition.Instrument == nil || treaty.Treaty.Edition.Instrument.SignedOn != nil || treaty.Treaty.Edition.Instrument.SignedNote == nil {
		t.Errorf("unexpected treaty instrument: %+v", treaty.Treaty.Edition.Instrument)
	}
}

func TestTatbestandskatalogDecoding(t *testing.T) {
	search := decodeExample[TatbestandskatalogSearchResponse](t, "reference-values.tatbestandskatalog")
	if search.TotalReturned != 1 || len(search.Entries) != 1 || search.Entries[0].TBNR != "137618" {
		t.Errorf("unexpected search response: %+v", search)
	}
	if search.Entries[0].Table != nil || search.Entries[0].Qualifier != nil || search.Entries[0].ValidTo != nil {
		t.Errorf("expected null optional fields to decode as nil: %+v", search.Entries[0])
	}
	show := decodeExample[TatbestandskatalogEntryResponse](t, "reference-values.tatbestandskatalog.show")
	if show.Entry == nil || show.Entry.TBNR != "137618" || show.Source == nil || show.Source.Edition != "15.1 Auflage" {
		t.Errorf("unexpected show response: %+v", show)
	}

	// Null numeric/penalty fields decode cleanly without error.
	var nullable TatbestandskatalogEntry
	raw := `{"tbnr":"101000","text":"Hinweis","regelsatz_eur":null,"unit":"EUR","points":null,"driving_ban":null,"probation_category":null,"norms":"§ 1 StVO","bkat":null,"table":"Tabelle 1","qualifier":null,"valid_from":"2021-11-09","valid_to":"2025-12-31","attribution":"Quelle: KBA","source_url":"https://www.kba.de"}`
	if err := json.Unmarshal([]byte(raw), &nullable); err != nil {
		t.Fatalf("unmarshal nullable entry: %v", err)
	}
	if nullable.RegelsatzEUR != nil || nullable.Points != nil || nullable.DrivingBan != nil || nullable.BKat != nil ||
		nullable.Table == nil || *nullable.Table != "Tabelle 1" || nullable.ValidTo == nil || *nullable.ValidTo != "2025-12-31" {
		t.Errorf("unexpected nullable entry: %+v", nullable)
	}
}

func TestCoverageDeprecatedFieldsRemainEmptyIn0125Fixture(t *testing.T) {
	res := decodeExample[CoverageResponse](t, "corpus.coverage")
	r := res.CoverageRanges.Ranges[0]
	//lint:ignore SA1019 intentionally verifying deprecated fields keep their types and decode empty
	sources := r.Sources //nolint:staticcheck // intentionally verifying deprecated fields keep their types and decode empty
	//lint:ignore SA1019 intentionally verifying deprecated fields keep their types and decode empty
	note := r.Note //nolint:staticcheck // intentionally verifying deprecated fields keep their types and decode empty
	if sources == nil || len(sources) != 0 || note != "" {
		t.Errorf("expected empty Sources and Note since API 0.125.0, got sources=%#v note=%q", sources, note)
	}
}

func TestDecisionSearchSortAndProceduralOutcomesDecoding(t *testing.T) {
	body := `{
		"results": [{
			"id": "01900000-0000-7000-8000-000000000001",
			"aktenzeichen": "14 S 107/17",
			"court": "LG Lübeck",
			"date": "2018-02-01",
			"document_type": "Urteil",
			"title": "LG Lübeck, Urteil vom 01.02.2018 - 14 S 107/17",
			"snippet": "Test",
			"snippets": [],
			"chunk_title": null,
			"rn_range": null,
			"fundstelle": null,
			"fortgeltung_checked": false,
			"fortgeltung_note": "Not checked.",
			"confidence": "high",
			"procedural_outcomes": [{
				"state": "rechtsmittel_entschieden",
				"pointer_de": "Rechtsmittel entschieden – siehe BGH, VIII ZR 1/20",
				"rechtsmittel_outcome": "aufgehoben",
				"outcome_source": "tenor_pattern",
				"outcome_evidence": "Auf die Revision wird das Urteil aufgehoben.",
				"decided_by": {
					"artifact_id": "01900000-0000-7000-8000-000000000002",
					"court": "BGH",
					"date": "2020-05-01",
					"aktenzeichen": "VIII ZR 1/20"
				}
			}],
			"procedural_outcome_note": "Procedural fact only."
		}],
		"page": 1,
		"limit": 20,
		"sort": "most_cited",
		"mode": "hybrid"
	}`
	var res DecisionSearchResponse
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	if res.Sort != DecisionSortMostCited || len(res.Extra) != 0 {
		t.Errorf("sort=%q extra=%v", res.Sort, res.Extra)
	}
	hit := res.Results[0]
	if len(hit.ProceduralOutcomes) != 1 || hit.ProceduralOutcomeNote != "Procedural fact only." || len(hit.Extra) != 0 {
		t.Fatalf("hit procedural outcomes: %+v extra=%v", hit, hit.Extra)
	}
	po := hit.ProceduralOutcomes[0]
	if po.State != "rechtsmittel_entschieden" || po.RechtsmittelOutcome != "aufgehoben" || po.OutcomeSource != "tenor_pattern" ||
		po.OutcomeEvidence == nil || *po.OutcomeEvidence == "" || po.DecidedBy == nil || po.DecidedBy.Court != "BGH" ||
		po.DecidedBy.Date == nil || *po.DecidedBy.Date != "2020-05-01" || len(po.Extra) != 0 || len(po.DecidedBy.Extra) != 0 {
		t.Errorf("unexpected procedural outcome: %+v", po)
	}
}

func TestDecisionPassagesForDecoding(t *testing.T) {
	body := `{
		"id": "01900000-0000-7000-8000-000000000001",
		"aktenzeichen": "VIII ZR 271/17",
		"court": "BGH",
		"date": "2018-04-11",
		"full_text": "Text",
		"text_length": 4,
		"truncated": false,
		"has_rn_anchors": true,
		"passages_for": [{
			"claim": "Eigenbedarfskündigung erfordert berechtigtes Interesse",
			"matches": [{
				"rn_start": 18,
				"rn_end": 19,
				"section": "Gründe",
				"excerpt": "Ein berechtigtes Interesse im Sinne des § 573 Abs. 2 Nr. 2 BGB liegt vor.",
				"matched_terms": ["eigenbedarfskündigung", "berechtigtes", "interesse"],
				"match_strength": "strong",
				"extra_match_key": 1
			}]
		}],
		"passages_for_note": "Passages are located locally by deterministic lexical matching."
	}`
	var res DecisionResponse
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Extra) != 0 {
		t.Errorf("unexpected top-level Extra: %v", res.Extra)
	}
	if len(res.PassagesFor) != 1 || res.PassagesFor[0].Claim != "Eigenbedarfskündigung erfordert berechtigtes Interesse" {
		t.Fatalf("unexpected passages_for: %+v", res.PassagesFor)
	}
	if res.PassagesForNote == nil || !strings.Contains(*res.PassagesForNote, "lexical matching") {
		t.Errorf("unexpected passages_for_note: %v", res.PassagesForNote)
	}
	m := res.PassagesFor[0].Matches[0]
	if m.RNStart == nil || *m.RNStart != 18 || m.RNEnd == nil || *m.RNEnd != 19 ||
		m.Section == nil || *m.Section != "Gründe" || m.MatchStrength != "strong" ||
		len(m.MatchedTerms) != 3 || string(m.Extra["extra_match_key"]) != "1" {
		t.Errorf("unexpected passage match: %+v", m)
	}
}

func TestCitationCheckVerificationSealAndMatchedDecisionOutcomes(t *testing.T) {
	body := `{
		"id": "01900000-0000-7000-8000-000000000010",
		"status": "complete",
		"source": "api_v1",
		"findings": [{
			"id": "01900000-0000-7000-8000-000000000011",
			"raw_text": "LG Lübeck 14 S 107/17",
			"canonical": "LG Lübeck 14 S 107/17",
			"type": "case",
			"verdict": "verified_corpus",
			"external_status": "skipped",
			"start_offset": 0,
			"end_offset": 21,
			"matched_decision": {
				"artifact_id": "01900000-0000-7000-8000-000000000001",
				"ecli": null,
				"court": "LG Lübeck",
				"date": "2018-02-01",
				"procedural_outcomes": [{
					"state": "rechtsmittel_entschieden",
					"pointer_de": "Rechtsmittel entschieden – siehe BGH, VIII ZR 1/20",
					"rechtsmittel_outcome": "unparsed",
					"outcome_source": "tenor_pattern",
					"outcome_evidence": null,
					"decided_by": {
						"artifact_id": "01900000-0000-7000-8000-000000000002",
						"court": "BGH",
						"date": null,
						"aktenzeichen": "VIII ZR 1/20"
					}
				}],
				"procedural_outcome_note": "Procedural fact."
			}
		}],
		"submitted_at": "2026-12-24T10:00:00+00:00",
		"created_at": "2026-12-24T10:00:00+00:00",
		"verification_seal": {
			"seal_id": "KC-2026-ABCDEF",
			"verify_url": "https://verify.klaracase.de/s/KC-2026-ABCDEF",
			"mode": "citation_check",
			"mode_label": "Citation Check",
			"document_sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			"corpus_snapshot_date": "2026-12-24",
			"issued_at": "2026-12-24T10:00:05Z",
			"total_citations": 3,
			"verified_count": 2,
			"not_found_count": 1,
			"flagged_count": 0,
			"scope_disclosure": "Corpus-only citation check.",
			"future_seal_field": true
		}
	}`
	var run CitationCheckRun
	if err := json.Unmarshal([]byte(body), &run); err != nil {
		t.Fatal(err)
	}
	if len(run.Extra) != 0 {
		t.Errorf("unexpected run Extra: %v", run.Extra)
	}
	seal := run.VerificationSeal
	if seal == nil || seal.SealID != "KC-2026-ABCDEF" || seal.VerifyURL != "https://verify.klaracase.de/s/KC-2026-ABCDEF" ||
		seal.Mode != "citation_check" || seal.ModeLabel != "Citation Check" ||
		seal.CorpusSnapshotDate == nil || *seal.CorpusSnapshotDate != "2026-12-24" ||
		!seal.IssuedAt.Equal(time.Date(2026, 12, 24, 10, 0, 5, 0, time.UTC)) ||
		seal.TotalCitations != 3 || seal.VerifiedCount != 2 || seal.NotFoundCount != 1 || seal.FlaggedCount != 0 ||
		seal.ScopeDisclosure != "Corpus-only citation check." || string(seal.Extra["future_seal_field"]) != "true" {
		t.Errorf("unexpected seal: %+v", seal)
	}
	md := run.Findings[0].MatchedDecision
	if md == nil || len(md.ProceduralOutcomes) != 1 || md.ProceduralOutcomes[0].OutcomeEvidence != nil ||
		md.ProceduralOutcomes[0].DecidedBy.Date != nil || len(md.Extra) != 0 {
		t.Errorf("unexpected matched_decision outcomes: %+v", md)
	}

	// Null corpus_snapshot_date decodes cleanly as nil.
	var nullDate VerificationSeal
	if err := json.Unmarshal([]byte(`{"seal_id":"KC-1","corpus_snapshot_date":null,"issued_at":"2026-12-24T10:00:05Z"}`), &nullDate); err != nil {
		t.Fatal(err)
	}
	if nullDate.CorpusSnapshotDate != nil {
		t.Errorf("expected nil CorpusSnapshotDate, got %v", *nullDate.CorpusSnapshotDate)
	}
}

func TestCoverageFoldedFacetResponseDecoding(t *testing.T) {
	raw := fixture(t, "examples/corpus.facets.json")
	var res CoverageResponse
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Extra) != 0 {
		t.Errorf("folded facet response left keys in Extra: %v", res.Extra)
	}
	if res.Field != FacetCourtName || res.AppliesTo != ArtifactTypeDecision || len(res.Values) == 0 {
		t.Errorf("unexpected folded facet response: %+v", res)
	}
}
