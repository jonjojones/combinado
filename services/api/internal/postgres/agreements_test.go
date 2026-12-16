package postgres

import (
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"agreements/api/internal/agreement"
)

// These tests need `make db-test`. They add synthetic rows to a database whose name
// ends in _test and never remove any.

var start = time.Date(2026, 12, 16, 12, 0, 0, 123456000, time.UTC)

type fixture struct {
	t                *testing.T
	ctx              context.Context
	pool             *pgxpool.Pool
	store            *Agreements
	key              agreement.Key
	id, first        agreement.ID
	creator, invitee agreement.ID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; run make db-test")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	if !strings.HasSuffix(cfg.ConnConfig.Database, "_test") {
		t.Fatal("refusing to test against a database whose name does not end in _test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	t.Cleanup(cancel)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	check(t, err)
	t.Cleanup(pool.Close)
	key, err := agreement.NewKey("test", []byte(strings.Repeat("k", 32)))
	check(t, err)

	a, err := agreement.New("painting", agreement.Terms{
		CreatorName: "Carlos Exemplo",
		InviteeName: "Marina Exemplo",
		What:        "Pintar a sala.\nA tinta é por conta da Marina. 🎨",
		DoneWhen:    "Paredes pintadas.",
		Due:         agreement.DueOnDate,
		DueDate:     "2026-12-18",
		AmountCents: 180_000,
		Currency:    agreement.CurrencyBRL,
	}, start)
	check(t, err)
	s := a.Snapshot()
	f := &fixture{
		t: t, ctx: ctx, pool: pool, store: NewAgreements(pool), key: key,
		id: s.ID, first: s.Versions[0].ID, creator: s.Participants[0].ID, invitee: s.Participants[1].ID,
	}
	f.at(start)
	check(t, f.store.Create(ctx, a))
	if got := f.snapshot(); !reflect.DeepEqual(got, s) {
		t.Fatalf("create round trip\n got %+v\nwant %+v", got, s)
	}
	return f
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) at(now time.Time) { f.store.now = func() time.Time { return now } }

func (f *fixture) snapshot() agreement.Snapshot {
	f.t.Helper()
	var s agreement.Snapshot
	check(f.t, pgx.BeginFunc(f.ctx, f.pool, func(tx pgx.Tx) error {
		a, err := load(f.ctx, tx, f.id, false)
		if err == nil {
			s = a.Snapshot()
		}
		return err
	}))
	return s
}

// apply also proves that what was stored reads back exactly as the domain produced it.
func (f *fixture) apply(actor agreement.ID, c Change) {
	f.t.Helper()
	var want agreement.Snapshot
	check(f.t, f.store.Update(f.ctx, f.id, actor, func(a *agreement.Agreement, now time.Time) error {
		err := c(a, now)
		want = a.Snapshot()
		return err
	}))
	if got := f.snapshot(); !reflect.DeepEqual(got, want) {
		f.t.Fatalf("round trip\n got %+v\nwant %+v", got, want)
	}
}

func (f *fixture) send(actor, version agreement.ID) {
	f.t.Helper()
	f.apply(actor, func(a *agreement.Agreement, now time.Time) error { return a.Send(actor, version, f.key, now) })
}

func accept(actor, version agreement.ID) Change {
	return func(a *agreement.Agreement, now time.Time) error {
		return a.Accept(actor, version, agreement.Assent{
			MethodAffirmed: true, MethodClauseVersion: "method-1",
			AdultAffirmed: true, AdultTextVersion: "adult-1",
			Channel: agreement.ChannelEmail, ChannelVerifiedAt: now.Add(-time.Minute),
		}, now)
	}
}

func (f *fixture) activate(version agreement.ID) {
	f.t.Helper()
	f.apply(f.creator, accept(f.creator, version))
	f.apply(f.invitee, accept(f.invitee, version))
}

func (f *fixture) propose(actor agreement.ID, what string) agreement.ID {
	f.t.Helper()
	var id agreement.ID
	f.apply(actor, func(a *agreement.Agreement, now time.Time) (err error) {
		id, err = a.StartChange(actor, now)
		return err
	})
	f.apply(actor, func(a *agreement.Agreement, now time.Time) error {
		for _, v := range a.Snapshot().Versions {
			if v.ID == id {
				v.Terms.What = what
				return a.EditDraft(actor, id, v.Terms, now)
			}
		}
		return agreement.ErrNotFound
	})
	f.send(actor, id)
	return id
}

func (f *fixture) states() map[agreement.ID]agreement.VersionState {
	out := map[agreement.ID]agreement.VersionState{}
	for _, v := range f.snapshot().Versions {
		out[v.ID] = v.State
	}
	return out
}

func TestWholeLifeRoundTrips(t *testing.T) {
	f := newFixture(t)
	f.apply(f.creator, func(a *agreement.Agreement, now time.Time) error {
		terms := a.Snapshot().Versions[0].Terms
		terms.Due, terms.DueDate, terms.AmountCents, terms.Currency = agreement.DueNoDate, "", 0, ""
		return a.EditDraft(f.creator, f.first, terms, now)
	})
	f.send(f.creator, f.first)
	second := f.propose(f.invitee, "Pintar até sábado.")
	f.activate(second)
	third := f.propose(f.creator, "Pintar até domingo.")
	f.activate(third)
	fourth := f.propose(f.invitee, "Pintar até segunda.")
	f.apply(f.creator, func(a *agreement.Agreement, now time.Time) error { return a.Decline(f.creator, fourth, now) })

	want := map[agreement.ID]agreement.VersionState{
		f.first: agreement.VersionSuperseded,
		second:  agreement.VersionReplaced,
		third:   agreement.VersionActive,
		fourth:  agreement.VersionDeclined,
	}
	if got := f.states(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDiscardedAndWithdrawnRoundTrip(t *testing.T) {
	f := newFixture(t)
	f.send(f.creator, f.first)
	start := func(a *agreement.Agreement, now time.Time) error { _, err := a.StartChange(f.invitee, now); return err }
	f.apply(f.invitee, start)
	open := f.propose(f.creator, "Outra versão.")
	f.apply(f.invitee, start) // sets the outdated draft aside
	f.apply(f.creator, func(a *agreement.Agreement, now time.Time) error { return a.Withdraw(f.creator, open, now) })
	if states := f.states(); states[open] != agreement.VersionWithdrawn || len(states) != 4 {
		t.Fatalf("got %v", states)
	}
}

func TestReadsAndWritesNeedMembership(t *testing.T) {
	f := newFixture(t)
	probe := func(id, actor agreement.ID) {
		t.Helper()
		ran := false
		err := f.store.Update(f.ctx, id, actor, func(*agreement.Agreement, time.Time) error { ran = true; return nil })
		if err != agreement.ErrNotFound || ran {
			t.Errorf("update: got %v, ran=%v", err, ran)
		}
		if _, err := f.store.View(f.ctx, id, actor); err != agreement.ErrNotFound {
			t.Errorf("view: got %v", err)
		}
	}
	before := f.snapshot()
	probe(f.id, agreement.NewID())
	probe(f.id, f.invitee) // nothing has been sent to them
	probe(f.id, "")
	probe(f.id, "not-a-uuid")
	probe("not-a-uuid", f.creator)
	probe(agreement.NewID(), f.creator)

	other := newFixture(t)
	probe(f.id, other.creator) // a participant, but of a different agreement
	if !reflect.DeepEqual(before, f.snapshot()) {
		t.Fatal("a refused request changed something")
	}

	f.send(f.creator, f.first)
	view, err := f.store.View(f.ctx, f.id, f.invitee)
	check(t, err)
	if view.Role != agreement.RoleInvitee || view.State != agreement.StateAwaiting {
		t.Fatalf("got %+v", view)
	}
}

func TestFailedCommandStoresNothing(t *testing.T) {
	f := newFixture(t)
	before := f.snapshot()
	boom := errors.New("refused")
	err := f.store.Update(f.ctx, f.id, f.creator, func(a *agreement.Agreement, now time.Time) error {
		check(t, a.Send(f.creator, f.first, f.key, now)) // mutates, then fails
		return boom
	})
	if err != boom || !reflect.DeepEqual(before, f.snapshot()) {
		t.Fatalf("got %v, or a partial write", err)
	}
}

func TestLateAcceptanceStoresExpiry(t *testing.T) {
	f := newFixture(t)
	f.send(f.creator, f.first)
	f.apply(f.creator, accept(f.creator, f.first))
	late := start.Add(agreement.OfferTTL + time.Hour)
	f.at(late)

	view, err := f.store.View(f.ctx, f.id, f.invitee)
	check(t, err)
	if view.State != agreement.StateExpired || f.states()[f.first] != agreement.VersionSent {
		t.Fatal("a read must show expiry without writing it")
	}
	if err := f.store.Update(f.ctx, f.id, f.invitee, accept(f.invitee, f.first)); !errors.Is(err, agreement.ErrNotOpen) {
		t.Fatalf("got %v", err)
	}
	s := f.snapshot()
	if s.Versions[0].State != agreement.VersionExpired || len(s.Acceptances) != 1 {
		t.Fatal("expiry was not stored, or a late acceptance was")
	}
}

func TestEraseAndRestrictRoundTrip(t *testing.T) {
	for name, do := range map[string]func(*agreement.Agreement, agreement.ID, time.Time) error{
		"erase":    (*agreement.Agreement).Erase,
		"restrict": (*agreement.Agreement).Restrict,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.send(f.creator, f.first)
			f.activate(f.first)
			before := f.snapshot()
			check(t, f.store.UpdateAsSystem(f.ctx, f.id, func(a *agreement.Agreement, now time.Time) error {
				return do(a, f.first, now)
			}))
			after := f.snapshot()
			if !slices.Equal(after.Events[:len(before.Events)], before.Events) || !slices.Equal(after.Acceptances, before.Acceptances) {
				t.Fatal("history changed")
			}
			view, err := f.store.View(f.ctx, f.id, f.invitee)
			check(t, err)
			if view.Versions[0].ContentAvailable || view.Versions[0].Terms != (agreement.Terms{}) {
				t.Fatal("content still shown")
			}
		})
	}
}

func inParallel(fs ...func() error) []error {
	errs := make([]error, len(fs))
	var wg sync.WaitGroup
	ready := make(chan struct{})
	for i, fn := range fs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ready
			errs[i] = fn()
		}()
	}
	close(ready)
	wg.Wait()
	return errs
}

