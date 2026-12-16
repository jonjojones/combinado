// Package agreement holds the rules of an agreement between two adults.
//
// It knows nothing about HTTP or storage. An Agreement changes only through its
// commands, which keep these rules:
//
//   - a sent version never changes; a change is a new version with no acceptances;
//   - only an explicit acceptance by both people of one exact version activates it;
//   - the active version governs until both have accepted its successor;
//   - history is only appended to, and events carry no personal data or free text;
//   - someone who may not see something cannot tell it from something that does not exist.
//
// State names and binding-moment semantics are provisional until counsel reviews them (D5).
package agreement

import (
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
)

// OfferTTL is the starting value from decision D5, for counsel to confirm.
const OfferTTL = 14 * 24 * time.Hour

var (
	// ErrNotFound also covers "not yours": it must reveal nothing.
	ErrNotFound              = errors.New("not found")
	ErrNotDraft              = errors.New("version is not a draft")
	ErrNotOpen               = errors.New("version is not open for a response")
	ErrClosed                = errors.New("agreement is closed")
	ErrStaleDraft            = errors.New("draft is based on an outdated version")
	ErrNoChange              = errors.New("proposal changes nothing")
	ErrNotAllowed            = errors.New("action is not allowed for this participant")
	ErrContentUnavailable    = errors.New("content is unavailable")
	ErrAdultRequired         = errors.New("adult affirmation is required")
	ErrMethodRequired        = errors.New("method affirmation is required")
	ErrChannelControlMissing = errors.New("channel control is required")
	ErrInvalidTemplate       = errors.New("invalid template id")
	ErrInvalidKey            = errors.New("invalid digest key")
	ErrCorrupt               = errors.New("stored agreement is inconsistent")
)

type ID string

// NewID returns a random UUIDv4. An ID is a name, never an authorization.
func NewID() ID {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return ID(fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]))
}

type Role string

const (
	RoleCreator Role = "creator"
	RoleInvitee Role = "invitee"
)

// Participant has no name or channel: names are erasable terms, channels live with identity.
type Participant struct {
	ID   ID
	Role Role
	// ChannelSuppliedBy records who typed the phone or email this participant proves control of.
	ChannelSuppliedBy Role
}

type VersionState string

const (
	VersionDraft      VersionState = "draft"
	VersionDiscarded  VersionState = "discarded" // an outdated draft, never sent
	VersionSent       VersionState = "sent"
	VersionActive     VersionState = "active"
	VersionDeclined   VersionState = "declined"
	VersionWithdrawn  VersionState = "withdrawn"
	VersionExpired    VersionState = "expired"
	VersionSuperseded VersionState = "superseded" // an offer overtaken before it was active
	VersionReplaced   VersionState = "replaced"   // was active until a successor was accepted
)

// State is derived from the versions and never stored separately.
type State string

const (
	StateDraft     State = "draft"
	StateAwaiting  State = "awaiting_acceptance"
	StateActive    State = "active"
	StateDeclined  State = "declined"
	StateWithdrawn State = "withdrawn"
	StateExpired   State = "expired"
)

type Version struct {
	ID ID
	// Number is assigned on sending. Zero means never sent, so visible to its author only.
	Number     int
	BaseID     ID
	AuthorID   ID
	State      VersionState
	Terms      Terms
	CreatedAt  time.Time
	SentAt     time.Time
	ExpiresAt  time.Time
	Digest     Digest
	Restricted time.Time // content hidden after review; separate from versioning
	Erased     time.Time // content removed; the fact of the version remains
}

func (v Version) contentAvailable() bool { return v.Restricted.IsZero() && v.Erased.IsZero() }

type ChannelKind string

const (
	ChannelEmail ChannelKind = "email"
	ChannelPhone ChannelKind = "phone"
)

// Acceptance records control of a channel, which is not proof of legal identity.
// It never holds the code or the channel value.
type Acceptance struct {
	VersionID           ID
	ParticipantID       ID
	At                  time.Time
	MethodClauseVersion string
	AdultAffirmed       bool
	AdultTextVersion    string
	Channel             ChannelKind
	ChannelVerifiedAt   time.Time
	ChannelSuppliedBy   Role
	Digest              Digest
}

type EventType string

const (
	EventCreated        EventType = "agreement_created"
	EventDraftStarted   EventType = "draft_started"
	EventDraftDiscarded EventType = "draft_discarded"
	EventSent           EventType = "version_sent"
	EventAccepted       EventType = "version_accepted"
	EventActivated      EventType = "version_activated"
	EventDeclined       EventType = "version_declined"
	EventWithdrawn      EventType = "version_withdrawn"
	EventExpired        EventType = "version_expired"
	EventSuperseded     EventType = "version_superseded"
	EventReplaced       EventType = "version_replaced"
	EventRestricted     EventType = "content_restricted"
	EventErased         EventType = "content_erased"
)

// Event has no field that could hold a name, channel, amount or free text (D6).
type Event struct {
	Seq       int
	Type      EventType
	ActorID   ID // empty for the system
	VersionID ID
	At        time.Time
}

// Snapshot is the complete stored form. It is for persistence, never for responses.
type Snapshot struct {
	ID           ID
	TemplateID   string
	CreatedAt    time.Time
	Participants [2]Participant
	Versions     []Version
	Acceptances  []Acceptance
	Events       []Event
}

type Agreement struct{ s Snapshot }

var templateID = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)

