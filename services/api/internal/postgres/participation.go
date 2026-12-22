package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"agreements/api/internal/account"
	"agreements/api/internal/agreement"
)

var (
	// ErrInviteeEmailRequired means the creator has never said whom to invite.
	ErrInviteeEmailRequired = errors.New("invitee email required")
	// ErrInvitationRefused covers a block and inviting oneself. The creator is not told which.
	ErrInvitationRefused = errors.New("invitation refused")
	// ErrTooManyReports is a ceiling per agreement, so links cannot flood the review queue.
	ErrTooManyReports = errors.New("too many reports")
)

// reportsPerDay is per agreement, from every source together.
const reportsPerDay = 20

// Participation is what an account is in one agreement.
type Participation struct {
	Account       agreement.ID
	Actor         agreement.ID
	Role          agreement.Role
	InviteeJoined bool
	// Blocked is true only for an invitee who blocked the creator.
	Blocked bool
}

// CreateFor stores a new agreement with the account as its creator.
func (s *Agreements) CreateFor(ctx context.Context, owner agreement.ID, a *agreement.Agreement) error {
	if !validIDs(owner) {
		return agreement.ErrNotFound
	}
	snap := a.Snapshot()
	return redact("create", pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := create(ctx, tx, snap); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO app.participant_accounts (participant_id, agreement_id, account_id, linked_at)
			VALUES ($1, $2, $3, $4)`,
			snap.Participants[0].ID, snap.ID, owner, snap.CreatedAt)
		return err
	}))
}

// Participation finds the account's place in an agreement. Anything else is ErrNotFound,
// so a guessed or forwarded ID reveals nothing.
func (s *Agreements) Participation(ctx context.Context, id, owner agreement.ID) (Participation, error) {
	if !validIDs(id, owner) {
		return Participation{}, agreement.ErrNotFound
	}
	p, err := s.participation(ctx, id, owner)
	if errors.Is(err, agreement.ErrNotFound) {
		// The account may have proved the invited email since the invitation was sent.
		if err := s.LinkInvitations(ctx, owner); err != nil {
			return Participation{}, err
		}
		p, err = s.participation(ctx, id, owner)
	}
	return p, err
}

func (s *Agreements) participation(ctx context.Context, id, owner agreement.ID) (Participation, error) {
	p := Participation{Account: owner}
	err := s.pool.QueryRow(ctx, `
		SELECT pa.participant_id::text, p.role,
		       EXISTS (SELECT 1 FROM app.participant_accounts x
		               JOIN app.participants q ON q.id = x.participant_id
		               WHERE x.agreement_id = $1 AND q.role = 'invitee'),
		       p.role = 'invitee' AND EXISTS (
		           SELECT 1
		           FROM (SELECT kind, key_id, channel_mac FROM app.invitations
		                 WHERE participant_id = pa.participant_id
		                 ORDER BY created_at DESC LIMIT 1) i
		           JOIN app.participant_accounts c
		             ON c.agreement_id = $1 AND c.participant_id <> pa.participant_id
		           JOIN app.blocks b
		             ON b.kind = i.kind AND b.key_id = i.key_id AND b.channel_mac = i.channel_mac
		            AND b.blocked_account_id = c.account_id)
		FROM app.participant_accounts pa
		JOIN app.participants p ON p.id = pa.participant_id
		WHERE pa.agreement_id = $1 AND pa.account_id = $2`, id, owner,
	).Scan(&p.Actor, &p.Role, &p.InviteeJoined, &p.Blocked)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, agreement.ErrNotFound
	}
	return p, redact("participation", err)
}

// LinkInvitations makes the account the invitee of every open invitation to a channel it has
// proved. That proof is what D2 requires before the terms are shown.
func (s *Agreements) LinkInvitations(ctx context.Context, owner agreement.ID) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO app.participant_accounts (participant_id, agreement_id, account_id, linked_at)
		SELECT DISTINCT ON (i.agreement_id) i.participant_id, i.agreement_id, $1, $2
		FROM app.invitations i
		JOIN app.account_channels c
		  ON c.kind = i.kind AND c.key_id = i.key_id AND c.channel_mac = i.channel_mac AND c.account_id = $1
		WHERE i.revoked_at IS NULL AND i.expires_at > $2
		  AND NOT EXISTS (SELECT 1 FROM app.participant_accounts x WHERE x.participant_id = i.participant_id)
		  AND NOT EXISTS (SELECT 1 FROM app.participant_accounts x
		                  WHERE x.agreement_id = i.agreement_id AND x.account_id = $1)
		ORDER BY i.agreement_id
		ON CONFLICT DO NOTHING`, owner, s.now())
	return redact("link", err)
}

// listLimit keeps one request bounded. Paging comes when someone needs it.
const listLimit = 200