func TestConcurrentAcceptancesActivateOnce(t *testing.T) {
	for range 20 {
		t.Run("race", func(t *testing.T) { // each run closes its pool
			f := newFixture(t)
			f.send(f.creator, f.first)
			var calls []func() error
			for range 3 { // both people, each retrying
				for _, who := range []agreement.ID{f.creator, f.invitee} {
					calls = append(calls, func() error { return f.store.Update(f.ctx, f.id, who, accept(who, f.first)) })
				}
			}
			for _, err := range inParallel(calls...) {
				check(t, err)
			}
			s := f.snapshot()
			activated := 0
			for _, e := range s.Events {
				if e.Type == agreement.EventActivated {
					activated++
				}
			}
			if len(s.Acceptances) != 2 || activated != 1 || s.Versions[0].State != agreement.VersionActive {
				t.Fatalf("%d acceptances, %d activations", len(s.Acceptances), activated)
			}
		})
	}
}

func TestAcceptRacingWithdrawHasOneWinner(t *testing.T) {
	for range 30 {
		t.Run("race", func(t *testing.T) { // each run closes its pool
			f := newFixture(t)
			f.send(f.creator, f.first)
			f.apply(f.creator, accept(f.creator, f.first))
			errs := inParallel(
				func() error { return f.store.Update(f.ctx, f.id, f.invitee, accept(f.invitee, f.first)) },
				func() error {
					return f.store.Update(f.ctx, f.id, f.creator, func(a *agreement.Agreement, now time.Time) error {
						return a.Withdraw(f.creator, f.first, now)
					})
				},
			)
			state := f.states()[f.first]
			accepted := errs[0] == nil && errors.Is(errs[1], agreement.ErrNotOpen) && state == agreement.VersionActive
			withdrawn := errs[1] == nil && errors.Is(errs[0], agreement.ErrNotOpen) && state == agreement.VersionWithdrawn
			if accepted == withdrawn {
				t.Fatalf("got %v, state %s", errs, state)
			}
		})
	}
}