// New starts an agreement as the creator's private draft.
func New(template string, terms Terms, now time.Time) (*Agreement, error) {
	if template != "" && !templateID.MatchString(template) {
		return nil, ErrInvalidTemplate
	}
	terms = terms.normalized()
	if err := terms.check(false); err != nil {
		return nil, err
	}
	now = serverTime(now)
	creator := Participant{ID: NewID(), Role: RoleCreator, ChannelSuppliedBy: RoleCreator}
	invitee := Participant{ID: NewID(), Role: RoleInvitee, ChannelSuppliedBy: RoleCreator}
	draft := Version{ID: NewID(), AuthorID: creator.ID, State: VersionDraft, Terms: terms, CreatedAt: now}

	a := &Agreement{Snapshot{
		ID:           NewID(),
		TemplateID:   template,
		CreatedAt:    now,
		Participants: [2]Participant{creator, invitee},
		Versions:     []Version{draft},
	}}
	a.record(EventCreated, creator.ID, draft.ID, now)
	return a, nil
}

// Restore rebuilds an agreement from storage and refuses one that breaks the core rules.
func Restore(s Snapshot) (*Agreement, error) {
	p := s.Participants
	if s.ID == "" || len(s.Versions) == 0 || p[0].Role != RoleCreator || p[1].Role != RoleInvitee || p[0].ID == p[1].ID {
		return nil, ErrCorrupt
	}
	open, active := 0, 0
	for _, v := range s.Versions {
		switch v.State {
		case VersionDraft, VersionDiscarded, VersionDeclined, VersionWithdrawn,
			VersionExpired, VersionSuperseded, VersionReplaced:
		case VersionSent:
			open++
		default:
			return nil, ErrCorrupt
		case VersionActive:
			active++
			accepted := func(who ID) bool {
				return slices.ContainsFunc(s.Acceptances, func(x Acceptance) bool {
					return x.VersionID == v.ID && x.ParticipantID == who
				})
			}
			if !accepted(p[0].ID) || !accepted(p[1].ID) {
				return nil, ErrCorrupt
			}
		}
		if (v.Number == 0) != (v.State == VersionDraft || v.State == VersionDiscarded) {
			return nil, ErrCorrupt
		}
	}
	if open > 1 || active > 1 {
		return nil, ErrCorrupt
	}
	for i, e := range s.Events {
		if e.Seq != i+1 {
			return nil, ErrCorrupt
		}
	}
	return &Agreement{s.clone()}, nil
}

func (s Snapshot) clone() Snapshot {
	s.Versions = slices.Clone(s.Versions)
	s.Acceptances = slices.Clone(s.Acceptances)
	s.Events = slices.Clone(s.Events)
	return s
}

// Snapshot returns a copy; changing it cannot change the agreement.
func (a *Agreement) Snapshot() Snapshot { return a.s.clone() }

func (a *Agreement) State() State {
	if a.withState(VersionActive) != nil {
		return StateActive
	}
	if a.withState(VersionSent) != nil {
		return StateAwaiting
	}
	var last *Version
	for i := range a.s.Versions {
		if v := &a.s.Versions[i]; v.Number > 0 && (last == nil || v.Number > last.Number) {
			last = v
		}
	}
	if last == nil {
		return StateDraft
	}
	switch last.State {
	case VersionDeclined:
		return StateDeclined
	case VersionWithdrawn:
		return StateWithdrawn
	default:
		return StateExpired
	}
}

func (a *Agreement) closed() bool {
	switch a.State() {
	case StateDeclined, StateWithdrawn, StateExpired:
		return true
	}
	return false
}

func (a *Agreement) everSent() bool {
	return slices.ContainsFunc(a.s.Versions, func(v Version) bool { return v.Number > 0 })
}

func (a *Agreement) withState(state VersionState) *Version {
	for i := range a.s.Versions {
		if a.s.Versions[i].State == state {
			return &a.s.Versions[i]
		}
	}
	return nil
}

// tip is the version a change must be based on: the open offer, else the active version.
func (a *Agreement) tip() *Version {
	if v := a.withState(VersionSent); v != nil {
		return v
	}
	return a.withState(VersionActive)
}

// participant admits the invitee only once something has been sent to them.
func (a *Agreement) participant(actor ID) (Participant, error) {
	for _, p := range a.s.Participants {
		if actor != "" && p.ID == actor && (p.Role == RoleCreator || a.everSent()) {
			return p, nil
		}
	}
	return Participant{}, ErrNotFound
}

// visible finds a version the actor may know about.
func (a *Agreement) visible(actor, version ID) (*Version, error) {
	if _, err := a.participant(actor); err != nil {
		return nil, err
	}
	for i := range a.s.Versions {
		if v := &a.s.Versions[i]; v.ID == version && (v.Number > 0 || v.AuthorID == actor) {
			return v, nil
		}
	}
	return nil, ErrNotFound
}

func (a *Agreement) hasAccepted(version, participant ID) bool {
	return slices.ContainsFunc(a.s.Acceptances, func(x Acceptance) bool {
		return x.VersionID == version && x.ParticipantID == participant
	})
}

func (a *Agreement) record(t EventType, actor, version ID, at time.Time) {
	a.s.Events = append(a.s.Events, Event{len(a.s.Events) + 1, t, actor, version, at})
}

// serverTime matches PostgreSQL's precision, so a stored time reads back equal.
func serverTime(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }
