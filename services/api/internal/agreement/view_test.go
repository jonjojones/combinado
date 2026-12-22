package agreement

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestDraftingTimesArePrivate(t *testing.T) {
	a, err := New("", goodTerms(), start.Add(-72*time.Hour))
	must(t, err)
	s := a.Snapshot()
	must(t, a.Send(s.Participants[0].ID, s.Versions[0].ID, testKey, start))

	view, err := a.ViewFor(s.Participants[1].ID, start)
	must(t, err)
	b, err := json.Marshal(view)
	must(t, err)
	if strings.Contains(string(b), "2026-12-13") {
		t.Fatal("the invitee can see when drafting started")
	}
	if strings.Contains(string(b), string(s.Participants[0].ID)) || strings.Contains(string(b), string(s.Participants[1].ID)) {
		t.Fatal("a view must name roles, not internal participant IDs")
	}
}

func TestExpiryIsTimedWhenItHappened(t *testing.T) {
	w := newSent(t)
	w.a.Settle(start.Add(OfferTTL + 48*time.Hour))
	events := w.a.Snapshot().Events
	if got := events[len(events)-1]; got.Type != EventExpired || !got.At.Equal(start.Add(OfferTTL)) {
		t.Fatalf("got %+v", got)
	}
}

func TestRestoreRefusesUnknownState(t *testing.T) {
	s := newSent(t).a.Snapshot()
	s.Versions[0].State = "signed"
	_, err := Restore(s)
	wantErr(t, err, ErrCorrupt)
}

func TestSummaryFollowsWhatThePersonIsWorkingOn(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	long := strings.Repeat("palavra ", 20)
	v := View{
		ID: "a", Role: RoleInvitee, State: StateActive,
		Versions: []VersionView{
			{ID: "1", Number: 1, State: VersionActive, ContentAvailable: true, AcceptedBy: []Role{RoleCreator, RoleInvitee},
				Terms: Terms{CreatorName: "Ana", InviteeName: "Bruno", What: "Primeira linha\nsegunda"}},
			{ID: "2", Number: 2, State: VersionSent, ContentAvailable: true, AcceptedBy: []Role{RoleCreator},
				Terms: Terms{CreatorName: "Ana Paula", What: long}},
		},
		Events: []EventView{{Seq: 1, At: now}, {Seq: 2, At: now.Add(time.Hour)}},
	}
	s := v.Summarize()
	if !s.ChangePending || !s.NeedsResponse || s.OtherName != "Ana Paula" || !s.UpdatedAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("got %+v", s)
	}
	if utf8.RuneCountInString(s.Title) != titleLength || !strings.HasSuffix(s.Title, "…") {
		t.Fatalf("title %q", s.Title)
	}
	v.Versions = v.Versions[:1]
	if s = v.Summarize(); s.ChangePending || s.NeedsResponse || s.Title != "Primeira linha" {
		t.Fatalf("got %+v", s)
	}
	v.Versions[0].ContentAvailable, v.Versions[0].Terms = false, Terms{}
	if s = v.Summarize(); s.Title != "" || s.OtherName != "" {
		t.Fatalf("erased content leaked: %+v", s)
	}
}
