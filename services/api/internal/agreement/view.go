package agreement

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// View is everything one participant may see, and nothing more.
type View struct {
	ID         ID
	TemplateID string
	Role       Role
	State      State
	Versions   []VersionView
	Events     []EventView
}

// EventView names a role instead of an internal participant ID.
type EventView struct {
	Seq       int
	Type      EventType
	Actor     Role // empty for the system
	VersionID ID
	At        time.Time
}

type VersionView struct {
	ID               ID
	Number           int
	BaseID           ID
	Author           Role
	State            VersionState
	ContentAvailable bool
	Terms            Terms     // zero when the content is unavailable
	CreatedAt        time.Time // zero for the other person's version: drafting is private
	SentAt           time.Time
	ExpiresAt        time.Time
	AcceptedBy       []Role
}

// ViewFor changes nothing: looking is never recorded and is never acceptance.
// An offer whose time is up reads as expired even before that is stored.
func (a *Agreement) ViewFor(actor ID, now time.Time) (View, error) {
	me, err := a.participant(actor)
	if err != nil {
		return View{}, err
	}
	current := &Agreement{a.s.clone()}
	current.Settle(now)

	out := View{ID: a.s.ID, TemplateID: a.s.TemplateID, Role: me.Role, State: current.State()}
	shown := map[ID]bool{}
	for _, v := range current.s.Versions {
		if v.Number == 0 && v.AuthorID != actor {
			continue
		}
		shown[v.ID] = true
		item := VersionView{
			ID:               v.ID,
			Number:           v.Number,
			BaseID:           v.BaseID,
			State:            v.State,
			ContentAvailable: v.contentAvailable(),
			SentAt:           v.SentAt,
			ExpiresAt:        v.ExpiresAt,
		}
		if v.AuthorID == actor {
			item.CreatedAt = v.CreatedAt
		}
		if item.ContentAvailable {
			item.Terms = v.Terms
		}
		for _, p := range current.s.Participants {
			if p.ID == v.AuthorID {
				item.Author = p.Role
			}
			if current.hasAccepted(v.ID, p.ID) {
				item.AcceptedBy = append(item.AcceptedBy, p.Role)
			}
		}
		out.Versions = append(out.Versions, item)
	}
	for _, e := range current.s.Events {
		// Drafting is private, even after the draft is sent.
		private := e.Type == EventCreated || e.Type == EventDraftStarted || e.Type == EventDraftDiscarded
		if !shown[e.VersionID] || private && e.ActorID != actor {
			continue
		}
		// Renumbered, because a gap would reveal the other person's drafting.
		item := EventView{Seq: len(out.Events) + 1, Type: e.Type, VersionID: e.VersionID, At: e.At}
		for _, p := range current.s.Participants {
			if p.ID == e.ActorID {
				item.Actor = p.Role
			}
		}
		out.Events = append(out.Events, item)
	}
	return out, nil
}

// Summary is one line of a person's list. It is derived from their View, so it shows nothing more.
type Summary struct {
	ID            ID
	Role          Role
	State         State
	ChangePending bool
	NeedsResponse bool
	Title         string
	OtherName     string
	UpdatedAt     time.Time
}

const titleLength = 80

// ChangePending says an active agreement has a proposed change waiting for a response.
func (v View) ChangePending() bool {
	return v.State == StateActive && slices.ContainsFunc(v.Versions, func(x VersionView) bool {
		return x.State == VersionSent
	})
}

// NeedsResponse says an offer is open and this person has not accepted it.
func (v View) NeedsResponse() bool {
	return slices.ContainsFunc(v.Versions, func(x VersionView) bool {
		return x.State == VersionSent && !slices.Contains(x.AcceptedBy, v.Role)
	})
}

// Summarize describes the agreement by the terms this person is most likely thinking of:
// their own draft, else the open offer, else the active version, else the latest one.
func (v View) Summarize() Summary {
	out := Summary{
		ID: v.ID, Role: v.Role, State: v.State,
		ChangePending: v.ChangePending(), NeedsResponse: v.NeedsResponse(),
	}
	var pick *VersionView
	rank := func(x VersionView) int {
		switch x.State {
		case VersionDraft:
			return 4
		case VersionSent:
			return 3
		case VersionActive:
			return 2
		case VersionDiscarded:
			return 0
		}
		return 1
	}
	for i := range v.Versions {
		x := &v.Versions[i]
		if pick == nil || rank(*x) > rank(*pick) || rank(*x) == rank(*pick) && x.Number > pick.Number {
			pick = x
		}
	}
	if pick != nil && pick.ContentAvailable {
		out.Title = firstLine(pick.Terms.What, titleLength)
		out.OtherName = pick.Terms.InviteeName
		if v.Role == RoleInvitee {
			out.OtherName = pick.Terms.CreatorName
		}
	}
	for _, e := range v.Events {
		if e.At.After(out.UpdatedAt) {
			out.UpdatedAt = e.At
		}
	}
	return out
}

func firstLine(s string, limit int) string {
	line, _, _ := strings.Cut(s, "\n")
	line = strings.TrimSpace(line)
	if utf8.RuneCountInString(line) <= limit {
		return line
	}
	r := []rune(line)
	return strings.TrimSpace(string(r[:limit-1])) + "…"
}
