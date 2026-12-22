package postgres

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"agreements/api/internal/agreement"
)

var uuidFormat = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Agreements stores agreements. Every participant path checks membership, and all
// changes to one agreement wait their turn on its row.
type Agreements struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewAgreements(pool *pgxpool.Pool) *Agreements {
	return &Agreements{pool: pool, now: time.Now}
}

func (s *Agreements) Create(ctx context.Context, a *agreement.Agreement) error {
	snap := a.Snapshot()
	return redact("create", pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return create(ctx, tx, snap)
	}))
}

func create(ctx context.Context, tx pgx.Tx, after agreement.Snapshot) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO app.agreements (id, template_id, created_at) VALUES ($1, nullif($2, ''), $3)`,
		after.ID, after.TemplateID, after.CreatedAt); err != nil {
		return err
	}
	for _, p := range after.Participants {
		if _, err := tx.Exec(ctx,
			`INSERT INTO app.participants (id, agreement_id, role, channel_supplied_by) VALUES ($1, $2, $3, $4)`,
			p.ID, after.ID, p.Role, p.ChannelSuppliedBy); err != nil {
			return err
		}
	}
	return save(ctx, tx, agreement.Snapshot{}, after)
}

// View returns only what the actor may see. It writes nothing.
func (s *Agreements) View(ctx context.Context, id, actor agreement.ID) (agreement.View, error) {
	var out agreement.View
	if !validIDs(id, actor) {
		return out, agreement.ErrNotFound
	}
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, opts, func(tx pgx.Tx) error {
		a, err := load(ctx, tx, id, false)
		if err != nil {
			return err
		}
		out, err = a.ViewFor(actor, s.now())
		return err
	})
	return out, redact("view", err)
}

// Change is one domain command, given the time at which the agreement was locked.
type Change func(a *agreement.Agreement, now time.Time) error

// Update runs a participant's command. A failed command stores nothing but a due expiry.
func (s *Agreements) Update(ctx context.Context, id, actor agreement.ID, change Change) error {
	if !validIDs(id, actor) {
		return agreement.ErrNotFound
	}
	return s.update(ctx, id, change, func(a *agreement.Agreement, now time.Time) error {
		_, err := a.ViewFor(actor, now)
		return err
	}, nil)
}

// UpdateAsSystem is for retention and reviewed restrictions, never for participant requests.
func (s *Agreements) UpdateAsSystem(ctx context.Context, id agreement.ID, change Change) error {
	if !validIDs(id) {
		return agreement.ErrNotFound
	}
	return s.update(ctx, id, change, nil, nil)
}

// also runs in the same transaction after a successful change; its error undoes everything.
type also func(ctx context.Context, tx pgx.Tx, a *agreement.Agreement, now time.Time) error

func (s *Agreements) update(ctx context.Context, id agreement.ID, change, authorize Change, after also) error {
	var refused error
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		a, err := load(ctx, tx, id, true)
		if err != nil {
			return err
		}
		now := s.now() // after the lock, so a wait cannot stretch an offer past its expiry
		if authorize != nil {
			if err := authorize(a, now); err != nil {
				return err
			}
		}
		before := a.Snapshot()
		a.Settle(now)
		settled := a.Snapshot()
		if refused = change(a, now); refused != nil {
			return save(ctx, tx, before, settled)
		}
		if err := save(ctx, tx, before, a.Snapshot()); err != nil {
			return err
		}
		if after != nil {
			return after(ctx, tx, a, now)
		}
		return nil
	})
	if err != nil {
		return redact("update", err)
	}
	return refused
}

func load(ctx context.Context, tx pgx.Tx, id agreement.ID, lock bool) (*agreement.Agreement, error) {
	s := agreement.Snapshot{ID: id}
	query := `SELECT coalesce(template_id, ''), created_at FROM app.agreements WHERE id = $1`
	if lock {
		query += ` FOR UPDATE`
	}
	if err := tx.QueryRow(ctx, query, id).Scan(&s.TemplateID, &s.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, agreement.ErrNotFound
		}
		return nil, err
	}
	s.CreatedAt = s.CreatedAt.UTC()

	rows, err := tx.Query(ctx, `
		SELECT id::text, role, channel_supplied_by
		FROM app.participants WHERE agreement_id = $1`, id)
	if err != nil {
		return nil, err
	}
	people, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreement.Participant, error) {
		var p agreement.Participant
		err := r.Scan(&p.ID, &p.Role, &p.ChannelSuppliedBy)
		return p, err
	})
	if err != nil {
		return nil, err
	}
	if len(people) != 2 {
		return nil, agreement.ErrCorrupt
	}
	for _, p := range people {
		i := 0
		if p.Role == agreement.RoleInvitee {
			i = 1
		}
		s.Participants[i] = p
	}

	rows, err = tx.Query(ctx, `
		SELECT v.id::text, v.number, coalesce(v.base_id::text, ''), v.author_id::text, v.state,
		       v.created_at, v.sent_at, v.expires_at,
		       coalesce(v.digest_key_id, ''), coalesce(v.digest_mac, ''), v.restricted_at,
		       c.creator_name, c.invitee_name, c.what, c.done_when, c.due,
		       coalesce(to_char(c.due_date, 'YYYY-MM-DD'), ''), c.amount_cents, c.currency, c.erased_at
		FROM app.versions v
		JOIN app.version_contents c ON c.version_id = v.id
		WHERE v.agreement_id = $1
		ORDER BY v.position`, id)
	if err != nil {
		return nil, err
	}
	s.Versions, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreement.Version, error) {
		var v agreement.Version
		var sent, expires, restricted, erased *time.Time
		t := &v.Terms
		err := r.Scan(&v.ID, &v.Number, &v.BaseID, &v.AuthorID, &v.State,
			&v.CreatedAt, &sent, &expires,
			&v.Digest.KeyID, &v.Digest.MAC, &restricted,
			&t.CreatorName, &t.InviteeName, &t.What, &t.DoneWhen, &t.Due,
			&t.DueDate, &t.AmountCents, &t.Currency, &erased)
		v.CreatedAt = v.CreatedAt.UTC()
		v.SentAt, v.ExpiresAt = timeOrZero(sent), timeOrZero(expires)
		v.Restricted, v.Erased = timeOrZero(restricted), timeOrZero(erased)
		return v, err
	})
	if err != nil {
		return nil, err
	}

	rows, err = tx.Query(ctx, `
		SELECT version_id::text, participant_id::text, accepted_at, method_clause_version,
		       adult_affirmed, adult_text_version, channel, channel_verified_at, channel_supplied_by,
		       digest_key_id, digest_mac
		FROM app.acceptances WHERE agreement_id = $1
		ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	s.Acceptances, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreement.Acceptance, error) {
		var x agreement.Acceptance
		err := r.Scan(&x.VersionID, &x.ParticipantID, &x.At, &x.MethodClauseVersion,
			&x.AdultAffirmed, &x.AdultTextVersion, &x.Channel, &x.ChannelVerifiedAt, &x.ChannelSuppliedBy,
			&x.Digest.KeyID, &x.Digest.MAC)
		x.At, x.ChannelVerifiedAt = x.At.UTC(), x.ChannelVerifiedAt.UTC()
		return x, err
	})
	if err != nil {
		return nil, err
	}
	if len(s.Acceptances) == 0 {
		s.Acceptances = nil // as the domain has it
	}

	rows, err = tx.Query(ctx, `
		SELECT seq, type, coalesce(actor_id::text, ''), version_id::text, at
		FROM app.events WHERE agreement_id = $1
		ORDER BY seq`, id)
	if err != nil {
		return nil, err
	}
	s.Events, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (agreement.Event, error) {
		var e agreement.Event
		err := r.Scan(&e.Seq, &e.Type, &e.ActorID, &e.VersionID, &e.At)
		e.At = e.At.UTC()
		return e, err
	})
	if err != nil {
		return nil, err
	}

	return agreement.Restore(s)
}

