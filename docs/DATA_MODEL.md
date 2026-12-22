# Data model: what exists and what comes next

Read with [ARCHITECTURE.md](ARCHITECTURE.md). Stages are in the [implementation guide](IMPLEMENTATION_GUIDE.md).

The SQL below is a tested reference, not an applied migration. On 2026-12-22 it was applied in order on top of `00001`-`00004` on PostgreSQL 16.16 (the repository pins 18.7), and the rules marked **tested** were exercised. Turn each block into a goose migration only when its stage starts, add a `-- +goose Down` section, wrap functions in `StatementBegin`/`StatementEnd`, and take the next free number.

## Rules for every new table

1. Names, amounts and free text live only in tables that can be blanked. History tables hold IDs, codes and times (D6).
2. History tables are append-only through `app.refuse_change()`. Add UPDATE, DELETE and TRUNCATE guards, and add the table to `TestDeletionGuardsAreInstalled`.
3. `app.events` keeps its six columns. `TestSchemaHasNoDebtTypeOrEventTextColumns` checks that, so new history goes in new tables.
4. That test also refuses any column whose name contains `interest`, `penalty`, `accru`, `category`, `loan`, `user_type`, `cpf`, `birth` or `rate`. The match is on substrings, so `generated_at` and `on_time_rate` both fail. Use `kind`, `created_at` and `on_time_count`.
5. Store secrets as hashes and identifiers as keyed values with their `key_id`. Give each use its own HKDF label.
6. Store times in UTC. A due date is a calendar date.

## What exists today

| Table | Holds | Can change? |
|---|---|---|
| `agreements`, `participants` | IDs, template ID, role | Append-only |
| `versions` | State, number, digest, expiry, restriction | Guarded transitions; origin and sent fields frozen |
| `version_contents` | Names, what, done when, due, amount | Draft only, then erasure only |
| `acceptances` | Who accepted which exact version, how and when | Append-only |
| `events` | Type, actor, version, time | Append-only |
| `accounts`, `account_channels` | Account ID and keyed channels | Insert, delete |
| `sign_in_challenges`, `sessions` | Hashed codes and tokens | Yes |
| `participant_accounts` | Which account is which participant | Insert, delete |
| `invitations` | Hashed token, keyed and sealed email, hint | Revoked and blanked |
| `blocks`, `reports` | Keyed channel to account; reason code | Insert, delete; review state |

## Stage 3: account lifecycle

Closing an account keeps its row and its `participant_accounts` links. If the links were deleted, `invitee_joined` would turn false, and the creator could send a new invitation to someone who left.

```sql
ALTER TABLE app.accounts
    ADD COLUMN closed_at    timestamptz,
    ADD COLUMN suspended_at timestamptz;

ALTER TABLE app.reports
    ADD COLUMN reviewed_at timestamptz,
    ADD COLUMN outcome     text CHECK (outcome IN ('no_action', 'content_restricted', 'account_suspended')),
    ADD CONSTRAINT reports_review_complete
        CHECK ((review_state = 'reviewed') = (reviewed_at IS NOT NULL AND outcome IS NOT NULL));

-- Work to do after a commit. Rows carry IDs only, never an address or any terms.
CREATE TABLE app.outbox (
    id           uuid PRIMARY KEY,
    kind         text NOT NULL CHECK (kind ~ '^[a-z_]{1,40}$'),
    subject_id   uuid NOT NULL,
    dedupe_key   text NOT NULL,
    created_at   timestamptz NOT NULL,
    run_after    timestamptz NOT NULL,
    attempts     integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    locked_until timestamptz,
    done_at      timestamptz,
    failed_at    timestamptz,
    UNIQUE (kind, dedupe_key),
    CHECK (num_nonnulls(done_at, failed_at) <= 1)
);
CREATE INDEX outbox_ready ON app.outbox (run_after) WHERE done_at IS NULL AND failed_at IS NULL;
```

