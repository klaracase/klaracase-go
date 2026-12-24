package klaracase

import "io"

// A params struct can be a tool input for a language model. Its json tags are the wire names
// of the API, and a field that is not set is left out when the struct is marshaled. For every
// params struct the zero value is allowed; the fields that the API requires are named in the
// comment of the struct.
//
// An integer parameter is a plain int. Zero means "not set", because no integer parameter of
// the API accepts zero. A boolean parameter is a *bool, because false is a value the API
// accepts: use [Bool] or [Ptr].

// SearchDecisionsParams are the parameters of Decisions.Search. Query is required.
// An empty string, a zero number, a nil pointer and an empty slice are not sent. Use Bool to
// send false.
type SearchDecisionsParams struct {
	// Query is the search text in German legal phrasing, 2 to 500 characters. Required.
	Query string `json:"query"`
	// Court filters by court short form, for example "BGH".
	Court string `json:"court,omitzero"`
	// Branch filters by court branch (a jurisdiction, not a subject area).
	Branch Branch `json:"branch,omitzero"`
	// Spruchkoerper filters by chamber or senate (Spruchkörper), for example "VIII. Zivilsenat" (max 120 characters).
	Spruchkoerper string `json:"spruchkoerper,omitzero"`
	// Area filters by legal subject area (Rechtsgebiet), for example "Mietrecht" (max 120 characters).
	Area string `json:"area,omitzero"`
	// Sort orders results: DecisionSortRelevance (server default) or DecisionSortMostCited.
	Sort DecisionSort `json:"sort,omitzero"`
	// DocumentType filters by document type.
	DocumentType DocumentType `json:"document_type,omitzero"`
	// CitedNorm keeps decisions that cite this norm, for example "§ 906 BGB".
	CitedNorm string `json:"cited_norm,omitzero"`
	// CitedStatutes keeps decisions that cite any section of these statutes, for example StatuteStGB. Sent as cited_statutes[].
	CitedStatutes []Statute `json:"cited_statutes,omitzero"`
	// DateFrom is the earliest decision date.
	DateFrom Date `json:"date_from,omitzero"`
	// DateTo is the latest decision date. It must not be before DateFrom.
	DateTo Date `json:"date_to,omitzero"`
	// Mode is the retrieval mode.
	Mode Mode `json:"mode,omitzero"`
	// Limit is the number of results, 1 to 20. Zero leaves it to the server.
	Limit int `json:"limit,omitzero"`
	// Page is the page, 1 to 10. Zero leaves it to the server, which serves page 1.
	Page int `json:"page,omitzero"`
	// Bridge allows the server to add register terms to the query. The server default is true.
	Bridge *bool `json:"bridge,omitzero"`
}

// CrossTypeSearchParams are the parameters of Client.Search. Query is required.
type CrossTypeSearchParams struct {
	// Query is the search text in German legal phrasing, 2 to 500 characters. Required.
	Query string `json:"query"`
	// Jurisdiction narrows the statute section: DE, EU or XI.
	Jurisdiction Jurisdiction `json:"jurisdiction,omitzero"`
	// Court filters the decision section by court short form.
	Court string `json:"court,omitzero"`
	// Branch filters the decision section by court branch.
	Branch Branch `json:"branch,omitzero"`
	// DateFrom is the earliest decision date.
	DateFrom Date `json:"date_from,omitzero"`
	// DateTo is the latest decision date. It must not be before DateFrom.
	DateTo Date `json:"date_to,omitzero"`
	// Mode is the retrieval mode.
	Mode Mode `json:"mode,omitzero"`
	// DocumentType filters the decision section by document type.
	DocumentType DocumentType `json:"document_type,omitzero"`
	// CitedNorm keeps decisions that cite this norm.
	CitedNorm string `json:"cited_norm,omitzero"`
	// CitedStatutes keeps decisions that cite any section of these statutes. Sent as cited_statutes[].
	CitedStatutes []Statute `json:"cited_statutes,omitzero"`
	// Limit is the number of results per section, 1 to 10. Zero leaves it to the server.
	Limit int `json:"limit,omitzero"`
	// Types filters the sections to return: subset of "laws", "decisions", "guidance". Sent as types[].
	Types []string `json:"types,omitzero"`
	// Bridge allows the server to add register terms to the query. The server default is true.
	Bridge *bool `json:"bridge,omitzero"`
}

