package postgres

import (
	"context"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"agreements/api/internal/account"
)

// Accounts stores accounts, sign-in challenges and sessions.
type Accounts struct {
	pool *pgxpool.Pool
}

func NewAccounts(pool *pgxpool.Pool) *Accounts { return &Accounts{pool: pool} }

var _ account.Store = (*Accounts)(nil)

// lockChannel makes requests for one channel take turns: for limits and for the first account.
func lockChannel(ctx context.Context, tx pgx.Tx, c account.ChannelRef) error {
	key := string(c.Kind) + ":" + c.KeyID + ":" + hex.EncodeToString(c.MAC)
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key)
	return err
}

func (s *Accounts) AddChallenge(ctx context.Context, c account.Challenge, l account.Limits) error {
	return redact("add challenge", pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockChannel(ctx, tx, c.Channel); err != nil {
			return err
		}
		var justSent, lastHour, lastDay int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FILTER (WHERE created_at > $4),
			       count(*) FILTER (WHERE created_at > $5),
			       count(*)
			FROM app.sign_in_challenges
			WHERE kind = $1 AND key_id = $2 AND channel_mac = $3 AND created_at > $6`,
			c.Channel.Kind, c.Channel.KeyID, c.Channel.MAC,
			c.CreatedAt.Add(-account.ResendAfter), c.CreatedAt.Add(-time.Hour), c.CreatedAt.Add(-24*time.Hour),
		).Scan(&justSent, &lastHour, &lastDay); err != nil {
			return err
		}
		if justSent > 0 || lastHour >= l.PerHour || lastDay >= l.PerDay {
			return account.ErrTooManyRequests
		}
		// Not locked, so simultaneous requests can pass it by a few. It is a cost ceiling.
		var total int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM app.sign_in_challenges WHERE created_at > $1 AND created_at <= $2`,
			c.CreatedAt.Add(-time.Hour), c.CreatedAt).Scan(&total); err != nil {
			return err
		}
		if total >= l.TotalPerHour {
			return account.ErrTooManyRequests
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO app.sign_in_challenges (id, kind, key_id, channel_mac, code_mac, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			c.ID, c.Channel.Kind, c.Channel.KeyID, c.Channel.MAC, c.CodeMAC, c.CreatedAt, c.ExpiresAt)
		return err
	}))
}

func (s *Accounts) Redeem(
	ctx context.Context, id account.ID, attempt func(*account.Challenge) error, g account.Grant,
) (account.Session, error) {
	if !validIDs(id) {
		return account.Session{}, account.ErrInvalidCode
	}
	out := g.Session
	var refused error
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		c := account.Challenge{ID: id}
		var closed *time.Time
		if err := tx.QueryRow(ctx, `
			SELECT kind, key_id, channel_mac, code_mac, created_at, expires_at, attempts, closed_at
			FROM app.sign_in_challenges WHERE id = $1 FOR UPDATE`, id,
		).Scan(&c.Channel.Kind, &c.Channel.KeyID, &c.Channel.MAC, &c.CodeMAC,
			&c.CreatedAt, &c.ExpiresAt, &c.Attempts, &closed); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return account.ErrInvalidCode
			}
			return err
		}
		c.ClosedAt = timeOrZero(closed)
		refused = attempt(&c)
		if _, err := tx.Exec(ctx, `
			UPDATE app.sign_in_challenges SET attempts = $2, code_mac = $3, closed_at = $4 WHERE id = $1`,
			id, c.Attempts, c.CodeMAC, nullTime(c.ClosedAt)); err != nil {
			return err
		}
		if refused != nil {
			return nil // commit the failed attempt
		}

		if err := lockChannel(ctx, tx, c.Channel); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			SELECT account_id::text FROM app.account_channels
			WHERE kind = $1 AND key_id = $2 AND channel_mac = $3`,
			c.Channel.Kind, c.Channel.KeyID, c.Channel.MAC).Scan(&out.AccountID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			out.AccountID = g.AccountID
			if _, err := tx.Exec(ctx, `INSERT INTO app.accounts (id, created_at) VALUES ($1, $2)`,
				out.AccountID, out.VerifiedAt); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO app.account_channels (kind, key_id, channel_mac, account_id, created_at)
				VALUES ($1, $2, $3, $4, $5)`,
				c.Channel.Kind, c.Channel.KeyID, c.Channel.MAC, out.AccountID, out.VerifiedAt); err != nil {
				return err
			}
		case err != nil:
			return err
		}
		out.Channel = c.Channel.Kind
		_, err = tx.Exec(ctx, `
			INSERT INTO app.sessions (id, token_hash, account_id, channel, verified_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			g.SessionID, g.TokenHash, out.AccountID, out.Channel, out.VerifiedAt, out.ExpiresAt)
		return err
	})
	if err != nil {
		return account.Session{}, redact("redeem", err)
	}
	if refused != nil {
		return account.Session{}, refused
	}
	return out, nil
}

func (s *Accounts) Session(ctx context.Context, hash []byte, now time.Time) (account.Session, error) {
	var out account.Session
	err := s.pool.QueryRow(ctx, `
		SELECT account_id::text, channel, verified_at, expires_at
		FROM app.sessions WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2`,
		hash, now).Scan(&out.AccountID, &out.Channel, &out.VerifiedAt, &out.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, account.ErrUnauthenticated
	}
	out.VerifiedAt, out.ExpiresAt = out.VerifiedAt.UTC(), out.ExpiresAt.UTC()
	return out, redact("session", err)
}

func (s *Accounts) Revoke(ctx context.Context, hash []byte, now time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE app.sessions SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2`, hash, now)
	if err != nil {
		return redact("revoke", err)
	}
	if tag.RowsAffected() == 0 {
		return account.ErrUnauthenticated
	}
	return nil
}