A worker claims rows with `FOR UPDATE SKIP LOCKED`, sets `locked_until`, runs the job, then sets `done_at`. After 8 attempts it sets `failed_at`, which is the dead-letter state.

## Stage 4: items, marks and completion

Items are part of the accepted terms, so they are stored with them. What happened to an item is history, so it goes in `marks`.

```sql
ALTER TABLE app.version_contents
    ADD COLUMN items jsonb NOT NULL DEFAULT '[]'
        CHECK (CASE WHEN jsonb_typeof(items) = 'array' THEN jsonb_array_length(items) <= 24 ELSE false END),
    ADD CONSTRAINT version_contents_items_erased CHECK (erased_at IS NULL OR items = '[]'::jsonb);

-- What each person says happened. No text, no amounts.
CREATE TABLE app.marks (
    agreement_id uuid NOT NULL,
    seq          integer NOT NULL CHECK (seq > 0),
    version_id   uuid NOT NULL,
    subject      text NOT NULL CHECK (subject IN ('item', 'completion', 'cancellation')),
    item_key     uuid,
    step         text NOT NULL CHECK (step IN ('reported', 'confirmed', 'contested', 'retracted')),
    actor_id     uuid NOT NULL,
    at           timestamptz NOT NULL,
    PRIMARY KEY (agreement_id, seq),
    FOREIGN KEY (agreement_id, version_id) REFERENCES app.versions (agreement_id, id),
    FOREIGN KEY (agreement_id, actor_id) REFERENCES app.participants (agreement_id, id),
    CHECK ((subject = 'item') = (item_key IS NOT NULL))
);
CREATE INDEX marks_by_item ON app.marks (agreement_id, subject, item_key, seq DESC);

CREATE FUNCTION app.guard_mark() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    last app.marks;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM app.versions WHERE id = NEW.version_id AND state = 'active') THEN
        RAISE EXCEPTION 'marks need the active version' USING ERRCODE = 'AG005';
    END IF;
    IF EXISTS (SELECT 1 FROM app.marks WHERE agreement_id = NEW.agreement_id
               AND subject IN ('completion', 'cancellation') AND step = 'confirmed') THEN
        RAISE EXCEPTION 'agreement has ended' USING ERRCODE = 'AG005';
    END IF;
    SELECT * INTO last FROM app.marks
    WHERE agreement_id = NEW.agreement_id AND subject = NEW.subject
      AND item_key IS NOT DISTINCT FROM NEW.item_key
    ORDER BY seq DESC LIMIT 1;

    IF NEW.step = 'reported' THEN
        IF last.step IN ('reported', 'confirmed') THEN
            RAISE EXCEPTION 'already reported' USING ERRCODE = 'AG005';
        END IF;
    ELSIF last.step IS DISTINCT FROM 'reported' THEN
        RAISE EXCEPTION 'nothing to answer' USING ERRCODE = 'AG005';
    ELSIF (last.actor_id = NEW.actor_id) <> (NEW.step = 'retracted') THEN
        RAISE EXCEPTION 'wrong person' USING ERRCODE = 'AG005';
    END IF;
    RETURN NEW;
END
$$;

CREATE TRIGGER guard BEFORE INSERT ON app.marks
    FOR EACH ROW EXECUTE FUNCTION app.guard_mark();
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON app.marks
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.marks
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();

CREATE TABLE app.reminder_settings (
    agreement_id   uuid NOT NULL,
    participant_id uuid NOT NULL,
    enabled        boolean NOT NULL DEFAULT false,
    updated_at     timestamptz NOT NULL,
    PRIMARY KEY (agreement_id, participant_id),
    FOREIGN KEY (agreement_id, participant_id) REFERENCES app.participants (agreement_id, id)
);
```

**Tested:** only the other person can confirm or contest; only the reporter can retract; a confirmed item takes no more marks; nothing follows a confirmed completion; marks cannot be changed or deleted; items freeze on sending and must be blank after erasure.