// List returns the views of the account's agreements, newest link first.
func (s *Agreements) List(ctx context.Context, owner agreement.ID) ([]agreement.View, error) {
	if !validIDs(owner) {
		return nil, nil
	}
	if err := s.LinkInvitations(ctx, owner); err != nil {
		return nil, err
	}
	var out []agreement.View
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, opts, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT agreement_id::text, participant_id::text FROM app.participant_accounts
			WHERE account_id = $1 ORDER BY linked_at DESC LIMIT $2`, owner, listLimit)
		if err != nil {
			return err
		}
		type link struct{ agreement, actor agreement.ID }
		links, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (link, error) {
			var l link
			return l, r.Scan(&l.agreement, &l.actor)
		})
		if err != nil {
			return err
		}
		now := s.now()
		for _, l := range links {
			a, err := load(ctx, tx, l.agreement, false)
			if err != nil {
				return err
			}
			// An invitee is linked once the offer exists, so this only fails for corrupt data.
			v, err := a.ViewFor(l.actor, now)
			if err != nil {
				continue
			}
			out = append(out, v)
		}
		return nil
	})
	return out, redact("list", err)
}

// NewInvitation is what the handler prepares; the store decides whether it is needed.
type NewInvitation struct {
	// Invitee is zero to reuse the last invited email.
	Invitee   account.Invitee
	TokenHash []byte
}

// Send runs the sending command. When the creator sends and the invitee has not joined yet,
// it also replaces the invitation, valid exactly as long as the offer. It reports when the
// new invitation expires, or a zero time if none was needed.
func (s *Agreements) Send(
	ctx context.Context, id, actor, version agreement.ID, change Change, invite NewInvitation,
) (time.Time, error) {
	if !validIDs(id, actor, version) {
		return time.Time{}, agreement.ErrNotFound
	}
	var expires time.Time
	err := s.update(ctx, id, change, func(a *agreement.Agreement, now time.Time) error {
		_, err := a.ViewFor(actor, now)
		return err
	}, func(ctx context.Context, tx pgx.Tx, a *agreement.Agreement, now time.Time) error {
		snap := a.Snapshot()
		creator, invitee := snap.Participants[0], snap.Participants[1]
		if actor != creator.ID {
			return nil
		}
		var joined bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.participant_accounts WHERE participant_id = $1)`,
			invitee.ID).Scan(&joined); err != nil {
			return err
		}
		if joined {
			return nil
		}
		for _, v := range snap.Versions {
			if v.ID == version {
				expires = v.ExpiresAt
			}
		}
		return invite.issue(ctx, tx, snap.ID, invitee.ID, creator.ID, now, expires)
	})
	if err != nil {
		return time.Time{}, err
	}
	return expires, nil
}

func (n NewInvitation) issue(ctx context.Context, tx pgx.Tx, id, invitee, creator agreement.ID, now, expires time.Time) error {
	in := n.Invitee
	if in.Channel.MAC == nil {
		err := tx.QueryRow(ctx, `
			SELECT kind, key_id, channel_mac, channel_sealed, channel_hint FROM app.invitations
			WHERE participant_id = $1 AND channel_sealed IS NOT NULL
			ORDER BY created_at DESC LIMIT 1`, invitee,
		).Scan(&in.Channel.Kind, &in.Channel.KeyID, &in.Channel.MAC, &in.Sealed, &in.Hint)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInviteeEmailRequired
		}
		if err != nil {
			return err
		}
	}
	var refused bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
		    SELECT 1 FROM app.participant_accounts pa
		    JOIN app.account_channels c ON c.account_id = pa.account_id
		    WHERE pa.participant_id = $1 AND c.kind = $2 AND c.key_id = $3 AND c.channel_mac = $4
		) OR EXISTS (
		    SELECT 1 FROM app.participant_accounts pa
		    JOIN app.blocks b ON b.blocked_account_id = pa.account_id
		    WHERE pa.participant_id = $1 AND b.kind = $2 AND b.key_id = $3 AND b.channel_mac = $4
		)`, creator, in.Channel.Kind, in.Channel.KeyID, in.Channel.MAC).Scan(&refused); err != nil {
		return err
	}
	if refused {
		return ErrInvitationRefused
	}
	if _, err := tx.Exec(ctx, `
		UPDATE app.invitations SET revoked_at = $2, channel_sealed = NULL
		WHERE participant_id = $1 AND revoked_at IS NULL`, invitee, now); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO app.invitations (id, agreement_id, participant_id, token_hash, kind, key_id, channel_mac,
		                             channel_sealed, channel_hint, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		agreement.NewID(), id, invitee, n.TokenHash, in.Channel.Kind, in.Channel.KeyID, in.Channel.MAC,
		in.Sealed, in.Hint, now, expires)
	return err
}

// RenewInvitation replaces the link for a creator who lost it. Earlier links stop working.
func (s *Agreements) RenewInvitation(ctx context.Context, id, actor agreement.ID, tokenHash []byte) (time.Time, error) {
	if !validIDs(id, actor) {
		return time.Time{}, agreement.ErrNotFound
	}
	var expires time.Time
	err := s.update(ctx, id, func(a *agreement.Agreement, now time.Time) error {
		v, err := a.ViewFor(actor, now)
		if err != nil {
			return err
		}
		if v.Role != agreement.RoleCreator {
			return agreement.ErrNotAllowed
		}
		for _, x := range v.Versions {
			if x.State == agreement.VersionSent {
				expires = x.ExpiresAt
			}
		}
		if expires.IsZero() {
			return agreement.ErrNotOpen
		}
		return nil
	}, nil, func(ctx context.Context, tx pgx.Tx, a *agreement.Agreement, now time.Time) error {
		snap := a.Snapshot()
		var joined bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.participant_accounts WHERE participant_id = $1)`,
			snap.Participants[1].ID).Scan(&joined); err != nil {
			return err
		}
		if joined {
			return agreement.ErrNotAllowed // they can open it from their own list
		}
		return NewInvitation{TokenHash: tokenHash}.issue(ctx, tx, id, snap.Participants[1].ID, actor, now, expires)
	})
	return expires, err
}

