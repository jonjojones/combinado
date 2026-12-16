package agreement

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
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