One item inside `items`:

```json
{ "key": "0b8f…", "kind": "payment", "text": "Entrada", "responsible": "invitee",
  "due_date": "2027-01-15", "amount_cents": 15000 }
```

## Stage 4, last slice: evidence

```sql
CREATE TABLE app.evidence (
    id           uuid PRIMARY KEY,
    agreement_id uuid NOT NULL,
    version_id   uuid NOT NULL,
    item_key     uuid,
    uploaded_by  uuid NOT NULL,
    object_key   text NOT NULL UNIQUE,
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png', 'application/pdf')),
    bytes        integer NOT NULL CHECK (bytes BETWEEN 1 AND 10485760),
    sha256       bytea NOT NULL CHECK (octet_length(sha256) = 32),
    state        text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'available', 'quarantined', 'removed')),
    created_at   timestamptz NOT NULL,
    removed_at   timestamptz,
    FOREIGN KEY (agreement_id, version_id) REFERENCES app.versions (agreement_id, id),
    FOREIGN KEY (agreement_id, uploaded_by) REFERENCES app.participants (agreement_id, id),
    CHECK ((state = 'removed') = (removed_at IS NOT NULL))
);
CREATE INDEX evidence_by_agreement ON app.evidence (agreement_id, created_at);
```

## Stage 7: Combinado ID

```sql
CREATE TABLE app.profiles (
    account_id   uuid PRIMARY KEY REFERENCES app.accounts,
    handle       text UNIQUE CHECK (handle ~ '^[a-z0-9]([a-z0-9._]{1,28})[a-z0-9]$'),
    display_name text NOT NULL DEFAULT '' CHECK (char_length(display_name) <= 80),
    visibility   text NOT NULL DEFAULT 'private' CHECK (visibility IN ('private', 'public')),
    updated_at   timestamptz NOT NULL
);

-- A released handle is never given to someone else. Kept keyed, because it can be a name.
CREATE TABLE app.retired_handles (
    key_id     text NOT NULL,
    handle_mac bytea NOT NULL CHECK (octet_length(handle_mac) = 32),
    retired_at timestamptz NOT NULL,
    PRIMARY KEY (key_id, handle_mac)
);

-- The provider's answer only. No document, number, image or date of birth.
CREATE TABLE app.identity_checks (
    id           uuid PRIMARY KEY,
    account_id   uuid NOT NULL REFERENCES app.accounts,
    level        text NOT NULL CHECK (level IN ('A2', 'A3')),
    provider     text NOT NULL,
    provider_ref text NOT NULL,
    method       text NOT NULL,
    status       text NOT NULL CHECK (status IN ('pending', 'passed', 'failed', 'revoked')),
    created_at   timestamptz NOT NULL,
    passed_at    timestamptz,
    expires_at   timestamptz,
    revoked_at   timestamptz,
    UNIQUE (provider, provider_ref),
    CHECK (status NOT IN ('passed', 'revoked') OR (passed_at IS NOT NULL AND expires_at IS NOT NULL AND expires_at > passed_at)),
    CHECK ((status = 'revoked') = (revoked_at IS NOT NULL))
);
CREATE INDEX identity_checks_by_account ON app.identity_checks (account_id, created_at DESC);

CREATE TABLE app.share_links (
    id         uuid PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES app.accounts,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    scopes     text[] NOT NULL CHECK (cardinality(scopes) > 0 AND scopes <@ ARRAY[
                   'display_name', 'handle', 'member_since', 'contact_confirmed', 'identity_checked',
                   'history.service', 'history.sale', 'history.purchase', 'history.return']),
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '90 days')
);
CREATE INDEX share_links_by_account ON app.share_links (account_id, created_at DESC);
```

**Tested:** unknown scopes, links longer than 90 days, duplicate handles and a passed check without an expiry are refused.

## Stage 8: Combinado Assets