// The database must refuse even if the application is wrong.
func TestDatabaseRefusesRewrites(t *testing.T) {
	active := newFixture(t)
	active.send(active.creator, active.first)
	active.activate(active.first)
	open := newFixture(t)
	open.send(open.creator, open.first)
	erased := newFixture(t)
	erased.send(erased.creator, erased.first)
	check(t, erased.store.UpdateAsSystem(erased.ctx, erased.id, func(a *agreement.Agreement, now time.Time) error {
		return a.Erase(erased.first, now)
	}))
	draft := newFixture(t)

	const acceptSQL = `
		INSERT INTO app.acceptances
		    (agreement_id, version_id, participant_id, accepted_at, method_clause_version, adult_affirmed,
		     adult_text_version, channel, channel_verified_at, channel_supplied_by, digest_key_id, digest_mac)
		SELECT v.agreement_id, v.id, $2::uuid, now(), 'm', %ADULT%, 'a', 'email', now(), 'creator',
		       coalesce(v.digest_key_id, 'none'), %MAC%
		FROM app.versions v WHERE v.id = $1`
	acceptance := func(adult, mac string) string {
		return strings.NewReplacer("%ADULT%", adult, "%MAC%", mac).Replace(acceptSQL)
	}
	const mac = "coalesce(v.digest_mac, 'none')"

	for _, tc := range []struct {
		name, code, sql string
		args            []any
	}{
		{"edit sent text", "AG003", `UPDATE app.version_contents SET what = 'x' WHERE version_id = $1`, []any{active.first}},
		{"edit sent amount", "AG003", `UPDATE app.version_contents SET amount_cents = 1 WHERE version_id = $1`, []any{open.first}},
		{"undo erasure", "AG003", `UPDATE app.version_contents SET erased_at = NULL WHERE version_id = $1`, []any{erased.first}},
		{"erase but keep text", "23514", `UPDATE app.version_contents SET erased_at = now() WHERE version_id = $1`, []any{open.first}},
		{"extend an offer", "AG003", `UPDATE app.versions SET expires_at = expires_at + interval '1 day' WHERE id = $1`, []any{open.first}},
		{"replace a digest", "AG003", `UPDATE app.versions SET digest_mac = 'x' WHERE id = $1`, []any{open.first}},
		{"renumber", "AG003", `UPDATE app.versions SET number = 9 WHERE id = $1`, []any{open.first}},
		{"change author", "AG003", `UPDATE app.versions SET author_id = $2 WHERE id = $1`, []any{open.first, open.invitee}},
		{"activate without both", "AG004", `UPDATE app.versions SET state = 'active' WHERE id = $1`, []any{open.first}},
		{"reopen active", "AG002", `UPDATE app.versions SET state = 'sent' WHERE id = $1`, []any{active.first}},
		{"rewrite acceptance", "AG001", `UPDATE app.acceptances SET accepted_at = now() WHERE version_id = $1`, []any{active.first}},
		{"rewrite event", "AG001", `UPDATE app.events SET at = now() WHERE agreement_id = $1`, []any{active.id}},
		{"swap participant", "AG001", `UPDATE app.participants SET role = role WHERE id = $1`, []any{active.creator}},
		{"rewrite agreement", "AG001", `UPDATE app.agreements SET created_at = now() WHERE id = $1`, []any{active.id}},
		{"accept a draft", "AG004", acceptance("true", mac), []any{draft.first, draft.creator}},
		{"accept other content", "AG004", acceptance("true", "'other'"), []any{open.first, open.creator}},
		{"accept as a minor", "23514", acceptance("false", mac), []any{open.first, open.creator}},
		{"accept for another agreement", "23503", acceptance("true", mac), []any{open.first, active.creator}},
		{"accept erased", "AG004", acceptance("true", mac), []any{erased.first, erased.creator}},
		{"insert as active", "AG002", `
			INSERT INTO app.versions (id, agreement_id, number, author_id, state, created_at)
			VALUES (gen_random_uuid(), $1, 2, $2, 'active', now())`, []any{open.id, open.creator}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := active.pool.Begin(active.ctx)
			check(t, err)
			defer func() { _ = tx.Rollback(active.ctx) }()
			_, err = tx.Exec(active.ctx, tc.sql, tc.args...)
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || pg.Code != tc.code {
				t.Fatalf("got %v, want %s", err, tc.code)
			}
		})
	}
}

