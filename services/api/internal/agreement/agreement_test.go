package agreement

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

var testKey = mustKey("test", strings.Repeat("k", 32))

func mustKey(id, secret string) Key {
	k, err := NewKey(id, []byte(secret))
	if err != nil {
		panic(err)
	}
	return k
}

func goodTerms() Terms {
	return Terms{
		CreatorName: "Carlos Exemplo",
		InviteeName: "Marina Exemplo",
		What:        "Pintar a sala e o corredor. A tinta é por conta da Marina.",
		DoneWhen:    "Paredes pintadas e chão limpo.",
		Due:         DueOnDate,
		DueDate:     "2026-12-18",
		AmountCents: 180_000,
		Currency:    CurrencyBRL,
	}
}

func assent() Assent {
	return Assent{true, "method-1", true, "adult-1", ChannelEmail, start.Add(-time.Minute)}
}

type world struct {
	t                *testing.T
	a                *Agreement
	creator, invitee ID
	stranger         ID
	first            ID
}

func newDraft(t *testing.T) world {
	t.Helper()
	a, err := New("", goodTerms(), start)
	must(t, err)
	s := a.Snapshot()
	return world{t, a, s.Participants[0].ID, s.Participants[1].ID, NewID(), s.Versions[0].ID}
}

func newSent(t *testing.T) world {
	t.Helper()
	w := newDraft(t)
	must(t, w.a.Send(w.creator, w.first, testKey, start))
	return w
}

func newActive(t *testing.T) world {
	t.Helper()
	w := newSent(t)
	w.bothAccept(w.first, start)
	return w
}

func (w world) bothAccept(v ID, now time.Time) {
	w.t.Helper()
	must(w.t, w.a.Accept(w.creator, v, assent(), now))
	must(w.t, w.a.Accept(w.invitee, v, assent(), now))
}

func (w world) change(by ID, what string, now time.Time) ID {
	w.t.Helper()
	id, err := w.a.StartChange(by, now)
	must(w.t, err)
	terms := w.version(id).Terms
	terms.What = what
	must(w.t, w.a.EditDraft(by, id, terms, now))
	return id
}

func (w world) propose(by ID, what string, now time.Time) ID {
	w.t.Helper()
	id := w.change(by, what, now)
	must(w.t, w.a.Send(by, id, testKey, now))
	return id
}

func (w world) version(id ID) Version {
	w.t.Helper()
	for _, v := range w.a.Snapshot().Versions {
		if v.ID == id {
			return v
		}
	}
	w.t.Fatal("no such version")
	return Version{}
}

