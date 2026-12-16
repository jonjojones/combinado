-- +goose Up
-- Account access (D7). No email address, code or token is stored: only keyed values and hashes.
-- An account proves control of a channel, not who someone is.
-- PROVISIONAL: retention of challenges and ended sessions is for counsel to set.

CREATE TABLE app.accounts (
    id         uuid PRIMARY KEY,
    created_at timestamptz NOT NULL
);

CREATE TABLE app.account_channels (
    kind        text NOT NULL CHECK (kind IN ('email', 'phone')),
    key_id      text NOT NULL,
    channel_mac bytea NOT NULL CHECK (octet_length(channel_mac) = 32),
    account_id  uuid NOT NULL REFERENCES app.accounts,
    created_at  timestamptz NOT NULL,
    PRIMARY KEY (kind, key_id, channel_mac)
);
CREATE INDEX account_channels_by_account ON app.account_channels (account_id);

CREATE TABLE app.sign_in_challenges (
    id          uuid PRIMARY KEY,
    kind        text NOT NULL CHECK (kind IN ('email', 'phone')),
    key_id      text NOT NULL,
    channel_mac bytea NOT NULL CHECK (octet_length(channel_mac) = 32),
    code_mac    bytea CHECK (octet_length(code_mac) = 32),
    created_at  timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL,
    attempts    integer NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5),
    closed_at   timestamptz,
    CHECK (expires_at > created_at),
    CHECK ((code_mac IS NULL) = (closed_at IS NOT NULL))
);
CREATE INDEX sign_in_challenges_by_channel ON app.sign_in_challenges (kind, key_id, channel_mac, created_at);
CREATE INDEX sign_in_challenges_by_time ON app.sign_in_challenges (created_at);

CREATE TABLE app.sessions (
    id          uuid PRIMARY KEY,
    token_hash  bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    account_id  uuid NOT NULL REFERENCES app.accounts,
    channel     text NOT NULL CHECK (channel IN ('email', 'phone')),
    verified_at timestamptz NOT NULL,
    expires_at  timestamptz NOT NULL,
    revoked_at  timestamptz,
    CHECK (expires_at > verified_at)
);
CREATE INDEX sessions_by_account ON app.sessions (account_id);

-- +goose Down
DROP TABLE app.sessions, app.sign_in_challenges, app.account_channels, app.accounts;
