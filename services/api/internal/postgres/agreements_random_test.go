package postgres

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"agreements/api/internal/agreement"
)

// Any sequence the domain allows must be storable and read back identical. This catches
// write-order bugs against the indexes and triggers.
func TestRandomSequencesMatchTheDomain(t *testing.T) {
	f := newFixture(t)
	rng := rand.New(rand.NewPCG(3, 4))
	reached := map[agreement.VersionState]bool{}

	for run := range 300 {
		now := start
		f.at(now)
		a, err := agreement.New("", agreement.Terms{
			CreatorName: "Carlos Exemplo", InviteeName: "Marina Exemplo",
			What: "Regar as plantas.", DoneWhen: "Plantas regadas.", Due: agreement.DueNoDate,
		}, now)
		check(t, err)
		s := a.Snapshot()
		f.id = s.ID
		check(t, f.store.Create(f.ctx, a))

		for step := range 25 {
			before := f.snapshot()
			who := before.Participants[rng.IntN(2)].ID
			v := before.Versions[len(before.Versions)-1]
			if rng.IntN(3) == 0 {
				v = before.Versions[rng.IntN(len(before.Versions))]
			}
			system := false
			var change Change
			switch op := rng.IntN(100); {
			case op < 16:
				amount := rng.Int64N(1000) + 1
				change = func(a *agreement.Agreement, now time.Time) error {
					terms := v.Terms
					terms.AmountCents, terms.Currency = amount, agreement.CurrencyBRL
					return a.EditDraft(who, v.ID, terms, now)
				}
			case op < 32:
				change = func(a *agreement.Agreement, now time.Time) error { _, err := a.StartChange(who, now); return err }
			case op < 50:
				change = func(a *agreement.Agreement, now time.Time) error { return a.Send(who, v.ID, f.key, now) }
			case op < 86:
				change = accept(who, v.ID)
			case op < 89:
				change = func(a *agreement.Agreement, now time.Time) error { return a.Decline(who, v.ID, now) }
			case op < 92:
				change = func(a *agreement.Agreement, now time.Time) error { return a.Withdraw(who, v.ID, now) }
			case op < 94:
				system = true
				change = func(a *agreement.Agreement, now time.Time) error { return a.Erase(v.ID, now) }
			case op < 96:
				system = true
				change = func(a *agreement.Agreement, now time.Time) error { return a.Restrict(v.ID, now) }
			default:
				now = now.Add(agreement.OfferTTL / 3)
				f.at(now)
				continue
			}

			var want agreement.Snapshot
			ran := false
			wrapped := func(a *agreement.Agreement, now time.Time) error {
				err := change(a, now)
				want, ran = a.Snapshot(), true
				return err
			}
			if system {
				err = f.store.UpdateAsSystem(f.ctx, f.id, wrapped)
			} else {
				err = f.store.Update(f.ctx, f.id, who, wrapped)
			}
			if err != nil && !isRefusal(err) {
				t.Fatalf("run %d step %d: storage refused what the domain allows: %v", run, step, err)
			}
			if !ran {
				want = before
			}
			if got := f.snapshot(); !reflect.DeepEqual(got, want) {
				t.Fatalf("run %d step %d: stored form differs\n got %+v\nwant %+v", run, step, got, want)
			}
			for _, x := range want.Versions {
				reached[x.State] = true
			}
		}
	}
	if len(reached) != 9 {
		t.Fatalf("reached only %v", reached)
	}
}

func isRefusal(err error) bool {
	var invalid *agreement.InvalidTermsError
	if errors.As(err, &invalid) {
		return true
	}
	for _, e := range []error{
		agreement.ErrNotFound, agreement.ErrNotDraft, agreement.ErrNotOpen, agreement.ErrClosed,
		agreement.ErrStaleDraft, agreement.ErrNoChange, agreement.ErrNotAllowed, agreement.ErrContentUnavailable,
	} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}