// GetDecisionParams are the optional parameters of Decisions.Get. The zero value reads the
// whole decision, up to the server default of 40000 characters.
type GetDecisionParams struct {
	// MaxChars is the most characters of text to return (minimum 500, server default 40000).
	MaxChars int `json:"max_chars,omitzero"`
	// RnFrom is the first Randnummer to return.
	RnFrom int `json:"rn_from,omitzero"`
	// RnTo is the last Randnummer to return. It must not be lower than RnFrom.
	RnTo int `json:"rn_to,omitzero"`
	// Section returns one named section instead of the whole text.
	Section Section `json:"section,omitzero"`
	// Court disambiguates an Aktenzeichen, for example "BGH".
	Court string `json:"court,omitzero"`
	// Date disambiguates an Aktenzeichen.
	Date Date `json:"date,omitzero"`
	// PassagesFor is an optional list of 1 to 5 claim strings (each 5 to 500 characters) to locate
	// top verbatim passages with Randnummer/section anchors locally inside this decision.
	// Sent as passages_for[].
	PassagesFor []string `json:"passages_for,omitzero"`
}

// CitationsParams are the optional parameters of Decisions.Citations. The zero value reads
// both directions at depth 1, page 1.
type CitationsParams struct {
	// Direction selects outgoing, incoming or both (server default).
	Direction Direction `json:"direction,omitzero"`
	// Depth is 1 (server default) or 2. Zero leaves it to the server.
	Depth int `json:"depth,omitzero"`
	// Page is the 1-based page, up to 20. Page above 1 needs depth 1. Zero leaves it to the server.
	Page int `json:"page,omitzero"`
	// Court disambiguates an Aktenzeichen.
	Court string `json:"court,omitzero"`
	// Date disambiguates an Aktenzeichen.
	Date Date `json:"date,omitzero"`
}

// GetNormParams are the optional parameters of Norms.Get. The zero value is allowed.
type GetNormParams struct {
	// Jurisdiction is DE or EU. It is only read when the abbreviation is ambiguous.
	Jurisdiction Jurisdiction `json:"jurisdiction,omitzero"`
	// AsOf is an optional historical date (YYYY-MM-DD).
	AsOf string `json:"as_of,omitzero"`
}

// GetGuidanceParams are the optional parameters of Guidance.Get.
type GetGuidanceParams struct {
	// Section is an optional anchor inside a set the reference names whole, e.g. "R 4.5" or "Abschn. 3.1".
	Section string `json:"section,omitzero"`
	// MaxChars is the maximum characters of text to return (default 40000, minimum 500).
	MaxChars int `json:"max_chars,omitzero"`
}

// CreateResearchRoomParams are the parameters of ResearchRooms.Create. Question is required.
type CreateResearchRoomParams struct {
	// Question is the user's question the room answers (3 to 500 characters). Required.
	Question string `json:"question"`
	// Sources are 1 to 40 sources of the room (decisions, norms and guidance texts).
	Sources []string `json:"sources,omitzero"`
	// Name is an optional title the user typed for the room.
	Name string `json:"name,omitzero"`
	// Connections are at most 120 connections between sources.
	Connections []ResearchRoomConnection `json:"connections,omitzero"`
	// Order specifies how the room orders its sources (e.g. "time", "court", "group").
	Order string `json:"order,omitzero"`
	// Groups defines lines of case law (at most 12).
	Groups []ResearchRoomGroup `json:"groups,omitzero"`
	// Curate is "passed" (default) or "auto".
	Curate string `json:"curate,omitzero"`
	// Confirmed is false (default) for a free preview, or true to store the room.
	Confirmed *bool `json:"confirmed,omitzero"`
	// ProjectID is an optional workspace project UUID to link this room to.
	ProjectID string `json:"project_id,omitzero"`
}

// ResearchRoomConnection connects two sources in a research room.
type ResearchRoomConnection struct {
	// From is one of the sources as passed.
	From string `json:"from"`
	// To is another source as passed.
	To string `json:"to"`
	// Kind is the relationship kind (e.g. "cites", "follows", "departs_from", "same_line", "applies_norm", "cites_norm").
	Kind string `json:"kind"`
	// ReasonCode is why the connection matters (e.g. "leading_decision", "confirms_line", "narrows", "extends", "opposite_view", "legal_basis").
	ReasonCode string `json:"reason_code,omitzero"`
}

// ResearchRoomGroup groups sources in a research room.
type ResearchRoomGroup struct {
	// ID is a short slug, e.g. "line-1".
	ID string `json:"id"`
	// Lead is the leading member of the group.
	Lead string `json:"lead,omitzero"`
	// Members are sources of the room belonging to this group.
	Members []string `json:"members"`
}

// CreateDatapackageParams are the parameters of Datapackages.Create. IDs is required.
type CreateDatapackageParams struct {
	// IDs are 1 to 10 decisions, each a UUID or an Aktenzeichen. Required. Order matters.
	IDs []string `json:"ids"`
	// IncludeCitations adds the outgoing citation edges. The server default is true.
	IncludeCitations *bool `json:"include_citations,omitzero"`
	// FullText serves whole judgments instead of excerpts. The server default is false.
	FullText *bool `json:"full_text,omitzero"`
	// MaxChars caps the text per decision when FullText is true (500 to 200000).
	MaxChars int `json:"max_chars,omitzero"`
}

