-- +goose Up
-- Agreement core. PROVISIONAL until counsel answers the schema questions (docs/DECISIONS.md).
--
-- The API owns the rules. These constraints are a second line of defense for application-level
-- append-only history. They do not make the data tamper-proof: whoever owns the database can
-- remove them.

CREATE TABLE app.agreements (
    id          uuid PRIMARY KEY,
    template_id text CHECK (template_id ~ '^[a-z0-9_]{1,40}$'),
    created_at  timestamptz NOT NULL
);

CREATE TABLE app.participants (
    id                  uuid PRIMARY KEY,
    agreement_id        uuid NOT NULL REFERENCES app.agreements,
    role                text NOT NULL CHECK (role IN ('creator', 'invitee')),
    channel_supplied_by text NOT NULL CHECK (channel_supplied_by IN ('creator', 'invitee')),
    UNIQUE (agreement_id, id),
    UNIQUE (agreement_id, role)
);

CREATE TABLE app.versions (
    position      bigint GENERATED ALWAYS AS IDENTITY,
    id            uuid PRIMARY KEY,
    agreement_id  uuid NOT NULL REFERENCES app.agreements,
    number        integer NOT NULL CHECK (number >= 0),
    base_id       uuid,
    author_id     uuid NOT NULL,
    state         text NOT NULL CHECK (state IN ('draft', 'discarded', 'sent', 'active', 'declined',
                                                 'withdrawn', 'expired', 'superseded', 'replaced')),
    created_at    timestamptz NOT NULL,
    sent_at       timestamptz,
    expires_at    timestamptz,
    digest_key_id text,
    digest_mac    text,
    restricted_at timestamptz,
    UNIQUE (agreement_id, id),
    FOREIGN KEY (agreement_id, author_id) REFERENCES app.participants (agreement_id, id),
    FOREIGN KEY (agreement_id, base_id) REFERENCES app.versions (agreement_id, id),
    CHECK ((number = 0) = (state IN ('draft', 'discarded'))),
    CHECK (CASE WHEN number = 0
                THEN num_nonnulls(sent_at, expires_at, digest_key_id, digest_mac) = 0
                ELSE num_nulls(sent_at, expires_at, digest_key_id, digest_mac) = 0 END)
);
CREATE INDEX versions_by_agreement ON app.versions (agreement_id, position);
CREATE UNIQUE INDEX versions_one_number ON app.versions (agreement_id, number) WHERE number > 0;
CREATE UNIQUE INDEX versions_one_open   ON app.versions (agreement_id) WHERE state = 'sent';
CREATE UNIQUE INDEX versions_one_active ON app.versions (agreement_id) WHERE state = 'active';
CREATE UNIQUE INDEX versions_one_draft  ON app.versions (agreement_id, author_id) WHERE state = 'draft';

-- The only table with names, amounts or free text, so it can be erased (D6).
CREATE TABLE app.version_contents (
    version_id   uuid PRIMARY KEY REFERENCES app.versions,
    creator_name text NOT NULL CHECK (char_length(creator_name) <= 80),
    invitee_name text NOT NULL CHECK (char_length(invitee_name) <= 80),
    what         text NOT NULL CHECK (char_length(what) <= 2000),
    done_when    text NOT NULL CHECK (char_length(done_when) <= 500),
    due          text NOT NULL CHECK (due IN ('', 'date', 'no_date')),
    due_date     date CHECK (due_date IS NULL OR due = 'date'),
    amount_cents bigint NOT NULL CHECK (amount_cents BETWEEN 0 AND 100000000000),
    currency     text NOT NULL,
    erased_at    timestamptz,
    CHECK (currency = CASE WHEN amount_cents = 0 THEN '' ELSE 'BRL' END),
    CHECK (erased_at IS NULL OR (creator_name = '' AND invitee_name = '' AND what = '' AND done_when = ''
                                 AND due = '' AND due_date IS NULL AND amount_cents = 0 AND currency = ''))
);

-- Channel control is not identity. The code and the channel value are never stored here.
CREATE TABLE app.acceptances (
    position              bigint GENERATED ALWAYS AS IDENTITY,
    agreement_id          uuid NOT NULL,
    version_id            uuid NOT NULL,
    participant_id        uuid NOT NULL,
    accepted_at           timestamptz NOT NULL,
    method_clause_version text NOT NULL CHECK (method_clause_version <> ''),
    adult_affirmed        boolean NOT NULL CHECK (adult_affirmed),
    adult_text_version    text NOT NULL CHECK (adult_text_version <> ''),
    channel               text NOT NULL CHECK (channel IN ('email', 'phone')),
    channel_verified_at   timestamptz NOT NULL CHECK (channel_verified_at <= accepted_at),
    channel_supplied_by   text NOT NULL CHECK (channel_supplied_by IN ('creator', 'invitee')),
    digest_key_id         text NOT NULL,
    digest_mac            text NOT NULL,
    PRIMARY KEY (version_id, participant_id),
    FOREIGN KEY (agreement_id, version_id) REFERENCES app.versions (agreement_id, id),
    FOREIGN KEY (agreement_id, participant_id) REFERENCES app.participants (agreement_id, id)
);
CREATE INDEX acceptances_by_agreement ON app.acceptances (agreement_id, position);

