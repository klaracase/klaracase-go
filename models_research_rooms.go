package klaracase

import "encoding/json"

// ResearchRoomOrganization names the organization that holds the room.
type ResearchRoomOrganization struct {
	// Name is the name of the organization.
	Name string `json:"name"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// ResearchRoomCounts summarizes the sources and connections in the room.
type ResearchRoomCounts struct {
	// SourcesPassed is the number of sources passed in the request.
	SourcesPassed int `json:"sources_passed"`
	// Decisions is the number of decision sources.
	Decisions int `json:"decisions"`
	// Norms is the number of statute norm sources.
	Norms int `json:"norms"`
	// Guidance is the number of administrative guidance sources.
	Guidance int `json:"guidance"`
	// SourcesDropped is the number of passed sources that were dropped.
	SourcesDropped int `json:"sources_dropped"`
	// ConnectionsPassed is the number of connections passed in the request.
	ConnectionsPassed int `json:"connections_passed"`
	// ConnectionsKept is the number of passed connections confirmed in the citation graph.
	ConnectionsKept int `json:"connections_kept"`
	// ConnectionsDropped is the number of passed connections not held in the citation graph.
	ConnectionsDropped int `json:"connections_dropped"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// ResearchRoomDroppedConnection explains why connections were dropped.
type ResearchRoomDroppedConnection struct {
	// Reason is why the connections were dropped, for example "not_in_graph".
	Reason string `json:"reason"`
	// Count is how many connections were dropped for this reason.
	Count int `json:"count"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// ResearchRoomAllowance describes the plan room allowance.
type ResearchRoomAllowance struct {
	// Included is how many rooms are included in the plan per credit period.
	Included int `json:"included"`
	// Used is how many included rooms have been used in this credit period.
	Used int `json:"used"`
	// Left is how many included rooms remain.
	Left int `json:"left"`
	// Period is the credit period type, for example "credit_period".
	Period string `json:"period"`
	// NextRoomCredits is the cost for the next room (0 when covered by allowance).
	NextRoomCredits int `json:"next_room_credits"`
	// PriceAfter is the price in credits per room after the allowance is exhausted.
	PriceAfter int `json:"price_after"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// ResearchRoomPrice details the price of creating or previewing the room.
type ResearchRoomPrice struct {
	// Credits is the credit cost of creating the room.
	Credits int `json:"credits"`
	// CoveredByPlan is true when the room is covered by the plan allowance.
	CoveredByPlan bool `json:"covered_by_plan"`
	// AlreadyHeld is true when the organization already held this room.
	AlreadyHeld bool `json:"already_held"`
	// SourcesIncluded is true when reading sources from the room costs no further credits.
	SourcesIncluded bool `json:"sources_included"`
	// Allowance describes the plan allowance status.
	Allowance *ResearchRoomAllowance `json:"allowance,omitempty"`
	// Says explains the pricing in human words.
	Says string `json:"says"`
	// Extra holds unknown keys.
	Extra map[string]json.RawMessage `json:"-"`
}

// ResearchRoomResponse is the answer of ResearchRooms.Create, covering both preview and stored shapes.
type ResearchRoomResponse struct {
	Envelope
	// Status is "preview" for a preview, or "ready", "building", "declined", "failed" for a stored room.
	Status string `json:"status"`
	// Organization names the target organization.
	Organization *ResearchRoomOrganization `json:"organization,omitempty"`
	// Question is the question the room answers.
	Question string `json:"question,omitempty"`
	// Name is the optional user-provided title.
	Name *string `json:"name"`
	// Counts summarizes sources and connections.
	Counts *ResearchRoomCounts `json:"counts,omitempty"`
	// DroppedConnections lists dropped connections by reason.
	DroppedConnections []ResearchRoomDroppedConnection `json:"dropped_connections,omitempty"`
	// UnknownSources lists source citations that could not be resolved.
	UnknownSources []string `json:"unknown_sources"`
	// NotRoomSources lists sources that are not valid room sources.
	NotRoomSources []string `json:"not_room_sources"`
	// Price describes the price in credits and allowance status.
	Price *ResearchRoomPrice `json:"price,omitempty"`
	// NextStep instructs the caller on next actions.
	NextStep string `json:"next_step,omitempty"`

	// Stored room fields (present when confirmed: true)
	// RoomURL is the address of the stored research room.
	RoomURL string `json:"room_url,omitempty"`
	// RoomID is the identifier of the stored room.
	RoomID string `json:"room_id,omitempty"`
	// Created is true when a new room was stored, false when already held.
	Created *bool `json:"created,omitempty"`
	// PaidWith indicates payment method: "plan_allowance", "credits", "already_held", etc.
	PaidWith string `json:"paid_with,omitempty"`
	// Allowance describes the plan allowance on a stored room.
	Allowance *ResearchRoomAllowance `json:"allowance,omitempty"`
	// Failure describes the failure reason when Status is "failed".
	Failure string `json:"failure,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *ResearchRoomOrganization) UnmarshalJSON(b []byte) error {
	type plain ResearchRoomOrganization
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *ResearchRoomCounts) UnmarshalJSON(b []byte) error {
	type plain ResearchRoomCounts
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *ResearchRoomDroppedConnection) UnmarshalJSON(b []byte) error {
	type plain ResearchRoomDroppedConnection
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *ResearchRoomAllowance) UnmarshalJSON(b []byte) error {
	type plain ResearchRoomAllowance
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *ResearchRoomPrice) UnmarshalJSON(b []byte) error {
	type plain ResearchRoomPrice
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}

// UnmarshalJSON implements json.Unmarshaler and keeps unknown keys in Extra.
func (x *ResearchRoomResponse) UnmarshalJSON(b []byte) error {
	type plain ResearchRoomResponse
	return decodeWithExtra(b, (*plain)(x), &x.Extra)
}