func (w world) expect(id ID, vs VersionState, s State) {
	w.t.Helper()
	if got := w.version(id).State; got != vs {
		w.t.Fatalf("version is %s, want %s", got, vs)
	}
	if got := w.a.State(); got != s {
		w.t.Fatalf("agreement is %s, want %s", got, s)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// 1.1
func TestDraftMayBeIncompleteButSendingNeedsAnExplicitDateChoice(t *testing.T) {
	a, err := New("", Terms{What: "Cuidar do cachorro"}, start)
	must(t, err)
	s := a.Snapshot()

	var invalid *InvalidTermsError
	if err := a.Send(s.Participants[0].ID, s.Versions[0].ID, testKey, start); !errors.As(err, &invalid) {
		t.Fatalf("got %v", err)
	}
	for _, f := range []string{"creator_name", "invitee_name", "done_when", "due"} {
		if !slices.Contains(invalid.Problems, FieldProblem{f, ProblemRequired}) {
			t.Errorf("%s was not required", f)
		}
	}

	w := newDraft(t)
	terms := goodTerms()
	terms.Due, terms.DueDate, terms.AmountCents, terms.Currency = DueNoDate, "", 0, ""
	must(t, w.a.EditDraft(w.creator, w.first, terms, start))
	must(t, w.a.Send(w.creator, w.first, testKey, start))
}

func TestTermsValidation(t *testing.T) {
	for name, change := range map[string]func(*Terms){
		"creator_name:too_long":           func(x *Terms) { x.CreatorName = strings.Repeat("é", MaxNameLength+1) },
		"invitee_name:invalid_characters": func(x *Terms) { x.InviteeName = "Ana\nBanco" },
		"what:too_long":                   func(x *Terms) { x.What = strings.Repeat("a", MaxWhatLength+1) },
		"what:invalid_characters":         func(x *Terms) { x.What = "pagar \u202e0081" },
		"done_when:invalid_characters":    func(x *Terms) { x.DoneWhen = "ok\x00" },
		"what:required":                   func(x *Terms) { x.What = "\u200b\u200b" },
		"due:invalid":                     func(x *Terms) { x.Due = "someday" },
		"due_date:invalid":                func(x *Terms) { x.DueDate = "2026-02-30" },
		"due_date:required":               func(x *Terms) { x.DueDate = "" },
		"amount_cents:invalid":            func(x *Terms) { x.AmountCents = -1 },
		"currency:invalid":                func(x *Terms) { x.Currency = "USD" },
	} {
		terms := goodTerms()
		change(&terms)
		if err := terms.check(true); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}

	ok := goodTerms()
	ok.CreatorName = strings.Repeat("é", MaxNameLength)
	ok.What = "Linha 1\nLinha 2 👨‍👩‍👧"
	ok.AmountCents = MaxAmountCents
	must(t, ok.check(true))

	bad := goodTerms()
	bad.What = "PRIVATE-TEXT\x00"
	if err := bad.check(false); err == nil || strings.Contains(err.Error(), "PRIVATE-TEXT") {
		t.Fatalf("the error must not echo what was typed: %v", err)
	}
}

func TestTemplateIsOptionalAndNotFreeText(t *testing.T) {
	_, err := New("dog_sitting", Terms{}, start)
	must(t, err)
	_, err = New("Ana deve R$ 50", Terms{}, start)
	wantErr(t, err, ErrInvalidTemplate)
}

// 1.2
func TestNoDebtCalculationOrUserTypeFields(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeFor[Terms](), reflect.TypeFor[Snapshot](), reflect.TypeFor[Version]()} {
		for i := range typ.NumField() {
			name := strings.ToLower(typ.Field(i).Name)
			for _, banned := range []string{"rate", "interest", "penalty", "accru", "index", "category", "loan", "usertype"} {
				if strings.Contains(name, banned) {
					t.Errorf("%s.%s is not allowed", typ.Name(), typ.Field(i).Name)
				}
			}
		}
	}
	if f, _ := reflect.TypeFor[Terms]().FieldByName("AmountCents"); f.Type.Kind() != reflect.Int64 {
		t.Fatal("money must be integer centavos")
	}
}

// 1.3
func TestSentVersionCannotChange(t *testing.T) {
	w := newSent(t)
	before := w.version(w.first)
	changed := goodTerms()
	changed.AmountCents = 999_900

	for _, who := range []ID{w.creator, w.invitee} {
		wantErr(t, w.a.EditDraft(who, w.first, changed, start), ErrNotDraft)
		wantErr(t, w.a.Send(who, w.first, testKey, start), ErrNotDraft)
	}
	s := w.a.Snapshot()
	s.Versions[0].Terms.What = "changed through a copy"
	view, err := w.a.ViewFor(w.creator, start)
	must(t, err)
	view.Versions[0].Terms.What = "changed through a view"

	if w.version(w.first) != before {
		t.Fatal("a sent version changed")
	}
}

func TestSuccessorInheritsNoAcceptance(t *testing.T) {
	w := newSent(t)
	must(t, w.a.Accept(w.creator, w.first, assent(), start))
	second := w.propose(w.invitee, "Pintar até sábado.", start)
	w.expect(w.first, VersionSuperseded, StateAwaiting)

	for _, x := range w.a.Snapshot().Acceptances {
		if x.VersionID == second {
			t.Fatal("successor inherited an acceptance")
		}
	}
	must(t, w.a.Accept(w.invitee, second, assent(), start))
	w.expect(second, VersionSent, StateAwaiting)
	wantErr(t, w.a.Accept(w.invitee, w.first, assent(), start), ErrNotOpen)
	wantErr(t, w.a.Accept(w.creator, w.first, assent(), start), ErrNotOpen)
}

// 1.4
func TestOnlyBothExplicitAcceptancesActivate(t *testing.T) {
	for _, order := range []string{"creator first", "invitee first"} {
		w := newDraft(t)
		w.expect(w.first, VersionDraft, StateDraft)
		must(t, w.a.Send(w.creator, w.first, testKey, start))
		w.expect(w.first, VersionSent, StateAwaiting)

		for range 3 {
			_, err := w.a.ViewFor(w.invitee, start)
			must(t, err)
		}
		w.expect(w.first, VersionSent, StateAwaiting)

		one, two := w.creator, w.invitee
		if order == "invitee first" {
			one, two = two, one
		}
		must(t, w.a.Accept(one, w.first, assent(), start))
		w.expect(w.first, VersionSent, StateAwaiting)
		must(t, w.a.Accept(two, w.first, assent(), start))
		w.expect(w.first, VersionActive, StateActive)
	}
}

func TestDeclineAndWithdraw(t *testing.T) {
	w := newSent(t)
	wantErr(t, w.a.Decline(w.creator, w.first, start), ErrNotAllowed)
	wantErr(t, w.a.Withdraw(w.invitee, w.first, start), ErrNotAllowed)
	must(t, w.a.Decline(w.invitee, w.first, start))
	w.expect(w.first, VersionDeclined, StateDeclined)
	wantErr(t, w.a.Accept(w.creator, w.first, assent(), start), ErrNotOpen)
	_, err := w.a.StartChange(w.creator, start)
	wantErr(t, err, ErrClosed)

	w = newSent(t)
	must(t, w.a.Accept(w.creator, w.first, assent(), start))
	must(t, w.a.Withdraw(w.creator, w.first, start))
	w.expect(w.first, VersionWithdrawn, StateWithdrawn)
	wantErr(t, w.a.Accept(w.invitee, w.first, assent(), start), ErrNotOpen)
}

func TestExpiryBoundaryAndSilence(t *testing.T) {
	w := newSent(t)
	must(t, w.a.Accept(w.creator, w.first, assent(), start))
	w.a.Settle(start.Add(OfferTTL - time.Microsecond))
	w.expect(w.first, VersionSent, StateAwaiting)

	view, err := w.a.ViewFor(w.invitee, start.Add(OfferTTL))
	must(t, err)
	if view.State != StateExpired {
		t.Fatalf("view is %s", view.State)
	}
	w.expect(w.first, VersionSent, StateAwaiting) // looking stored nothing

	wantErr(t, w.a.Accept(w.invitee, w.first, assent(), start.Add(OfferTTL)), ErrNotOpen)
	w.expect(w.first, VersionExpired, StateExpired)
}

func TestClosedAgreementKeepsDraftsUnsendable(t *testing.T) {
	w := newSent(t)
	draft := w.change(w.invitee, "Outra proposta.", start)
	must(t, w.a.Withdraw(w.creator, w.first, start))
	wantErr(t, w.a.Send(w.invitee, draft, testKey, start), ErrClosed)
	wantErr(t, w.a.EditDraft(w.invitee, draft, goodTerms(), start), ErrClosed)
}

func TestActiveGovernsUntilBothAcceptTheAmendment(t *testing.T) {
	w := newActive(t)
	second := w.propose(w.invitee, "Pintar até sábado.", start)
	w.expect(w.first, VersionActive, StateActive)
	must(t, w.a.Accept(w.invitee, second, assent(), start))
	w.expect(w.first, VersionActive, StateActive)
	must(t, w.a.Accept(w.creator, second, assent(), start))
	w.expect(w.first, VersionReplaced, StateActive)
	w.expect(second, VersionActive, StateActive)
}

func TestFailedAmendmentLeavesTheActiveVersion(t *testing.T) {
	for state, end := range map[VersionState]func(world, ID) error{
		VersionDeclined:  func(w world, v ID) error { return w.a.Decline(w.creator, v, start) },
		VersionWithdrawn: func(w world, v ID) error { return w.a.Withdraw(w.invitee, v, start) },
		VersionExpired:   func(w world, v ID) error { w.a.Settle(start.Add(OfferTTL)); return nil },
	} {
		w := newActive(t)
		second := w.propose(w.invitee, "Mudança.", start)
		must(t, end(w, second))
		w.expect(second, state, StateActive)
		w.expect(w.first, VersionActive, StateActive)
	}
}

func TestOneOpenProposalAndNoBlindOverwrite(t *testing.T) {
	w := newActive(t)
	mine := w.change(w.creator, "Proposta A.", start)
	theirs := w.change(w.invitee, "Proposta B.", start)
	must(t, w.a.Send(w.invitee, theirs, testKey, start))
	wantErr(t, w.a.Send(w.creator, mine, testKey, start), ErrStaleDraft)

	fresh := w.propose(w.creator, "Proposta C.", start)
	w.expect(mine, VersionDiscarded, StateActive)
	w.expect(theirs, VersionSuperseded, StateActive)
	w.expect(fresh, VersionSent, StateActive)
	if w.version(fresh).Number != 3 {
		t.Fatal("numbers must follow sending, not drafting")
	}
}

func TestProposalMustChangeSomething(t *testing.T) {
	w := newActive(t)
	id, err := w.a.StartChange(w.invitee, start)
	must(t, err)
	again, err := w.a.StartChange(w.invitee, start)
	must(t, err)
	if id != again {
		t.Fatal("a current draft must be reused")
	}
	wantErr(t, w.a.Send(w.invitee, id, testKey, start), ErrNoChange)
}

// 1.5
func TestAcceptanceEvidence(t *testing.T) {
	w := newSent(t)
	w.bothAccept(w.first, start.Add(time.Hour))
	got, v := w.a.Snapshot().Acceptances, w.version(w.first)
	for i, who := range []ID{w.creator, w.invitee} {
		want := Acceptance{
			w.first, who, start.Add(time.Hour), "method-1", true, "adult-1",
			ChannelEmail, start.Add(-time.Minute), RoleCreator, v.Digest,
		}
		if got[i] != want {
			t.Errorf("got %+v, want %+v", got[i], want)
		}
	}
}

func TestAcceptanceIsIdempotent(t *testing.T) {
	w := newActive(t)
	before := w.a.Snapshot()
	must(t, w.a.Accept(w.invitee, w.first, assent(), start.Add(time.Hour)))
	if !reflect.DeepEqual(before, w.a.Snapshot()) {
		t.Fatal("a retry was recorded twice")
	}
}

// 1.5 and 1.6
func TestAcceptanceNeedsEveryAffirmationFromBothPeople(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Assent)
		want   error
	}{
		{"not adult", func(x *Assent) { x.AdultAffirmed = false }, ErrAdultRequired},
		{"no adult text", func(x *Assent) { x.AdultTextVersion = "" }, ErrAdultRequired},
		{"no method", func(x *Assent) { x.MethodAffirmed = false }, ErrMethodRequired},
		{"no method text", func(x *Assent) { x.MethodClauseVersion = "" }, ErrMethodRequired},
		{"no channel", func(x *Assent) { x.Channel = "" }, ErrChannelControlMissing},
		{"unverified", func(x *Assent) { x.ChannelVerifiedAt = time.Time{} }, ErrChannelControlMissing},
		{"verified later", func(x *Assent) { x.ChannelVerifiedAt = start.Add(time.Second) }, ErrChannelControlMissing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newSent(t)
			before := w.a.Snapshot()
			x := assent()
			tc.change(&x)
			for _, who := range []ID{w.creator, w.invitee} {
				wantErr(t, w.a.Accept(who, w.first, x, start), tc.want)
			}
			if !reflect.DeepEqual(before, w.a.Snapshot()) {
				t.Fatal("a failed acceptance changed something")
			}
		})
	}
}