-- No column can hold a name, channel, amount or free text.
CREATE TABLE app.events (
    agreement_id uuid NOT NULL REFERENCES app.agreements,
    seq          integer NOT NULL CHECK (seq > 0),
    type         text NOT NULL CHECK (type IN (
                     'agreement_created', 'draft_started', 'draft_discarded', 'version_sent',
                     'version_accepted', 'version_activated', 'version_declined', 'version_withdrawn',
                     'version_expired', 'version_superseded', 'version_replaced',
                     'content_restricted', 'content_erased')),
    actor_id     uuid,
    version_id   uuid NOT NULL,
    at           timestamptz NOT NULL,
    PRIMARY KEY (agreement_id, seq),
    FOREIGN KEY (agreement_id, actor_id) REFERENCES app.participants (agreement_id, id),
    FOREIGN KEY (agreement_id, version_id) REFERENCES app.versions (agreement_id, id)
);

-- +goose StatementBegin
CREATE FUNCTION app.refuse_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'append-only table' USING ERRCODE = 'AG001';
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION app.guard_version() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.state <> 'draft' THEN
            RAISE EXCEPTION 'versions start as drafts' USING ERRCODE = 'AG002';
        END IF;
        RETURN NEW;
    END IF;

    IF (NEW.id, NEW.agreement_id, NEW.position, NEW.author_id, NEW.created_at)
           IS DISTINCT FROM (OLD.id, OLD.agreement_id, OLD.position, OLD.author_id, OLD.created_at)
       OR NEW.base_id IS DISTINCT FROM OLD.base_id THEN
        RAISE EXCEPTION 'version origin is immutable' USING ERRCODE = 'AG003';
    END IF;

    IF OLD.number > 0 AND (NEW.number, NEW.sent_at, NEW.expires_at, NEW.digest_key_id, NEW.digest_mac)
           IS DISTINCT FROM (OLD.number, OLD.sent_at, OLD.expires_at, OLD.digest_key_id, OLD.digest_mac) THEN
        RAISE EXCEPTION 'sent version is immutable' USING ERRCODE = 'AG003';
    END IF;

    IF OLD.restricted_at IS NOT NULL AND NEW.restricted_at IS DISTINCT FROM OLD.restricted_at THEN
        RAISE EXCEPTION 'restriction is append-only' USING ERRCODE = 'AG003';
    END IF;

    IF NEW.state <> OLD.state THEN
        IF NOT ((OLD.state = 'draft' AND NEW.state IN ('sent', 'discarded'))
             OR (OLD.state = 'sent' AND NEW.state IN ('active', 'declined', 'withdrawn', 'expired', 'superseded'))
             OR (OLD.state = 'active' AND NEW.state = 'replaced')) THEN
            RAISE EXCEPTION 'invalid transition' USING ERRCODE = 'AG002';
        END IF;
        IF NEW.state = 'active' AND (SELECT count(*) FROM app.acceptances WHERE version_id = NEW.id) <> 2 THEN
            RAISE EXCEPTION 'activation needs both acceptances' USING ERRCODE = 'AG004';
        END IF;
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION app.guard_content() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF (SELECT state FROM app.versions WHERE id = NEW.version_id) IS DISTINCT FROM 'draft' THEN
            RAISE EXCEPTION 'content is written to drafts' USING ERRCODE = 'AG003';
        END IF;
        RETURN NEW;
    END IF;

    IF NEW.version_id <> OLD.version_id OR OLD.erased_at IS NOT NULL THEN
        RAISE EXCEPTION 'content is immutable' USING ERRCODE = 'AG003';
    END IF;
    -- After sending, the only possible change is erasure, which a check forces to be blank.
    IF NEW.erased_at IS NULL
       AND (SELECT state FROM app.versions WHERE id = NEW.version_id) IS DISTINCT FROM 'draft' THEN
        RAISE EXCEPTION 'sent content is immutable' USING ERRCODE = 'AG003';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION app.guard_acceptance() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM app.versions v
        JOIN app.version_contents c ON c.version_id = v.id
        WHERE v.id = NEW.version_id AND v.state = 'sent'
          AND v.restricted_at IS NULL AND c.erased_at IS NULL
          AND v.digest_key_id = NEW.digest_key_id AND v.digest_mac = NEW.digest_mac
    ) THEN
        RAISE EXCEPTION 'acceptance needs that exact open version' USING ERRCODE = 'AG004';
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER guard BEFORE INSERT OR UPDATE ON app.versions
    FOR EACH ROW EXECUTE FUNCTION app.guard_version();
CREATE TRIGGER guard BEFORE INSERT OR UPDATE ON app.version_contents
    FOR EACH ROW EXECUTE FUNCTION app.guard_content();
CREATE TRIGGER guard BEFORE INSERT ON app.acceptances
    FOR EACH ROW EXECUTE FUNCTION app.guard_acceptance();

CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON app.agreements
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON app.participants
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON app.acceptances
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER append_only BEFORE UPDATE OR DELETE ON app.events
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
-- Erasure blanks content; rows stay so the history keeps its shape.
CREATE TRIGGER no_delete BEFORE DELETE ON app.versions
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_delete BEFORE DELETE ON app.version_contents
    FOR EACH ROW EXECUTE FUNCTION app.refuse_change();

CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.agreements
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.participants
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.versions
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.version_contents
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.acceptances
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();
CREATE TRIGGER no_truncate BEFORE TRUNCATE ON app.events
    FOR EACH STATEMENT EXECUTE FUNCTION app.refuse_change();

-- +goose Down
DROP TABLE app.events, app.acceptances, app.version_contents, app.versions, app.participants, app.agreements;
DROP FUNCTION app.guard_acceptance();
DROP FUNCTION app.guard_content();
DROP FUNCTION app.guard_version();
DROP FUNCTION app.refuse_change();
