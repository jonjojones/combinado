-- +goose Up
-- Who takes part, invitations, blocks and reports (D2, D3, D4).
-- PROVISIONAL: retention of invitations and reports is for counsel to set.

-- An account becomes a participant only by creating the agreement or by proving control of the
-- invited channel. A link is never moved to another account.
CREATE TABLE app.participant_accounts (
    participant_id uuid PRIMARY KEY,
    agreement_id   uuid NOT NULL,
    account_id     uuid NOT NULL REFERENCES app.accounts,
    linked_at      timestamptz NOT NULL,
    FOREIGN KEY (agreement_id, participant_id) REFERENCES app.participants (agreement_id, id),
    -- One person cannot be both sides of an agreement.
    UNIQUE (agreement_id, account_id)
);
CREATE INDEX participant_accounts_by_account ON app.participant_accounts (account_id, linked_at);
-- Deleting stays possible for account deletion, which counsel still has to shape.
CREATE TRIGGER append_only BEFORE UPDATE ON app.participant_accounts
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();

-- The token is stored only as a hash. The channel is keyed (D3); the sealed copy exists only to
-- send the invitee a code and is blanked when the invitation ends.
CREATE TABLE app.invitations (
    id             uuid PRIMARY KEY,
    agreement_id   uuid NOT NULL,
    participant_id uuid NOT NULL,
    token_hash     bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    kind           text NOT NULL CHECK (kind IN ('email', 'phone')),
    key_id         text NOT NULL,
    channel_mac    bytea NOT NULL CHECK (octet_length(channel_mac) = 32),
    channel_sealed bytea,
    channel_hint   text NOT NULL CHECK (char_length(channel_hint) <= 80),
    created_at     timestamptz NOT NULL,
    expires_at     timestamptz NOT NULL,
    revoked_at     timestamptz,
    FOREIGN KEY (agreement_id, participant_id) REFERENCES app.participants (agreement_id, id),
    CHECK (expires_at > created_at)
);
CREATE INDEX invitations_by_channel ON app.invitations (kind, key_id, channel_mac) WHERE revoked_at IS NULL;
CREATE INDEX invitations_by_participant ON app.invitations (participant_id, created_at);

-- A block stops invitations from one account to one channel. It promises nothing more (D3).
CREATE TABLE app.blocks (
    kind               text NOT NULL CHECK (kind IN ('email', 'phone')),
    key_id             text NOT NULL,
    channel_mac        bytea NOT NULL CHECK (octet_length(channel_mac) = 32),
    blocked_account_id uuid NOT NULL REFERENCES app.accounts,
    created_at         timestamptz NOT NULL,
    PRIMARY KEY (kind, key_id, channel_mac, blocked_account_id)
);

-- No free text and no reporter identity: a reason code is enough to start a review.
CREATE TABLE app.reports (
    id           uuid PRIMARY KEY,
    agreement_id uuid NOT NULL REFERENCES app.agreements,
    source       text NOT NULL CHECK (source IN ('creator', 'invitee', 'link_holder')),
    reason       text NOT NULL CHECK (reason IN ('spam', 'abuse', 'scam', 'other')),
    created_at   timestamptz NOT NULL,
    review_state text NOT NULL DEFAULT 'open' CHECK (review_state IN ('open', 'reviewed'))
);
CREATE INDEX reports_by_agreement ON app.reports (agreement_id, created_at);

-- +goose Down
DROP TABLE app.reports, app.blocks, app.invitations, app.participant_accounts;