// 1.7
func TestEventsHaveNoRoomForPersonalData(t *testing.T) {
	var fields []string
	typ := reflect.TypeFor[Event]()
	for i := range typ.NumField() {
		fields = append(fields, typ.Field(i).Name)
	}
	if !slices.Equal(fields, []string{"Seq", "Type", "ActorID", "VersionID", "At"}) {
		t.Fatalf("review any new event field for personal data: %v", fields)
	}

	w := newActive(t)
	b, err := json.Marshal(w.a.Snapshot().Events)
	must(t, err)
	for _, private := range []string{"Carlos", "Marina", "Pintar", "180000"} {
		if bytes.Contains(b, []byte(private)) {
			t.Fatalf("events contain %q", private)
		}
	}
}

func TestEraseAndRestrictKeepHistory(t *testing.T) {
	for name, do := range map[string]func(*Agreement, ID, time.Time) error{
		"erase":    (*Agreement).Erase,
		"restrict": (*Agreement).Restrict,
	} {
		t.Run(name, func(t *testing.T) {
			w := newActive(t)
			before := w.a.Snapshot()
			must(t, do(w.a, w.first, start))
			must(t, do(w.a, w.first, start))
			after := w.a.Snapshot()

			if len(after.Events) != len(before.Events)+1 || !slices.Equal(after.Events[:len(before.Events)], before.Events) {
				t.Fatal("history was rewritten")
			}
			if !slices.Equal(after.Acceptances, before.Acceptances) || after.Versions[0].Digest != before.Versions[0].Digest {
				t.Fatal("evidence changed")
			}
			view, err := w.a.ViewFor(w.invitee, start)
			must(t, err)
			if v := view.Versions[0]; v.ContentAvailable || v.Terms != (Terms{}) || v.State != VersionActive {
				t.Fatalf("content shown or state changed: %+v", v)
			}
			if name == "erase" && after.Versions[0].Terms != (Terms{}) {
				t.Fatal("content was kept")
			}

			open := newSent(t)
			must(t, do(open.a, open.first, start))
			wantErr(t, open.a.Accept(open.invitee, open.first, assent(), start), ErrContentUnavailable)
			_, err = open.a.StartChange(open.invitee, start)
			wantErr(t, err, ErrContentUnavailable)
		})
	}
}

