package agreement

import "time"

// Every command takes the server's time. A command that fails changes nothing,
// except that an offer whose time is up is recorded as expired.

// Settle records expiry. Silence can end an offer; it can never accept one.
func (a *Agreement) Settle(now time.Time) {
	now = serverTime(now)
	if v := a.withState(VersionSent); v != nil && !now.Before(v.ExpiresAt) {
		v.State = VersionExpired
		a.record(EventExpired, "", v.ID, v.ExpiresAt)
	}
}

// EditDraft replaces the author's own draft. Nothing that was sent can be edited.
func (a *Agreement) EditDraft(actor, version ID, terms Terms, now time.Time) error {
	v, err := a.visible(actor, version)
	if err != nil {
		return err
	}
	a.Settle(now)
	switch {
	case v.State != VersionDraft:
		return ErrNotDraft
	case a.closed():
		return ErrClosed
	case !v.contentAvailable():
		return ErrContentUnavailable
	}
	terms = terms.normalized()
	if err := terms.check(false); err != nil {
		return err
	}
	v.Terms = terms
	return nil
}

// StartChange gives the actor a private draft based on what is on the table now.
// An outdated draft is set aside, so nobody overwrites a version they have not seen.
func (a *Agreement) StartChange(actor ID, now time.Time) (ID, error) {
	if _, err := a.participant(actor); err != nil {
		return "", err
	}
	a.Settle(now)
	if a.closed() {
		return "", ErrClosed
	}
	var draft *Version
	for i := range a.s.Versions {
		if v := &a.s.Versions[i]; v.State == VersionDraft && v.AuthorID == actor {
			draft = v
		}
	}
	base := a.tip()
	if base == nil { // nothing sent yet: the first draft is the only draft
		if draft == nil {
			return "", ErrNotFound
		}
		return draft.ID, nil
	}
	if draft != nil && draft.BaseID == base.ID && draft.contentAvailable() {
		return draft.ID, nil
	}
	if !base.contentAvailable() {
		return "", ErrContentUnavailable
	}

	now = serverTime(now)
	next := Version{
		ID:        NewID(),
		BaseID:    base.ID,
		AuthorID:  actor,
		State:     VersionDraft,
		Terms:     base.Terms,
		CreatedAt: now,
	}
	if draft != nil {
		draft.State = VersionDiscarded
		a.record(EventDraftDiscarded, actor, draft.ID, now)
	}
	a.s.Versions = append(a.s.Versions, next) // invalidates base and draft
	a.record(EventDraftStarted, actor, next.ID, now)
	return next.ID, nil
}

// Send freezes a draft and opens it for acceptance. Sending is not accepting.
func (a *Agreement) Send(actor, version ID, key Key, now time.Time) error {
	v, err := a.visible(actor, version)
	if err != nil {
		return err
	}
	a.Settle(now)
	switch {
	case v.State != VersionDraft:
		return ErrNotDraft
	case a.closed():
		return ErrClosed
	case !v.contentAvailable():
		return ErrContentUnavailable
	}
	if err := v.Terms.check(true); err != nil {
		return err
	}
	base := a.tip()
	if base == nil && v.BaseID != "" || base != nil && base.ID != v.BaseID {
		return ErrStaleDraft
	}
	if base != nil && base.contentAvailable() && base.Terms == v.Terms {
		return ErrNoChange
	}

	number := 1
	for _, other := range a.s.Versions {
		number = max(number, other.Number+1)
	}
	frozen := *v
	frozen.Number = number
	digest, err := digestOf(a.s.ID, frozen, key)
	if err != nil {
		return err
	}

	now = serverTime(now)
	if open := a.withState(VersionSent); open != nil {
		open.State = VersionSuperseded
		a.record(EventSuperseded, actor, open.ID, now)
	}
	v.Number, v.Digest = number, digest
	v.State, v.SentAt, v.ExpiresAt = VersionSent, now, now.Add(OfferTTL)
	a.record(EventSent, actor, v.ID, now)
	return nil
}

// Assent is what a person affirmed, plus the channel check the server performed.
// Callers must fill the channel fields from the server's own record, never from a request.
type Assent struct {
	MethodAffirmed      bool
	MethodClauseVersion string
	AdultAffirmed       bool
	AdultTextVersion    string
	Channel             ChannelKind
	ChannelVerifiedAt   time.Time
}

