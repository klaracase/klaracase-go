# Changelog

All notable changes to this project are written here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
This project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- First version of the Go client for the Klaracase REST API v1 (version 0.1.0).
- Request parameters have `json` tags and the `omitzero` option. Integer parameters are plain
  `int` (zero means "not set"). Booleans are `*bool`, with the helpers `Ptr`, `Bool`, `Int` and
  `String`.
- `Date` and `YearMonth` types, and typed enums: `Section`, `Jurisdiction`, `ArtifactKind`,
  `Statute`, `ArtifactType`, `Confidence`, `ResolutionStatus`, `MatchStrength`, `ReferenceType`
  and more.
- Client side validation that sends nothing on failure: missing required values, malformed dates,
  backwards date and Randnummer ranges, wrong datapackage size. It returns a `*ValidationError`
  with the code `client_validation`.
- Per-call options: `WithHeader`, `WithRequestTimeout` and `WithRequestMaxRetries`. Every
  service method takes `...RequestOption`.
- Typed response model: enums, `Date`, `time.Time` timestamps, `LawHit` and `DecisionHit`,
  ordered `FacetValues` with `Lookup`, `Finding.Excerpt`, and the accessors
  `CreditsRemaining()` and `Cost()` on every response.
- `*DecodeError` for a success status with a body that does not fit the types. It keeps the body.
- Tests that fail when a response type loses or leaves out a key of the example answers.
- Errors: `Method`, `URL`, `Header`, `Candidates`, `Successor`, `Unit`, `Cap` and `ResetsAt` on
  `*Error`; `RetryAfter()` (also from an HTTP date) and `Retryable()`; `MarshalJSON`; the helpers
  `IsNotFound`, `IsRateLimited`, `IsInsufficientCredits`, `IsValidation` and `IsPermission`; a
  `Code*` constant for each code of the API.
- `WaitUntilReady` with `WithPollInterval` and `WithPollRequestOptions`. The context is the only
  deadline; its end returns `*DocumentTimeoutError` (code `wait_timeout`).
- `WithLogger`: debug lines for retries and the deprecation warning, without token, query or body.
- `Decisions.SearchAll` and `Decisions.CitationsAll`: iterators over pages (`iter.Seq2`) with a
  required page limit.
- `agenttools` subpackage: `Tools()` and `Call()` for five tools for a language model.
- Runnable examples with an `httptest` server and `// Output:` lines.
- CI: Go 1.24, oldstable and stable; staticcheck, govulncheck, golangci-lint v2, `go mod tidy`
  check, shuffled race tests with coverage; actions pinned by SHA; Dependabot for actions.

- API 0.96.0, additive: `Credits.APIBudget` (`Cents`, `RateCentsPerCredit`, `CreditsAtRate`),
  `nil` when the organization has no budget and may not load one; unknown keys are kept.
  `InsufficientCreditsError` gains `Reason` (open type `InsufficientCreditsReason`, with
  `ReasonAPIBudgetEmpty`, `ReasonAPIBudgetNotAvailable` and the reserved
  `ReasonPlanCreditsExhausted`) and `TopUpURL`. New `TokenLimitReachedError` (`Unit`, `Cap`,
  `Spent`, `ResetsAt`, `ResetsAtRaw`, `SettingsURL`; no `Cost`, no `Balance`), `IsTokenLimitReached`
  and `CodeTokenLimitReached`. A token limit also matches `errors.As` for
  `*InsufficientCreditsError` and `IsInsufficientCredits`. Neither 402 is retried. The URLs are for
  a human admin; the SDK never opens them. `InsufficientCreditsError.APIBudget` holds the optional
  `api_budget` object of the 402 problem, `nil` when the problem has none.
- `agenttools`: the slim credits carry `api_budget`; the error text of `insufficient_credits` and
  `token_limit_reached` adds `next_step` (stop, do not open a link, tell the user).
- Conformance pack: 106 cases (four new for 0.96.0). README section "Credits, API budget and
  limits".

- API 0.122.0, additive:
  - New `Guidance` service (`client.Guidance.Get`) for administrative guidance texts (BMF letters,
    Richtlinien sections) with optional `Section` and `MaxChars` query parameters.
  - New `ResearchRooms` service (`client.ResearchRooms.Create`) for previewing and storing research
    rooms, with `CreateResearchRoomParams` (`Question`, `Sources`, `Name`, `Connections`, `Order`,
    `Groups`, `Curate`, `Confirmed`) and `ResearchRoomResponse` covering preview and stored shapes.
  - `client.Search`: optional `Types []string` parameter serialized as `types[]=...`, and new
    `Guidance` section in `CrossTypeSearchResponse.Sections` and `SectionTotals`.
  - `client.Norms.Get`: optional `AsOf string` query parameter (`as_of`) for historical versions.
  - `client.Corpus.Facets`: new facet fields `FacetIssuer`, `FacetGuidanceKind` and `FacetSubjectArea`.
  - New error codes: `CodeStatuteCap`, `CodeSourcesUnresolved`, `CodeCurateAutoUnavailable` and
    `CodeRoomLimit`.
  - Contract fixtures synced from API 0.122.0.