// InvitationInfo is what a link reveals before any code: nothing from the terms.
type InvitationInfo struct {
	AgreementID agreement.ID
	Open        bool
	Hint        string
	Sealed      []byte // nil once the invitation has ended
}

// Invitation looks up a link. A revoked link is as unknown as a made-up one.
func (s *Agreements) Invitation(ctx context.Context, tokenHash []byte) (InvitationInfo, error) {
	var out InvitationInfo
	if tokenHash == nil {
		return out, agreement.ErrNotFound
	}
	var expires time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT agreement_id::text, channel_hint, channel_sealed, expires_at FROM app.invitations
		WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash,
	).Scan(&out.AgreementID, &out.Hint, &out.Sealed, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, agreement.ErrNotFound
	}
	if err != nil {
		return out, redact("invitation", err)
	}
	now := s.now()
	if now.Before(expires) {
		opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
		err = pgx.BeginTxFunc(ctx, s.pool, opts, func(tx pgx.Tx) error {
			a, err := load(ctx, tx, out.AgreementID, false)
			if err != nil {
				return err
			}
			a.Settle(now)
			out.Open = a.State() == agreement.StateAwaiting || a.State() == agreement.StateActive
			return nil
		})
	}
	if !out.Open {
		out.Sealed = nil
	}
	return out, redact("invitation", err)
}

// SetBlock lets the invitee stop or allow new invitations from the creator to the invited channel.
func (s *Agreements) SetBlock(ctx context.Context, id, owner agreement.ID, blocked bool) error {
	p, err := s.Participation(ctx, id, owner)
	if err != nil {
		return err
	}
	if p.Role != agreement.RoleInvitee {
		return agreement.ErrNotAllowed
	}
	query := `
		INSERT INTO app.blocks (kind, key_id, channel_mac, blocked_account_id, created_at)
		SELECT i.kind, i.key_id, i.channel_mac, c.account_id, $3
		FROM (SELECT kind, key_id, channel_mac FROM app.invitations
		      WHERE participant_id = $2 ORDER BY created_at DESC LIMIT 1) i
		JOIN app.participant_accounts c ON c.agreement_id = $1 AND c.participant_id <> $2
		ON CONFLICT DO NOTHING`
	if !blocked {
		query = `
			DELETE FROM app.blocks b
			USING (SELECT kind, key_id, channel_mac FROM app.invitations
			       WHERE participant_id = $2 ORDER BY created_at DESC LIMIT 1) i,
			      app.participant_accounts c
			WHERE c.agreement_id = $1 AND c.participant_id <> $2 AND $3::timestamptz IS NOT NULL
			  AND b.kind = i.kind AND b.key_id = i.key_id AND b.channel_mac = i.channel_mac
			  AND b.blocked_account_id = c.account_id`
	}
	_, err = s.pool.Exec(ctx, query, id, p.Actor, s.now())
	return redact("block", err)
}

// Report records a reason for review. Who reported is kept only as a role.
func (s *Agreements) Report(ctx context.Context, id agreement.ID, source, reason string) error {
	if !validIDs(id) {
		return agreement.ErrNotFound
	}
	return redact("report", pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM app.agreements WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		now := s.now()
		var recent int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM app.reports WHERE agreement_id = $1 AND created_at > $2`,
			id, now.Add(-24*time.Hour)).Scan(&recent); err != nil {
			return err
		}
		if recent >= reportsPerDay {
			return ErrTooManyReports
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO app.reports (id, agreement_id, source, reason, created_at) VALUES ($1, $2, $3, $4, $5)`,
			agreement.NewID(), id, source, reason, now)
		return err
	}))
}