// CreateCitationCheckParams are the parameters of CitationChecks.Create. Set exactly one of
// Text and DocumentID.
type CreateCitationCheckParams struct {
	// Text is the German legal text to check, 50 to 20000 characters.
	Text string `json:"text,omitzero"`
	// DocumentID is the id of an upload whose status is "ready". The check consumes the upload.
	DocumentID string `json:"document_id,omitzero"`
	// ReferenceDate is the document date. It dates statute citations that name no date.
	ReferenceDate Date `json:"reference_date,omitzero"`
	// IssueSeal requests an append-only, zero-PII verify.klaracase.de verification seal at 0 extra
	// credits. The server default is false.
	IssueSeal *bool `json:"issue_seal,omitzero"`
	// ProjectID is an optional workspace project UUID to link this citation check run to.
	ProjectID string `json:"project_id,omitzero"`
}

// UploadParams are the parameters of CitationCheckDocuments.Upload. File and Filename are
// required.
type UploadParams struct {
	// File is the content: a PDF, DOCX, Markdown or plain text file up to 25 MB. The client
	// reads it fully into memory before the first attempt, so a retry can send it again.
	File io.Reader `json:"-"`
	// Filename is the name sent with the file, for example "schriftsatz.pdf".
	Filename string `json:"filename,omitzero"`
	// ContentType is the media type of the file. It defaults to "application/octet-stream".
	ContentType string `json:"content_type,omitzero"`
}

// CoverageParams are the optional parameters of Corpus.Coverage. The zero value is allowed,
// except that FacetField == FacetCitedNorms requires FacetNorm.
type CoverageParams struct {
	// Branch limits the report to one court branch.
	Branch Branch `json:"branch,omitzero"`
	// Top caps the number of court rows, 1 to 100 (server default 20). Zero leaves it to the server.
	Top int `json:"top,omitzero"`
	// FacetField requests the indexed filter vocabulary for one field instead of coverage totals,
	// for example FacetCourtName or FacetCitedNorms. FacetCitedNorms requires FacetNorm.
	FacetField FacetField `json:"facet_field,omitzero"`
	// FacetType limits facet counts to decisions or statutes ("decision" or "law") when FacetField is set.
	FacetType ArtifactKind `json:"facet_type,omitzero"`
	// FacetNorm is required when FacetField is FacetCitedNorms: the norm family to list,
	// for example "§ 543 BGB" (max 120 characters).
	FacetNorm string `json:"facet_norm,omitzero"`
	// FacetPrefix keeps facet values starting with this case-insensitive prefix (max 120 characters).
	// Trailing spaces are preserved, for example "AG ".
	FacetPrefix string `json:"facet_prefix,omitzero"`
}

// FacetsParams are the optional parameters of Corpus.Facets. The zero value is allowed, except
// that the field cited_norms needs Norm.
type FacetsParams struct {
	// Type limits the counts to decisions or statutes. It is ignored for cited_norms.
	Type ArtifactKind `json:"type,omitzero"`
	// Norm is required for the cited_norms field: the norm whose family to list, for example "§ 543 BGB".
	Norm string `json:"norm,omitzero"`
	// Prefix keeps values that start with this text, case-insensitive.
	Prefix string `json:"prefix,omitzero"`
}

// TatbestandskatalogSearchParams are the parameters of ReferenceValues.SearchTatbestandskatalog.
// Set at least one of TBNR and Query.
type TatbestandskatalogSearchParams struct {
	// TBNR is a 6-digit Tatbestandsnummer, for example "141712". Required when Query is empty.
	TBNR string `json:"tbnr,omitzero"`
	// Query is a German keyword or norm search (2 to 200 characters), for example "Rotlicht"
	// or "§ 23 StVO". Required when TBNR is empty.
	Query string `json:"query,omitzero"`
	// AsOf returns entries valid on that date (YYYY-MM-DD) instead of today.
	AsOf Date `json:"as_of,omitzero"`
	// Limit caps the number of returned entries, 1 to 25 (server default 10). Zero leaves it to the server.
	Limit int `json:"limit,omitzero"`
}

// TatbestandskatalogGetParams are the optional parameters of ReferenceValues.GetTatbestandskatalog.
// The zero value is allowed.
type TatbestandskatalogGetParams struct {
	// AsOf returns the entry valid on that date (YYYY-MM-DD) instead of today.
	AsOf Date `json:"as_of,omitzero"`
}
