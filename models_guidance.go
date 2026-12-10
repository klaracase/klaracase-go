package klaracase

import (
	"encoding/json"
	"time"
)

// GuidanceSection names the section of an administrative guidance text.
type GuidanceSection struct {
	// Anchor is the section anchor, for example "R 4.5".
	Anchor string `json:"anchor"`
	// Title is the section title.
	Title string `json:"title"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// GuidanceVersion describes the version of an administrative guidance text.
type GuidanceVersion struct {
	// ID is the UUID of the version.
	ID string `json:"id"`
	// SourceFetchedAt is the time the text was fetched.
	SourceFetchedAt time.Time `json:"source_fetched_at"`
	// TextHeldFrom is the earliest date this text was held.
	TextHeldFrom Date `json:"text_held_from"`
	// TextHeldUntil is the latest date this text was held, or nil.
	TextHeldUntil *Date `json:"text_held_until"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// GuidanceLinks holds follow-up links for administrative guidance.
type GuidanceLinks struct {
	// SelfURL is the path to read this guidance text.
	SelfURL string `json:"self_url"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// GuidanceResponse is the answer of Guidance.Get: one German administrative guidance text.
type GuidanceResponse struct {
	Envelope
	// ID is the UUID of the guidance text.
	ID string `json:"id"`
	// ArtifactType is "ADMIN_GUIDANCE".
	ArtifactType ArtifactType `json:"artifact_type"`
	// RequestedReference is the citation as requested, for example "R 4.5 EStR".
	RequestedReference string `json:"requested_reference"`
	// Fundstelle is the official citation.
	Fundstelle string `json:"fundstelle"`
	// Title is the full title of the guidance document.
	Title string `json:"title"`
	// Abbreviation is the short abbreviation, for example "EStR".
	Abbreviation string `json:"abbreviation"`
	// Issuer is the issuing authority, for example "BMF".
	Issuer string `json:"issuer"`
	// GuidanceKind is the kind of guidance, for example "directive" or "letter".
	GuidanceKind string `json:"guidance_kind"`
	// IssuedAt is the issue date.
	IssuedAt Date `json:"issued_at"`
	// ReferenceNumber is the file or reference number, or nil.
	ReferenceNumber *string `json:"reference_number"`
	// GazetteCite is the gazette citation, for example "BStBl I 2012 Sondernummer 1".
	GazetteCite *string `json:"gazette_cite"`
	// SubjectArea is the subject area, for example "Einkommensteuer".
	SubjectArea string `json:"subject_area"`
	// SubjectAreaLabel is the human-readable subject area label.
	SubjectAreaLabel string `json:"subject_area_label"`
	// ValidFrom is the start of the validity period.
	ValidFrom *Date `json:"valid_from"`
	// Lifecycle is the current lifecycle status, for example "current".
	Lifecycle string `json:"lifecycle"`
	// LifecycleBasis is the basis of the lifecycle determination.
	LifecycleBasis string `json:"lifecycle_basis"`
	// Supersedes is the previous guidance reference, or nil.
	Supersedes *string `json:"supersedes"`
	// SupersededBy is the successor guidance reference, or nil.
	SupersededBy *string `json:"superseded_by"`
	// SourceURL is the web address of the guidance text at the source.
	SourceURL string `json:"source_url"`
	// CorpusURL is the address of the guidance text on klaracase.de.
	CorpusURL string `json:"corpus_url"`
	// Attribution is the source attribution line.
	Attribution string `json:"attribution"`
	// Scope indicates whether the text is a "section" or a whole letter ("letter").
	Scope string `json:"scope"`
	// Section names the section anchor and title when Scope is "section".
	Section *GuidanceSection `json:"section"`
	// Text is the guidance text.
	Text string `json:"text"`
	// TextLength is the character length of Text.
	TextLength int `json:"text_length"`
	// Truncated is true when Text is shorter than the full section/letter.
	Truncated bool `json:"truncated"`
	// Version describes the stored text version.
	Version *GuidanceVersion `json:"version"`
	// Links holds follow-up links.
	Links *GuidanceLinks `json:"links"`
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *GuidanceSection) UnmarshalJSON(b []byte) error {
	type plain GuidanceSection
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *GuidanceVersion) UnmarshalJSON(b []byte) error {
	type plain GuidanceVersion
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *GuidanceLinks) UnmarshalJSON(b []byte) error {
	type plain GuidanceLinks
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *GuidanceResponse) UnmarshalJSON(b []byte) error {
	type plain GuidanceResponse
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}