// Accept records one person's explicit acceptance of one exact version.
// The version becomes active only when both have accepted it.
func (a *Agreement) Accept(actor, version ID, assent Assent, now time.Time) error {
	v, err := a.visible(actor, version)
	if err != nil {
		return err
	}
	who, err := a.participant(actor)
	if err != nil {
		return err
	}
	a.Settle(now)
	// A retry after a lost response must neither fail nor record twice.
	if (v.State == VersionSent || v.State == VersionActive) && a.hasAccepted(v.ID, actor) {
		return nil
	}
	now = serverTime(now)
	switch {
	case v.State != VersionSent:
		return ErrNotOpen
	case !v.contentAvailable():
		return ErrContentUnavailable
	case !assent.AdultAffirmed || assent.AdultTextVersion == "":
		return ErrAdultRequired
	case !assent.MethodAffirmed || assent.MethodClauseVersion == "":
		return ErrMethodRequired
	case assent.Channel != ChannelEmail && assent.Channel != ChannelPhone,
		assent.ChannelVerifiedAt.IsZero(),
		serverTime(assent.ChannelVerifiedAt).After(now):
		return ErrChannelControlMissing
	}

	a.s.Acceptances = append(a.s.Acceptances, Acceptance{
		VersionID:           v.ID,
		ParticipantID:       actor,
		At:                  now,
		MethodClauseVersion: assent.MethodClauseVersion,
		AdultAffirmed:       true,
		AdultTextVersion:    assent.AdultTextVersion,
		Channel:             assent.Channel,
		ChannelVerifiedAt:   serverTime(assent.ChannelVerifiedAt),
		ChannelSuppliedBy:   who.ChannelSuppliedBy,
		Digest:              v.Digest,
	})
	a.record(EventAccepted, actor, v.ID, now)

	for _, p := range a.s.Participants {
		if !a.hasAccepted(v.ID, p.ID) {
			return nil
		}
	}
	if previous := a.withState(VersionActive); previous != nil {
		previous.State = VersionReplaced
		a.record(EventReplaced, actor, previous.ID, now)
	}
	v.State = VersionActive
	a.record(EventActivated, actor, v.ID, now)
	return nil
}

// Decline is for the person who received the offer. It never needs a reason.
func (a *Agreement) Decline(actor, version ID, now time.Time) error {
	return a.closeOffer(actor, version, now, false)
}

// Withdraw is for the person who made the offer.
func (a *Agreement) Withdraw(actor, version ID, now time.Time) error {
	return a.closeOffer(actor, version, now, true)
}

func (a *Agreement) closeOffer(actor, version ID, now time.Time, byAuthor bool) error {
	v, err := a.visible(actor, version)
	if err != nil {
		return err
	}
	a.Settle(now)
	if v.State != VersionSent {
		return ErrNotOpen
	}
	if (v.AuthorID == actor) != byAuthor {
		return ErrNotAllowed
	}
	state, event := VersionDeclined, EventDeclined
	if byAuthor {
		state, event = VersionWithdrawn, EventWithdrawn
	}
	v.State = state
	a.record(event, actor, v.ID, serverTime(now))
	return nil
}

// Restrict hides content after a review. It is a system action, not a participant's.
func (a *Agreement) Restrict(version ID, now time.Time) error {
	for i := range a.s.Versions {
		if v := &a.s.Versions[i]; v.ID == version {
			if v.Restricted.IsZero() {
				v.Restricted = serverTime(now)
				a.record(EventRestricted, "", v.ID, v.Restricted)
			}
			return nil
		}
	}
	return ErrNotFound
}

// Erase removes content and keeps the history. It is a system action for retention and deletion.
func (a *Agreement) Erase(version ID, now time.Time) error {
	for i := range a.s.Versions {
		if v := &a.s.Versions[i]; v.ID == version {
			if v.Erased.IsZero() {
				v.Terms, v.Erased = Terms{}, serverTime(now)
				a.record(EventErased, "", v.ID, v.Erased)
			}
			return nil
		}
	}
	return ErrNotFound
}