// 1.8
func TestEveryCommandRefusesWithoutRevealing(t *testing.T) {
	commands := map[string]func(*Agreement, ID, ID) error{
		"view": func(a *Agreement, who, _ ID) error { _, err := a.ViewFor(who, start); return err },
		"edit": func(a *Agreement, who, v ID) error { return a.EditDraft(who, v, goodTerms(), start) },
		"change": func(a *Agreement, who, _ ID) error {
			_, err := a.StartChange(who, start)
			return err
		},
		"send":     func(a *Agreement, who, v ID) error { return a.Send(who, v, testKey, start) },
		"accept":   func(a *Agreement, who, v ID) error { return a.Accept(who, v, assent(), start) },
		"decline":  func(a *Agreement, who, v ID) error { return a.Decline(who, v, start) },
		"withdraw": func(a *Agreement, who, v ID) error { return a.Withdraw(who, v, start) },
	}
	for name, run := range commands {
		for stage, build := range map[string]func(*testing.T) world{"draft": newDraft, "sent": newSent, "active": newActive} {
			w := build(t)
			outsiders := []ID{w.stranger, ""}
			if stage == "draft" {
				outsiders = append(outsiders, w.invitee) // named, but nothing was sent to them
			}
			before := w.a.Snapshot()
			for _, who := range outsiders {
				if err := run(w.a, who, w.first); err != ErrNotFound {
					t.Errorf("%s on %s: got %v", name, stage, err)
				}
			}
			if !reflect.DeepEqual(before, w.a.Snapshot()) {
				t.Errorf("%s on %s changed something", name, stage)
			}
		}
	}
}