- API 0.125.0, additive (includes 0.123.0, 0.124.0 and 0.125.0):
  - New `ReferenceValues` service (`client.ReferenceValues.SearchTatbestandskatalog` and
    `client.ReferenceValues.GetTatbestandskatalog`) for the KBA Bundeseinheitlicher
    Tatbestandskatalog (BT-KAT-OWI), with `TatbestandskatalogSearchParams`,
    `TatbestandskatalogGetParams`, `TatbestandskatalogSearchResponse`,
    `TatbestandskatalogEntryResponse`, `TatbestandskatalogEntry`,
    `TatbestandskatalogFiltersApplied` and `TatbestandskatalogSource`. Both calls are free
    (0 credits).
  - Interstate treaties (Staatsverträge) on `client.Norms.Get`: new `NormResponse.Treaty`
    (`*NormTreaty`) with typed nested metadata (`TreatyWork`, `TreatyEdition`,
    `TreatyInstrument`, `TreatyStand`, `TreatyRelatedInstrument`, `TreatyLand`,
    `TreatyVersionWindow`, `TreatyOtherEdition`, `TreatyServedCopy`), nullable
    `NormLaw.UpstreamLastSeenAt` and `NormVersion.SourceLastSeenAt`, and flexible
    `NormVersion.SourceFetchedAt` (`*string`) accepting both RFC 3339 timestamps and
    YYYY-MM-DD dates.
  - New error code `CodeEditionNotInForce` (`edition_not_in_force`, HTTP 422, non-retryable)
    and documented norm 404 `detail_code` values (`edition_unknown`, `treaty_copy_unavailable`,
    `treaty_version_not_held`).
  - Widened `cited_statutes` constants in `enums.go` and `agenttools`: added `StatuteFeV`,
    `StatuteStVZO`, `StatuteFZV`, `StatutePflVG`, `StatuteBKatV` and `StatuteKfzPflVV`.
  - Marked `CoverageRange.Sources` and `CoverageRange.Note` deprecated (always empty since API
    0.125.0), and updated `BranchPatent` docs to cover Bundespatentgericht and EPO Boards of Appeal.
  - Synced contract fixtures, examples and `corpus.coverage.not_metered.json` from API 0.125.0.

- API 0.126.0, additive:
  - New HTTP 403 feature-module refusal codes in `codes.go`: `CodeFeatureDisabledByOrganization`
    (`feature_disabled_by_organization`), `CodePlanRequired` (`plan_required`) and
    `CodeResellerTenantForbidden` (`reseller_tenant_forbidden`), all non-retryable and classified
    as `*PermissionError`, with `PermissionError.FeatureModule` exposing the `feature_module`
    problem member.
  - `client.Decisions.Search`: added optional `Spruchkoerper`, `Area` and typed `Sort`
    (`DecisionSort`: `DecisionSortRelevance`, `DecisionSortMostCited`) query parameters,
    `DecisionSearchResponse.Sort`, and optional `ProceduralOutcomes` / `ProceduralOutcomeNote`
    (`ProceduralOutcome`, `ProceduralOutcomeDecidedBy`) on `DecisionHit`, `DecisionResponse` and
    `MatchedDecision`. Wired into `agenttools`.
  - `client.Decisions.Get`: added optional `PassagesFor` query parameter (1 to 5 claim strings,
    serialized as `passages_for[]`), `DecisionResponse.PassagesFor`
    (`[]DecisionPassageClaimMatch`, `DecisionPassageMatch`) and `DecisionResponse.PassagesForNote`,
    and documented official reporter citations (`BVerfGE`, corroborated `BGHZ`/`BGHSt`/`BSGE`/
    `BAGE`/`BFHE`/`BVerwGE`/`BVerfGK`). Wired into `agenttools`.
  - `client.Corpus.Coverage`: added optional folded facet query parameters `FacetField`,
    `FacetType`, `FacetNorm` (required when `FacetField == FacetCitedNorms`) and `FacetPrefix`
    (preserving trailing spaces), plus optional folded facet fields on `CoverageResponse`.
  - `client.CitationChecks.Create`: added optional `IssueSeal` (`*bool`) and `ProjectID` body
    fields and `CitationCheckRun.VerificationSeal` (`*VerificationSeal`). Wired into `agenttools`.
  - `client.ResearchRooms.Create`: added optional `ProjectID` body field.
  - Synced `testdata/contract/CONTRACT.md` and `testdata/examples/*.json` from API 0.126.0 and
    added a contract parameter drift guard in `drift_test.go` explicitly allowlisting the
    Scribe/MCP-only `references` parameter on `GET /norms/{reference}`.

### Docs

- Docs: credit period wording. Credits renew per credit period: the UTC calendar month for free organizations, the paid billing period for subscribers. Unused credits do not roll over. The docs said "calendar month" for every organization.

### Changed

- Before 0.1.0 is published: `WaitParams` is gone (use `WithPollInterval`), `SearchHit` is split
  into `LawHit` and `DecisionHit`, `*ConfigurationError` now holds an `*Error` so `AsError`
  finds it, and the deprecation handler runs once per endpoint and client, not once per process.
- `Decisions.Get` and the other methods return the typed enums and `Date` where they returned
  plain strings.

### Notes

- Pages of a paginated search count against the rate limit. By the contract, they should cost no
  extra credits in the same credit period. Check `Credits` on a response before you rely on it.