// save writes only differences. History can only be inserted.
func save(ctx context.Context, tx pgx.Tx, before, after agreement.Snapshot) error {
	if len(after.Versions) < len(before.Versions) || len(after.Acceptances) < len(before.Acceptances) ||
		len(after.Events) < len(before.Events) {
		return agreement.ErrCorrupt
	}
	old := slices.Clone(before.Versions)
	// The order matters: the indexes allow one draft per person, one open and one active
	// version, so a place is vacated before it is filled.
	for i, o := range old {
		v := after.Versions[i]
		if v.State == o.State || v.State == agreement.VersionSent || v.State == agreement.VersionActive {
			continue
		}
		if err := updateVersion(ctx, tx, v); err != nil {
			return err
		}
		old[i].State, old[i].Restricted = v.State, v.Restricted
	}
	for _, v := range after.Versions[len(before.Versions):] {
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.versions (id, agreement_id, number, base_id, author_id, state, created_at)
			VALUES ($1, $2, 0, nullif($3::text, '')::uuid, $4, 'draft', $5)`,
			v.ID, after.ID, string(v.BaseID), v.AuthorID, v.CreatedAt); err != nil {
			return err
		}
		t := v.Terms
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.version_contents
			    (version_id, creator_name, invitee_name, what, done_when, due, due_date, amount_cents, currency)
			VALUES ($1, $2, $3, $4, $5, $6, nullif($7::text, '')::date, $8, $9)`,
			v.ID, t.CreatorName, t.InviteeName, t.What, t.DoneWhen, t.Due, t.DueDate, t.AmountCents, t.Currency); err != nil {
			return err
		}
		old = append(old, agreement.Version{
			ID: v.ID, BaseID: v.BaseID, AuthorID: v.AuthorID,
			State: agreement.VersionDraft, Terms: v.Terms, CreatedAt: v.CreatedAt,
		})
	}

	for i, v := range after.Versions {
		if v.Terms == old[i].Terms && v.Erased.Equal(old[i].Erased) {
			continue
		}
		t := v.Terms
		if _, err := tx.Exec(ctx, `
			UPDATE app.version_contents
			SET creator_name = $2, invitee_name = $3, what = $4, done_when = $5, due = $6,
			    due_date = nullif($7::text, '')::date, amount_cents = $8, currency = $9, erased_at = $10
			WHERE version_id = $1`,
			v.ID, t.CreatorName, t.InviteeName, t.What, t.DoneWhen, t.Due, t.DueDate, t.AmountCents, t.Currency,
			nullTime(v.Erased)); err != nil {
			return err
		}
	}

	// A version is sent after its content is final and before anyone's acceptance of it.
	for i, v := range after.Versions {
		if v.State != agreement.VersionSent || old[i].State == agreement.VersionSent {
			continue
		}
		if err := updateVersion(ctx, tx, v); err != nil {
			return err
		}
		old[i].State, old[i].Number, old[i].Restricted = v.State, v.Number, v.Restricted
	}

	// Acceptances go before the activation that depends on them.
	for _, x := range after.Acceptances[len(before.Acceptances):] {
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.acceptances
			    (agreement_id, version_id, participant_id, accepted_at, method_clause_version, adult_affirmed,
			     adult_text_version, channel, channel_verified_at, channel_supplied_by, digest_key_id, digest_mac)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			after.ID, x.VersionID, x.ParticipantID, x.At, x.MethodClauseVersion, x.AdultAffirmed,
			x.AdultTextVersion, x.Channel, x.ChannelVerifiedAt, x.ChannelSuppliedBy,
			x.Digest.KeyID, x.Digest.MAC); err != nil {
			return err
		}
	}

	for i, v := range after.Versions {
		o := old[i]
		if v.State == o.State && v.Number == o.Number && v.Restricted.Equal(o.Restricted) {
			continue
		}
		if err := updateVersion(ctx, tx, v); err != nil {
			return err
		}
	}

	for _, e := range after.Events[len(before.Events):] {
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.events (agreement_id, seq, type, actor_id, version_id, at)
			VALUES ($1, $2, $3, nullif($4::text, '')::uuid, $5, $6)`,
			after.ID, e.Seq, e.Type, string(e.ActorID), e.VersionID, e.At); err != nil {
			return err
		}
	}
	return nil
}

func updateVersion(ctx context.Context, tx pgx.Tx, v agreement.Version) error {
	_, err := tx.Exec(ctx, `
		UPDATE app.versions
		SET state = $2, number = $3, sent_at = $4, expires_at = $5,
		    digest_key_id = nullif($6, ''), digest_mac = nullif($7, ''), restricted_at = $8
		WHERE id = $1`,
		v.ID, v.State, v.Number, nullTime(v.SentAt), nullTime(v.ExpiresAt),
		v.Digest.KeyID, v.Digest.MAC, nullTime(v.Restricted))
	return err
}

// redact drops PostgreSQL's message and detail, which can quote agreement text.
func redact(op string, err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return fmt.Errorf("agreements %s: sqlstate %s", op, pg.Code)
	}
	return err
}

func validIDs(ids ...agreement.ID) bool {
	for _, id := range ids {
		if !uuidFormat.MatchString(string(id)) {
			return false
		}
	}
	return true
}

func timeOrZero(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.UTC()
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