func TestOtherPersonsDraftIsInvisible(t *testing.T) {
	w := newActive(t)
	draft := w.change(w.invitee, "SEGREDO", start)

	missing := w.a.EditDraft(w.creator, NewID(), goodTerms(), start)
	if got := w.a.EditDraft(w.creator, draft, goodTerms(), start); got != missing {
		t.Fatalf("a hidden draft differs from a missing one: %v", got)
	}
	view, err := w.a.ViewFor(w.creator, start)
	must(t, err)
	if len(view.Versions) != 1 {
		t.Fatal("draft is visible")
	}
	for i, e := range view.Events {
		if e.VersionID == draft || e.Seq != i+1 {
			t.Fatal("drafting is visible through events")
		}
	}

	must(t, w.a.Send(w.invitee, draft, testKey, start))
	view, err = w.a.ViewFor(w.creator, start)
	must(t, err)
	for _, e := range view.Events {
		if e.Type == EventDraftStarted {
			t.Fatal("drafting time became visible after sending")
		}
	}
}

func TestDigest(t *testing.T) {
	w := newSent(t)
	id, v := w.a.Snapshot().ID, w.version(w.first)
	if !VerifyDigest(id, v, testKey) {
		t.Fatal("digest does not verify")
	}
	altered := v
	altered.Terms.AmountCents++
	if VerifyDigest(id, altered, testKey) || VerifyDigest(NewID(), v, testKey) ||
		VerifyDigest(id, v, mustKey("test", strings.Repeat("x", 32))) {
		t.Fatal("digest verified the wrong thing")
	}

	_, err := NewKey("short", []byte("short"))
	wantErr(t, err, ErrInvalidKey)
	d := newDraft(t)
	before := d.a.Snapshot()
	wantErr(t, d.a.Send(d.creator, d.first, Key{}, start), ErrInvalidKey)
	if !reflect.DeepEqual(before, d.a.Snapshot()) {
		t.Fatal("a failed send changed the draft")
	}
}

