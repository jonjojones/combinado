package agreement

import "time"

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