// Read from the catalog, so the test never has to attempt a deletion.
func TestDeletionGuardsAreInstalled(t *testing.T) {
	f := newFixture(t)
	const deleteBit, truncateBit, beforeBit = 8, 32, 2
	for _, table := range []string{"agreements", "participants", "versions", "version_contents", "acceptances", "events"} {
		for _, bit := range []int{deleteBit, truncateBit} {
			var n int
			check(t, f.pool.QueryRow(f.ctx, `
				SELECT count(*) FROM pg_trigger
				WHERE tgrelid = ('app.' || $1)::regclass AND tgenabled = 'O'
				  AND tgfoid = 'app.refuse_change()'::regprocedure
				  AND (tgtype::int & $2) <> 0 AND (tgtype::int & $3) <> 0`,
				table, bit, beforeBit).Scan(&n))
			if n != 1 {
				t.Errorf("%s has no guard for trigger bit %d", table, bit)
			}
		}
	}
}

func TestSchemaHasNoDebtTypeOrEventTextColumns(t *testing.T) {
	f := newFixture(t)
	rows, err := f.pool.Query(f.ctx, `SELECT column_name::text FROM information_schema.columns WHERE table_schema = 'app'`)
	check(t, err)
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	check(t, err)
	for _, name := range names {
		for _, banned := range []string{"interest", "penalty", "accru", "category", "loan", "user_type", "cpf", "birth", "rate"} {
			if strings.Contains(name, banned) {
				t.Errorf("column %s is not allowed", name)
			}
		}
	}

	rows, err = f.pool.Query(f.ctx, `
		SELECT column_name::text FROM information_schema.columns
		WHERE table_schema = 'app' AND table_name = 'events' ORDER BY ordinal_position`)
	check(t, err)
	events, err := pgx.CollectRows(rows, pgx.RowTo[string])
	check(t, err)
	if want := []string{"agreement_id", "seq", "type", "actor_id", "version_id", "at"}; !slices.Equal(events, want) {
		t.Fatalf("review any new event column for personal data: %v", events)
	}
}

func TestDatabaseErrorsAreRedacted(t *testing.T) {
	err := redact("update", &pgconn.PgError{Code: "23514", Message: "AGREEMENT-TEXT", Detail: "AGREEMENT-TEXT"})
	if strings.Contains(err.Error(), "AGREEMENT-TEXT") || !strings.Contains(err.Error(), "23514") {
		t.Fatalf("got %v", err)
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		t.Fatal("the raw error is still reachable")
	}
}
