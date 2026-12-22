package klaracase

import (
	"encoding/json"
	"time"
)

// NormLaw describes the statute that a norm belongs to.
type NormLaw struct {
	// ID is the UUID of the statute.
	ID string `json:"id"`
	// Abbreviation is the abbreviation, for example "BGB".
	Abbreviation string `json:"abbreviation"`
	// SourceAbbreviation is the abbreviation in the source.
	SourceAbbreviation string `json:"source_abbreviation"`
	// OfficialName is the full name, for example "Bürgerliches Gesetzbuch".
	OfficialName string `json:"official_name"`
	// LawLevel is the level of the statute, for example "BUND", "LAND" or "EU".
	LawLevel string `json:"law_level"`
	// Jurisdiction is DE, EU or a Land code such as "DE-SH".
	Jurisdiction Jurisdiction `json:"jurisdiction"`
	// SourceURL is the address of the page the norm text comes from.
	SourceURL string `json:"source_url"`
	// UpstreamStatus is the state of the source, for example "confirmed" or "unchecked".
	UpstreamStatus string `json:"upstream_status"`
	// UpstreamLastSeenAt is the last time the source was seen, or nil when unchecked. The server
	// writes it as a UTC instant; it is parsed to the same instant.
	UpstreamLastSeenAt *time.Time `json:"upstream_last_seen_at"`
	// UpstreamMissingSince is the time the source went missing, or nil.
	UpstreamMissingSince *time.Time `json:"upstream_missing_since"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormText is the text of one norm.
type NormText struct {
	// Number is the norm number, for example "§ 535" or "Art. 6".
	Number string `json:"number"`
	// Title is the title of the norm.
	Title string `json:"title"`
	// Lifecycle is the state of the norm, for example "current".
	Lifecycle string `json:"lifecycle"`
	// Text is the current consolidated text.
	Text string `json:"text"`
	// AbsatzIdentifiers lists the paragraph identifiers of the norm.
	AbsatzIdentifiers []string `json:"absatz_identifiers"`
	// Chars is the length of Text in characters.
	Chars int `json:"chars"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormQualifier reports whether a part of the requested reference (for example "Abs. 1")
// was found in the norm.
type NormQualifier struct {
	// Type is the kind of part, for example "Abs.".
	Type string `json:"type"`
	// Value is the value, for example "1".
	Value string `json:"value"`
	// Checked is true when the API checked this part.
	Checked bool `json:"checked"`
	// Present is true when the part exists in the norm.
	Present bool `json:"present"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormVersion describes the version of the statute text that was served.
type NormVersion struct {
	// ID is the UUID of the version.
	ID string `json:"id"`
	// LastAmendmentDate is the date of the last amendment.
	LastAmendmentDate Date `json:"last_amendment_date"`
	// LastAmendmentDateBasis says where LastAmendmentDate comes from.
	LastAmendmentDateBasis string `json:"last_amendment_date_basis"`
	// SourceFetchedAt is when the text was fetched: an RFC 3339 timestamp for federal and EU
	// norms, a YYYY-MM-DD date for interstate treaty norms, or nil.
	SourceFetchedAt *string `json:"source_fetched_at"`
	// SourceLastSeenAt is the last time the source was seen, or nil when unchecked.
	SourceLastSeenAt *time.Time `json:"source_last_seen_at"`
	// AsOf is the historical date the text was served for, or nil for the current text.
	AsOf *Date `json:"as_of"`
	// TextHeldFrom is the earliest date this text version was held.
	TextHeldFrom *Date `json:"text_held_from"`
	// TextHeldUntil is the latest date this text version was held, or nil.
	TextHeldUntil *Date `json:"text_held_until"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormStatutes describes the reader's daily statute allowance.
type NormStatutes struct {
	// Remaining is how many statute views remain today.
	Remaining int `json:"remaining"`
	// Cap is the daily statute view cap.
	Cap int `json:"cap"`
	// ResetsAt is when the allowance resets (midnight Europe/Berlin).
	ResetsAt time.Time `json:"resets_at"`
	// Scope is the allowance scope (e.g. "user").
	Scope string `json:"scope"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormNeighbours names the norms before and after.
type NormNeighbours struct {
	// Previous is the previous norm, or nil.
	Previous *string `json:"previous"`
	// Next is the next norm, or nil.
	Next *string `json:"next"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormLink describes a follow-up call as a tool name and its arguments.
type NormLink struct {
	// Tool is the MCP tool name that makes the call.
	Tool string `json:"tool"`
	// Arguments are the tool arguments. The values are kept raw.
	Arguments map[string]json.RawMessage `json:"arguments"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormLinks holds follow-up links.
type NormLinks struct {
	// DecisionsCiting describes the search for decisions that cite this norm.
	DecisionsCiting *NormLink `json:"decisions_citing"`
	// DecisionsCitingURL is the same search as a path below the host.
	DecisionsCitingURL string `json:"decisions_citing_url"`
	// SelfURL is the path of this norm.
	SelfURL string `json:"self_url"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyWork identifies the interstate treaty work behind a treaty norm.
type TreatyWork struct {
	// Key is the machine identifier of the treaty work, for example "glustv".
	Key string `json:"key"`
	// Title is the title of the treaty work.
	Title string `json:"title"`
	// Abbreviation is the common abbreviation of the treaty work, for example "GlüStV".
	Abbreviation string `json:"abbreviation"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyInstrument describes the publishing or amending treaty instrument of an edition.
type TreatyInstrument struct {
	// Title is the title of the publishing treaty or amending treaty.
	Title string `json:"title"`
	// SignedOn is the signing date (YYYY-MM-DD), or nil where signing dates vary across Länder.
	SignedOn *Date `json:"signed_on"`
	// SignedNote gives signing context when no single signing date applies, or nil.
	SignedNote *string `json:"signed_note"`
	// GazetteReference is the single gazette reference when applicable, or nil when published per Land.
	GazetteReference *string `json:"gazette_reference"`
	// GazetteNote explains gazette publication, or nil.
	GazetteNote *string `json:"gazette_note"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyStand names the latest amending treaty reflected in an edition.
type TreatyStand struct {
	// Instrument is the name of the amending treaty.
	Instrument string `json:"instrument"`
	// InForceFrom is the effective date of the amending treaty (YYYY-MM-DD), or nil.
	InForceFrom *Date `json:"in_force_from"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyRelatedInstrument describes an amending treaty associated with an edition.
type TreatyRelatedInstrument struct {
	// Title is the title of the amending treaty.
	Title string `json:"title"`
	// Signed states when the amending treaty was signed, or nil.
	Signed *string `json:"signed"`
	// InForceFrom is the effective date of the amending treaty (YYYY-MM-DD), or nil when pending.
	InForceFrom *Date `json:"in_force_from"`
	// Note gives additional context on the amending treaty, or nil.
	Note *string `json:"note"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyLand describes one participating Land's ratification and gazette record for a treaty edition.
type TreatyLand struct {
	// StateCode is the two-letter ISO Land code, for example "SH" or "BY".
	StateCode string `json:"state_code"`
	// InForceFrom is the in-force date for this Land (YYYY-MM-DD), or nil.
	InForceFrom *Date `json:"in_force_from"`
	// Approval names the Land approval law or parliamentary consent, or nil.
	Approval *string `json:"approval"`
	// GazetteReference is the Land gazette citation, or nil.
	GazetteReference *string `json:"gazette_reference"`
	// Notice names the entry-into-force notice in the Land gazette, or nil.
	Notice *string `json:"notice"`
	// Status is the verification status for this Land entry (for example "official", "lead", "not_found"), or nil.
	Status *string `json:"status"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyEdition describes the edition of an interstate treaty that was served.
type TreatyEdition struct {
	// Key is the edition identifier, for example "2021".
	Key string `json:"key"`
	// Label is the edition citation label, for example "GlüStV 2021".
	Label string `json:"label"`
	// OfficialTitle is the full title of this edition.
	OfficialTitle string `json:"official_title"`
	// Instrument describes the publishing or amending treaty instrument.
	Instrument *TreatyInstrument `json:"instrument"`
	// InForceFrom is the edition in-force start date (YYYY-MM-DD).
	InForceFrom Date `json:"in_force_from"`
	// InForceUntil is the edition in-force end date (YYYY-MM-DD), or nil while in force.
	InForceUntil *Date `json:"in_force_until"`
	// Lifecycle is the edition lifecycle as of the call date ("current", "superseded" or "repealed").
	Lifecycle string `json:"lifecycle"`
	// Stand names the latest amending treaty reflected in this edition, or nil.
	Stand *TreatyStand `json:"stand"`
	// RelatedInstruments lists amending treaties associated with this edition.
	RelatedInstruments []TreatyRelatedInstrument `json:"related_instruments"`
	// Lands lists the participating Länder with their approval laws and gazette citations.
	Lands []TreatyLand `json:"lands"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyVersionWindow is the validity window of the served treaty version slice.
type TreatyVersionWindow struct {
	// From is the start date of the served treaty version slice (YYYY-MM-DD).
	From Date `json:"from"`
	// Until is the end date of the served treaty version slice (YYYY-MM-DD), or nil while open-ended.
	Until *Date `json:"until"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyOtherEdition summarizes another edition of the same treaty work.
type TreatyOtherEdition struct {
	// Edition is the edition identifier, for example "2012".
	Edition string `json:"edition"`
	// Label is the edition citation label, for example "GlüStV 2012".
	Label string `json:"label"`
	// InForceFrom is the edition in-force start date (YYYY-MM-DD).
	InForceFrom Date `json:"in_force_from"`
	// InForceUntil is the edition in-force end date (YYYY-MM-DD), or nil while in force.
	InForceUntil *Date `json:"in_force_until"`
	// Lifecycle is "current", "superseded" or "repealed".
	Lifecycle string `json:"lifecycle"`
	// HoldsProvision is true when this other edition holds the requested provision.
	HoldsProvision bool `json:"holds_provision"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// TreatyServedCopy identifies the Land portal copy from which the served treaty text was read.
type TreatyServedCopy struct {
	// StateCode is the two-letter code of the Land whose portal copy was served, or nil.
	StateCode *string `json:"state_code"`
	// PinnedAs is "reference_land" (edition default) or "provision_exception" (per-provision override).
	PinnedAs string `json:"pinned_as"`
	// SourceURL is the Land portal page for the served copy, or nil if not recorded.
	SourceURL *string `json:"source_url"`
	// RetrievedAt is the date the served Land copy was retrieved (YYYY-MM-DD), or nil.
	RetrievedAt *Date `json:"retrieved_at"`
	// ValidFrom is the validity start stated on the Land portal copy (YYYY-MM-DD), or nil.
	ValidFrom *Date `json:"valid_from"`
	// ValidTo is the validity end stated on the Land portal copy (YYYY-MM-DD), or nil.
	ValidTo *Date `json:"valid_to"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormTreaty discloses interstate treaty (Staatsvertrag) provenance and caveats. It is present
// only when the served norm belongs to an interstate treaty, and nil on federal and EU norms.
type NormTreaty struct {
	// Key is the stable provision key within the edition, for example "glustv/2021/§4".
	Key string `json:"key"`
	// VersionKey is the stable version key including the served slice start date.
	VersionKey string `json:"version_key"`
	// Work identifies the treaty work.
	Work *TreatyWork `json:"work"`
	// Edition describes the served edition and its participating Länder.
	Edition *TreatyEdition `json:"edition"`
	// EditionSelectedBy says how the edition was chosen: "citation", "date" or "only_edition_holding_provision".
	EditionSelectedBy string `json:"edition_selected_by"`
	// DateUsed is the date (YYYY-MM-DD) used to choose the edition and text version.
	DateUsed Date `json:"date_used"`
	// Version is the validity window of the served treaty version slice.
	Version *TreatyVersionWindow `json:"version"`
	// OtherEditions lists other editions of the same treaty work.
	OtherEditions []TreatyOtherEdition `json:"other_editions"`
	// ServedCopy identifies the Land portal copy the served text was read from.
	ServedCopy *TreatyServedCopy `json:"served_copy"`
	// Reading is the machine token stating the reading status ("unofficial_consolidated_reading").
	Reading string `json:"reading"`
	// ReadingNotice is the caveat that each Land gazette is authoritative.
	ReadingNotice string `json:"reading_notice"`
	// ImplementingLawsNote notes that Land implementing laws are separate state law and not included, or nil.
	ImplementingLawsNote *string `json:"implementing_laws_note"`
	// WordingUncertain is true when an unresolved wording difference across Land copies is open.
	WordingUncertain bool `json:"wording_uncertain"`
	// WordingNote describes any open wording difference when WordingUncertain is true, or nil.
	WordingNote *string `json:"wording_note"`
	// ProvisionNote is a provision-specific caveat, or nil.
	ProvisionNote *string `json:"provision_note"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// NormResponse is the answer of Norms.Get. It is free within the daily statute allowance.
type NormResponse struct {
	Envelope
	// Reference is the canonical reference that was served, for example "§ 535 BGB".
	Reference string `json:"reference"`
	// RequestedReference is the reference as the caller asked, for example "§ 535 Abs. 1 BGB".
	RequestedReference string `json:"requested_reference"`
	// CorpusURL is the address of the statute on klaracase.de.
	CorpusURL string `json:"corpus_url"`
	// Law describes the statute.
	Law *NormLaw `json:"law"`
	// Norm holds the text.
	Norm *NormText `json:"norm"`
	// RequestedQualifiers reports the parts of the requested reference.
	RequestedQualifiers []NormQualifier `json:"requested_qualifiers"`
	// Version describes the text version.
	Version *NormVersion `json:"version"`
	// Neighbours names the previous and next norm.
	Neighbours *NormNeighbours `json:"neighbours"`
	// Links holds follow-up links.
	Links *NormLinks `json:"links"`
	// Treaty discloses interstate treaty metadata when the norm belongs to a Staatsvertrag.
	// It is nil for federal and EU norms.
	Treaty *NormTreaty `json:"treaty,omitempty"`
	// Statutes describes the reader's daily statute allowance.
	Statutes *NormStatutes `json:"statutes,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormLaw) UnmarshalJSON(b []byte) error {
	type plain NormLaw
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormText) UnmarshalJSON(b []byte) error {
	type plain NormText
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormQualifier) UnmarshalJSON(b []byte) error {
	type plain NormQualifier
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormVersion) UnmarshalJSON(b []byte) error {
	type plain NormVersion
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormStatutes) UnmarshalJSON(b []byte) error {
	type plain NormStatutes
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormNeighbours) UnmarshalJSON(b []byte) error {
	type plain NormNeighbours
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormLink) UnmarshalJSON(b []byte) error {
	type plain NormLink
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormLinks) UnmarshalJSON(b []byte) error {
	type plain NormLinks
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyWork) UnmarshalJSON(b []byte) error {
	type plain TreatyWork
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyInstrument) UnmarshalJSON(b []byte) error {
	type plain TreatyInstrument
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyStand) UnmarshalJSON(b []byte) error {
	type plain TreatyStand
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyRelatedInstrument) UnmarshalJSON(b []byte) error {
	type plain TreatyRelatedInstrument
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyLand) UnmarshalJSON(b []byte) error {
	type plain TreatyLand
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyEdition) UnmarshalJSON(b []byte) error {
	type plain TreatyEdition
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyVersionWindow) UnmarshalJSON(b []byte) error {
	type plain TreatyVersionWindow
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyOtherEdition) UnmarshalJSON(b []byte) error {
	type plain TreatyOtherEdition
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *TreatyServedCopy) UnmarshalJSON(b []byte) error {
	type plain TreatyServedCopy
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormTreaty) UnmarshalJSON(b []byte) error {
	type plain NormTreaty
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *NormResponse) UnmarshalJSON(b []byte) error {
	type plain NormResponse
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}