An asset is the thing. A holding is one person's record of having it. Private details belong to the holding, so a transfer never hands the seller's notes to the buyer.

```sql
CREATE TABLE app.assets (
    id            uuid PRIMARY KEY,
    created_at    timestamptz NOT NULL,
    serial_key_id text,
    serial_mac    bytea CHECK (octet_length(serial_mac) = 32),
    -- The one active agreement that is transferring or lending this asset.
    reserved_by   uuid REFERENCES app.agreements,
    reserved_for  text CHECK (reserved_for IN ('transfer', 'lend')),
    frozen_at     timestamptz,
    CHECK ((serial_key_id IS NULL) = (serial_mac IS NULL)),
    CHECK ((reserved_by IS NULL) = (reserved_for IS NULL))
);
-- Not unique: two honest records can describe one object. A match is a signal for review, not a verdict.
CREATE INDEX assets_by_serial ON app.assets (serial_key_id, serial_mac) WHERE serial_mac IS NOT NULL;

CREATE TABLE app.holdings (
    id           uuid PRIMARY KEY,
    asset_id     uuid NOT NULL REFERENCES app.assets,
    account_id   uuid NOT NULL REFERENCES app.accounts,
    claim        text NOT NULL CHECK (claim IN ('self_declared', 'purchase_documented', 'received_by_agreement')),
    agreement_id uuid REFERENCES app.agreements,
    since        timestamptz NOT NULL,
    until        timestamptz CHECK (until >= since),
    archived_at  timestamptz,
    CHECK ((claim = 'received_by_agreement') = (agreement_id IS NOT NULL)),
    UNIQUE (asset_id, agreement_id)
);
CREATE UNIQUE INDEX holdings_one_current ON app.holdings (asset_id) WHERE until IS NULL;
CREATE INDEX holdings_by_account ON app.holdings (account_id, since DESC);

CREATE TABLE app.holding_contents (
    holding_id     uuid PRIMARY KEY REFERENCES app.holdings,
    name           text NOT NULL CHECK (char_length(name) <= 120),
    kind           text NOT NULL CHECK (kind IN ('', 'phone', 'electronics', 'tool', 'bicycle', 'other')),
    notes          text NOT NULL DEFAULT '' CHECK (char_length(notes) <= 1000),
    serial_hint    text NOT NULL DEFAULT '' CHECK (char_length(serial_hint) <= 8),
    acquired_on    date,
    warranty_until date,
    erased_at      timestamptz,
    CHECK (erased_at IS NULL OR (name = '' AND kind = '' AND notes = '' AND serial_hint = ''
                                 AND acquired_on IS NULL AND warranty_until IS NULL))
);

CREATE TABLE app.asset_events (
    asset_id     uuid NOT NULL REFERENCES app.assets,
    seq          integer NOT NULL CHECK (seq > 0),
    type         text NOT NULL CHECK (type IN ('registered', 'reserved', 'released', 'lent', 'returned',
                                               'transferred', 'archived', 'frozen', 'unfrozen')),
    agreement_id uuid REFERENCES app.agreements,
    at           timestamptz NOT NULL,
    PRIMARY KEY (asset_id, seq)
);
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON app.asset_events
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.asset_events
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();

-- The object both people accept: {"asset_id", "purpose", "name", "serial_hint"}.
ALTER TABLE app.version_contents
    ADD COLUMN asset jsonb CHECK (asset IS NULL OR jsonb_typeof(asset) = 'object'),
    ADD CONSTRAINT version_contents_asset_erased CHECK (erased_at IS NULL OR asset IS NULL);
```

**Tested:** a second current holding for one asset is refused, including when two transactions race, and one agreement cannot move the same asset twice.

## Stage 9: Combinado Score, factual history

Nothing is written here before the legal gate in [SCORING.md](SCORING.md) is met. The snapshot is a cache that can be deleted and rebuilt from marks.

