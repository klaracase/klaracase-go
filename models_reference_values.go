package klaracase

import "encoding/json"

// TatbestandskatalogEntry is one entry from the KBA Bundeseinheitlicher Tatbestandskatalog
// (BT-KAT-OWI).
type TatbestandskatalogEntry struct {
	// TBNR is the 6-digit Tatbestandsnummer, for example "137618".
	TBNR string `json:"tbnr"`
	// Text is the German offence wording from the catalogue.
	Text string `json:"text"`
	// RegelsatzEUR is the standard fine in EUR, or nil when none is stated.
	RegelsatzEUR *float64 `json:"regelsatz_eur"`
	// Unit is the monetary unit of RegelsatzEUR, for example "EUR".
	Unit string `json:"unit"`
	// Points is the FAER point count as recorded in the catalogue, or nil.
	Points *string `json:"points"`
	// DrivingBan is the standard driving ban duration (for example "1 Monat"), or nil.
	DrivingBan *string `json:"driving_ban"`
	// ProbationCategory is the driver probation category ("A" or "B"), or nil.
	ProbationCategory *string `json:"probation_category"`
	// Norms lists the cited statutory norms for the offence.
	Norms string `json:"norms"`
	// BKat is the Bußgeldkatalog reference number (for example "132.3"), or nil.
	BKat *string `json:"bkat"`
	// Table names the referenced speed or distance table, or nil.
	Table *string `json:"table"`
	// Qualifier carries any catalogue qualifier note, or nil.
	Qualifier *string `json:"qualifier"`
	// ValidFrom is the first date this entry was valid (YYYY-MM-DD).
	ValidFrom Date `json:"valid_from"`
	// ValidTo is the last date this entry was valid (YYYY-MM-DD), or nil while current.
	ValidTo *Date `json:"valid_to"`
	// Attribution is the mandatory KBA source attribution line.
	Attribution string `json:"attribution"`
	// SourceURL is the KBA catalogue page URL.
	SourceURL string `json:"source_url"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TatbestandskatalogFiltersApplied reports the search filters the server applied.
type TatbestandskatalogFiltersApplied struct {
	// TBNR is the Tatbestandsnummer filter, when set.
	TBNR string `json:"tbnr,omitempty"`
	// Query is the keyword or norm search query, when set.
	Query string `json:"query,omitempty"`
	// Limit is the maximum number of entries applied to the search.
	Limit int `json:"limit,omitempty"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TatbestandskatalogSource describes the KBA catalogue edition and mandatory attribution.
type TatbestandskatalogSource struct {
	// Name is the issuing authority name.
	Name string `json:"name"`
	// Catalogue is the catalogue title.
	Catalogue string `json:"catalogue"`
	// Edition is the catalogue edition, for example "15.1 Auflage".
	Edition string `json:"edition"`
	// AsOf is the catalogue edition date (YYYY-MM-DD).
	AsOf Date `json:"as_of"`
	// Attribution is the mandatory KBA attribution line.
	Attribution string `json:"attribution"`
	// URL is the KBA catalogue page URL.
	URL string `json:"url"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TatbestandskatalogSearchResponse is the answer of ReferenceValues.SearchTatbestandskatalog.
// It is free (0 credits).
type TatbestandskatalogSearchResponse struct {
	Envelope
	// Entries are the matching catalogue entries.
	Entries []TatbestandskatalogEntry `json:"entries"`
	// TotalReturned is the number of entries returned.
	TotalReturned int `json:"total_returned"`
	// HasMore is true when more entries matched than were returned.
	HasMore bool `json:"has_more"`
	// AsOf is the effective date the returned entries are valid on.
	AsOf Date `json:"as_of"`
	// FiltersApplied reports the filters applied by the server.
	FiltersApplied *TatbestandskatalogFiltersApplied `json:"filters_applied"`
	// Source describes the KBA catalogue edition and mandatory attribution.
	Source *TatbestandskatalogSource `json:"source"`
}

// TatbestandskatalogEntryResponse is the answer of ReferenceValues.GetTatbestandskatalog.
// It is free (0 credits).
type TatbestandskatalogEntryResponse struct {
	Envelope
	// Entry is the requested catalogue entry.
	Entry *TatbestandskatalogEntry `json:"entry"`
	// AsOf is the effective date the returned entry is valid on.
	AsOf Date `json:"as_of"`
	// Source describes the KBA catalogue edition and mandatory attribution.
	Source *TatbestandskatalogSource `json:"source"`
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TatbestandskatalogEntry) UnmarshalJSON(b []byte) error {
	type plain TatbestandskatalogEntry
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TatbestandskatalogFiltersApplied) UnmarshalJSON(b []byte) error {
	type plain TatbestandskatalogFiltersApplied
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TatbestandskatalogSource) UnmarshalJSON(b []byte) error {
	type plain TatbestandskatalogSource
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TatbestandskatalogSearchResponse) UnmarshalJSON(b []byte) error {
	type plain TatbestandskatalogSearchResponse
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TatbestandskatalogEntryResponse) UnmarshalJSON(b []byte) error {
	type plain TatbestandskatalogEntryResponse
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}