func TestKeyCannotBePrinted(t *testing.T) {
	var log bytes.Buffer
	slog.New(slog.NewJSONHandler(&log, nil)).Info("x", "key", testKey)
	b, err := json.Marshal(testKey)
	must(t, err)
	all := log.String() + string(b) + fmt.Sprintf("%v %+v %#v %s", testKey, testKey, testKey, testKey)
	if strings.Contains(all, "kkkk") || strings.Contains(all, "107 107") {
		t.Fatal("secret was printed")
	}
}

func TestRestoreRefusesBrokenHistory(t *testing.T) {
	good := newActive(t).a.Snapshot()
	restored, err := Restore(good)
	must(t, err)
	if !reflect.DeepEqual(good, restored.Snapshot()) {
		t.Fatal("round trip changed the agreement")
	}
	for name, corrupt := range map[string]func(*Snapshot){
		"active without both": func(s *Snapshot) { s.Acceptances = s.Acceptances[:1] },
		"event removed":       func(s *Snapshot) { s.Events = slices.Delete(s.Events, 1, 2) },
		"sent without number": func(s *Snapshot) { s.Versions[0].Number = 0 },
		"two active":          func(s *Snapshot) { s.Versions = append(s.Versions, s.Versions[0]) },
	} {
		s := good.clone()
		corrupt(&s)
		if _, err := Restore(s); !errors.Is(err, ErrCorrupt) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

// Random command sequences, checked after every step against the non-negotiable rules.
func TestInvariantsUnderRandomSequences(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	reached := map[VersionState]int{}
	for run := range 10_000 {
		w := newDraft(t)
		now := start
		for step := range 40 {
			who := []ID{w.creator, w.invitee, w.stranger}[min(rng.IntN(7)/3, 2)]
			before := w.a.Snapshot()
			v := before.Versions[rng.IntN(len(before.Versions))].ID
			if rng.IntN(3) > 0 {
				v = before.Versions[len(before.Versions)-1].ID
			}

			var err error
			switch op := rng.IntN(100); {
			case op < 14:
				terms := goodTerms()
				terms.AmountCents = rng.Int64N(1000) + 1
				err = w.a.EditDraft(who, v, terms, now)
			case op < 28:
				_, err = w.a.StartChange(who, now)
			case op < 46:
				err = w.a.Send(who, v, testKey, now)
			case op < 86:
				err = w.a.Accept(who, v, assent(), now)
			case op < 89:
				err = w.a.Decline(who, v, now)
			case op < 92:
				err = w.a.Withdraw(who, v, now)
			case op < 94:
				err = w.a.Erase(v, now)
			case op < 97:
				now = now.Add(OfferTTL / 3)
			default:
				w.a.Settle(now)
			}

			after := w.a.Snapshot()
			if problem := brokenRule(before, after, w.stranger, err); problem != "" {
				t.Fatalf("run %d step %d: %s", run, step, problem)
			}
			for _, x := range after.Versions {
				reached[x.State]++
			}
		}
	}
	for _, s := range []VersionState{
		VersionDraft, VersionDiscarded, VersionSent, VersionActive, VersionDeclined,
		VersionWithdrawn, VersionExpired, VersionSuperseded, VersionReplaced,
	} {
		if reached[s] == 0 {
			t.Errorf("the random test never reached %s", s)
		}
	}
}

var allowedTransitions = map[VersionState][]VersionState{
	VersionDraft:  {VersionSent, VersionDiscarded},
	VersionSent:   {VersionActive, VersionDeclined, VersionWithdrawn, VersionExpired, VersionSuperseded},
	VersionActive: {VersionReplaced},
}

func brokenRule(before, after Snapshot, stranger ID, err error) string {
	if len(after.Versions) < len(before.Versions) {
		return "a version disappeared"
	}
	if len(after.Events) < len(before.Events) || !slices.Equal(after.Events[:len(before.Events)], before.Events) {
		return "events were rewritten"
	}
	if len(after.Acceptances) < len(before.Acceptances) || !slices.Equal(after.Acceptances[:len(before.Acceptances)], before.Acceptances) {
		return "acceptances were rewritten"
	}
	for i, old := range before.Versions {
		now := after.Versions[i]
		if old.ID != now.ID {
			return "versions were reordered"
		}
		if old.State != now.State && !slices.Contains(allowedTransitions[old.State], now.State) {
			return fmt.Sprintf("%s became %s", old.State, now.State)
		}
		if old.Number > 0 {
			erased := !now.Erased.IsZero() && now.Terms == (Terms{})
			if old.Number != now.Number || old.Digest != now.Digest || old.Terms != now.Terms && !erased {
				return "a sent version changed"
			}
		}
		if err != nil && old != now && now.State != VersionExpired {
			return "a failed command changed a version"
		}
	}
	for _, e := range after.Events[len(before.Events):] {
		if e.ActorID == stranger {
			return "a stranger acted"
		}
		if err != nil && e.Type != EventExpired {
			return "a failed command recorded an event"
		}
	}
	if _, e := Restore(after); e != nil {
		return "stored form is inconsistent"
	}
	for _, v := range after.Versions {
		var count int
		for _, x := range after.Acceptances {
			if x.VersionID == v.ID {
				count++
				if x.Digest != v.Digest {
					return "acceptance refers to other content"
				}
			}
		}
		if count > 2 || (v.Number == 0 && count != 0) {
			return "impossible acceptance"
		}
		if (v.State == VersionActive || v.State == VersionReplaced) != (count == 2) {
			return "active without both, or both without active"
		}
	}
	return ""
}