```sql
CREATE TABLE app.history_optins (
    account_id   uuid NOT NULL REFERENCES app.accounts,
    context      text NOT NULL CHECK (context IN ('service', 'sale', 'purchase', 'return')),
    opted_in_at  timestamptz NOT NULL,
    text_version text NOT NULL CHECK (text_version <> ''),
    opted_out_at timestamptz CHECK (opted_out_at >= opted_in_at),
    PRIMARY KEY (account_id, context, opted_in_at)
);
CREATE UNIQUE INDEX history_optins_one_open ON app.history_optins (account_id, context) WHERE opted_out_at IS NULL;

CREATE TABLE app.history_snapshots (
    account_id         uuid NOT NULL REFERENCES app.accounts,
    context            text NOT NULL CHECK (context IN ('service', 'sale', 'purchase', 'return')),
    method_version     text NOT NULL,
    -- Agreements both people confirmed as completed, and with how many people.
    completed_count    integer NOT NULL CHECK (completed_count >= 0),
    people_count       integer NOT NULL CHECK (people_count BETWEEN 0 AND completed_count),
    -- Items with a due date, at most three per person, and with how many people.
    dated_count        integer NOT NULL CHECK (dated_count >= 0),
    dated_people_count integer NOT NULL CHECK (dated_people_count BETWEEN 0 AND dated_count),
    on_time_count      integer NOT NULL CHECK (on_time_count BETWEEN 0 AND dated_count),
    computed_at        timestamptz NOT NULL,
    PRIMARY KEY (account_id, context)
);
```

## Stage 10: credentials

```sql
CREATE TABLE app.issuer_keys (
    kid        text PRIMARY KEY,
    alg        text NOT NULL,
    public_jwk jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    retired_at timestamptz
);

-- The signed document goes to the holder and is not kept here.
CREATE TABLE app.credentials (
    id           uuid PRIMARY KEY,
    account_id   uuid NOT NULL REFERENCES app.accounts,
    type         text NOT NULL CHECK (type IN ('IdentityVerifiedCredential', 'AgreementCompletedCredential',
                     'ServiceDeliveredCredential', 'AssetRegistrationCredential', 'AssetTransferCredential',
                     'ProfessionalReferenceCredential')),
    source_id    uuid NOT NULL,
    kid          text NOT NULL REFERENCES app.issuer_keys,
    claim_digest bytea NOT NULL CHECK (octet_length(claim_digest) = 32),
    status_list  integer NOT NULL CHECK (status_list >= 0),
    status_index integer NOT NULL CHECK (status_index BETWEEN 0 AND 131071),
    issued_at    timestamptz NOT NULL,
    expires_at   timestamptz NOT NULL CHECK (expires_at > issued_at),
    revoked_at   timestamptz,
    UNIQUE (status_list, status_index)
);
CREATE UNIQUE INDEX credentials_one_live ON app.credentials (account_id, type, source_id) WHERE revoked_at IS NULL;
```

Pick `status_index` at random among the free ones. Sequential numbers would reveal when a credential was issued.

Stage 11 tables come from whichever OpenID Connect library is approved, so they are not designed here.

## Spec tables that are not built

| Spec table | Why not |
|---|---|
| `trust_edges` | Every edge already follows from `participant_accounts`, `marks` and `holdings`. A second copy could disagree with them, and a stored social graph is sensitive. Query the sources. Revisit only if a measured query is too slow |
| `asset_transfers` | A transfer is an agreement that names an asset. Completing it moves the holding in the same transaction |
| `reputation_events` | Marks are the source. The method is versioned and rebuilt from them |
| `payment_records` | A payment is an item with marks. Partial payments are separate items |
| `obligations` | They are `items` in the accepted terms |
| `consent_grants` | `share_links` and `history_optins` each record one purpose |
| `disputes` | A `contested` mark covers items. `reports` covers abuse. `assets.frozen_at` covers a contested asset |
| `audit_events` | `events`, `marks` and `asset_events`, plus access logs kept elsewhere (D9) |
