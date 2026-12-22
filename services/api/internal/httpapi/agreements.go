package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"agreements/api/internal/account"
	"agreements/api/internal/agreement"
	"agreements/api/internal/apigen"
	"agreements/api/internal/postgres"
)

// The texts a person affirms are versioned. Changing accept.adult or accept.method in
// packages/shared/strings/pt-BR.json needs a new version here.
const (
	AdultTextVersion    = "accept.adult/1"
	MethodClauseVersion = "accept.method/1"
)

// Terms can hold 2000 characters of up to 4 bytes each, plus JSON escaping.
const maxAgreementBody = 64 << 10

// Agreements turns on the agreement routes. Without it they answer 503.
func Agreements(store *postgres.Agreements, key agreement.Key) Option {
	return func(s *server) {
		s.agreements = store
		s.key = key
	}
}

// signedIn returns the caller's session, or answers the request itself.
func (s *server) signedIn(w http.ResponseWriter, r *http.Request) (account.Session, bool) {
	if s.agreements == nil {
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "Agreements are unavailable.")
		return account.Session{}, false
	}
	session, err := s.accounts.Session(r.Context(), bearer(r))
	if err != nil {
		s.authError(w, r, err)
		return account.Session{}, false
	}
	return session, true
}

// participant returns the caller's place in the agreement. A non-participant gets not_found.
func (s *server) participant(w http.ResponseWriter, r *http.Request, id string) (account.Session, postgres.Participation, bool) {
	session, ok := s.signedIn(w, r)
	if !ok {
		return session, postgres.Participation{}, false
	}
	p, err := s.agreements.Participation(r.Context(), agreement.ID(id), session.AccountID)
	if err != nil {
		s.agreementError(w, r, err)
		return session, p, false
	}
	return session, p, true
}

func (s *server) ListAgreements(w http.ResponseWriter, r *http.Request) {
	session, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	views, err := s.agreements.List(r.Context(), session.AccountID)
	if err != nil {
		s.agreementError(w, r, err)
		return
	}
	items := make([]apigen.AgreementSummary, 0, len(views))
	for _, v := range views {
		x := v.Summarize()
		items = append(items, apigen.AgreementSummary{
			Id:            string(x.ID),
			Role:          apigen.Role(x.Role),
			State:         apigen.AgreementState(x.State),
			ChangePending: x.ChangePending,
			NeedsResponse: x.NeedsResponse,
			Title:         x.Title,
			OtherName:     x.OtherName,
			UpdatedAt:     seconds(x.UpdatedAt),
		})
	}
	slices.SortStableFunc(items, func(a, b apigen.AgreementSummary) int { return b.UpdatedAt.Compare(a.UpdatedAt) })
	writeJSON(w, http.StatusOK, apigen.AgreementList{Items: items})
}

func (s *server) CreateAgreement(w http.ResponseWriter, r *http.Request) {
	session, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var body apigen.NewAgreement
	if !readJSONLimit(w, r, &body, maxAgreementBody) {
		return
	}
	template := ""
	if body.TemplateId != nil {
		template = *body.TemplateId
	}
	a, err := agreement.New(template, terms(body.Terms), time.Now())
	if err == nil {
		err = s.agreements.CreateFor(r.Context(), session.AccountID, a)
	}
	if err != nil {
		s.agreementError(w, r, err)
		return
	}
	creator := a.Snapshot().Participants[0]
	s.respond(w, r, http.StatusCreated, a.Snapshot().ID, postgres.Participation{Account: session.AccountID, Actor: creator.ID, Role: creator.Role})
}

func (s *server) GetAgreement(w http.ResponseWriter, r *http.Request, id apigen.AgreementId) {
	if _, p, ok := s.participant(w, r, id); ok {
		s.respond(w, r, http.StatusOK, agreement.ID(id), p)
	}
}

func (s *server) StartDraft(w http.ResponseWriter, r *http.Request, id apigen.AgreementId) {
	s.change(w, r, id, nil, func(a *agreement.Agreement, actor agreement.ID, now time.Time) error {
		_, err := a.StartChange(actor, now)
		return err
	})
}

func (s *server) EditDraft(w http.ResponseWriter, r *http.Request, id apigen.AgreementId, version apigen.VersionId) {
	var body apigen.Terms
	s.change(w, r, id, &body, func(a *agreement.Agreement, actor agreement.ID, now time.Time) error {
		return a.EditDraft(actor, agreement.ID(version), terms(body), now)
	})
}

func (s *server) AcceptVersion(w http.ResponseWriter, r *http.Request, id apigen.AgreementId, version apigen.VersionId) {
	var body apigen.Affirmation
	var session account.Session
	s.changeAs(w, r, id, &body, &session, func(a *agreement.Agreement, actor agreement.ID, now time.Time) error {
		return a.Accept(actor, agreement.ID(version), assent(body.AdultAffirmed, body.MethodAffirmed, session), now)
	})
}

func (s *server) DeclineVersion(w http.ResponseWriter, r *http.Request, id apigen.AgreementId, version apigen.VersionId) {
	s.change(w, r, id, nil, func(a *agreement.Agreement, actor agreement.ID, now time.Time) error {
		return a.Decline(actor, agreement.ID(version), now)
	})
}

func (s *server) WithdrawVersion(w http.ResponseWriter, r *http.Request, id apigen.AgreementId, version apigen.VersionId) {
	s.change(w, r, id, nil, func(a *agreement.Agreement, actor agreement.ID, now time.Time) error {
		return a.Withdraw(actor, agreement.ID(version), now)
	})
}

// SendVersion freezes the draft and records the sender's own acceptance in one step:
// proposing terms you do not accept yourself would only be noise for the other person.
func (s *server) SendVersion(w http.ResponseWriter, r *http.Request, id apigen.AgreementId, version apigen.VersionId) {
	session, p, ok := s.participant(w, r, id)
	if !ok {
		return
	}
	var body apigen.SendRequest
	if !readJSONLimit(w, r, &body, maxAgreementBody) {
		return
	}
	var invite postgres.NewInvitation
	token := ""
	if p.Role == agreement.RoleCreator && !p.InviteeJoined {
		if body.InviteeEmail != nil && *body.InviteeEmail != "" {
			invitee, err := s.accounts.Invite(*body.InviteeEmail)
			if err != nil {
				s.authError(w, r, err)
				return
			}
			invite.Invitee = invitee
		}
		token, invite.TokenHash = account.NewToken()
	}
	vid := agreement.ID(version)
	expires, err := s.agreements.Send(r.Context(), agreement.ID(id), p.Actor, vid, func(a *agreement.Agreement, now time.Time) error {
		if err := a.Send(p.Actor, vid, s.key, now); err != nil {
			return err
		}
		return a.Accept(p.Actor, vid, assent(body.AdultAffirmed, body.MethodAffirmed, session), now)
	}, invite)
	if err != nil {
		s.agreementError(w, r, err)
		return
	}
	view, ok := s.view(w, r, agreement.ID(id), p)
	if !ok {
		return
	}
	out := apigen.SentAgreement{Agreement: view}
	if !expires.IsZero() {
		out.Invitation = &apigen.Invitation{Token: token, ExpiresAt: seconds(expires)}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) RenewInvitation(w http.ResponseWriter, r *http.Request, id apigen.AgreementId) {
	_, p, ok := s.participant(w, r, id)
	if !ok {
		return
	}
	token, hash := account.NewToken()
	expires, err := s.agreements.RenewInvitation(r.Context(), agreement.ID(id), p.Actor, hash)
	if err != nil {
		s.agreementError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, apigen.Invitation{Token: token, ExpiresAt: seconds(expires)})
}

func (s *server) BlockCreator(w http.ResponseWriter, r *http.Request, id apigen.AgreementId) {
	s.block(w, r, id, true)
}

func (s *server) UnblockCreator(w http.ResponseWriter, r *http.Request, id apigen.AgreementId) {
	s.block(w, r, id, false)
}

func (s *server) block(w http.ResponseWriter, r *http.Request, id string, on bool) {
	session, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if err := s.agreements.SetBlock(r.Context(), agreement.ID(id), session.AccountID, on); err != nil {
		s.agreementError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) ReportAgreement(w http.ResponseWriter, r *http.Request, id apigen.AgreementId) {
	_, p, ok := s.participant(w, r, id)
	if !ok {
		return
	}
	s.report(w, r, agreement.ID(id), string(p.Role))
}

func (s *server) report(w http.ResponseWriter, r *http.Request, id agreement.ID, source string) {
	var body apigen.ReportRequest
	if !readJSON(w, r, &body) {
		return
	}
	switch body.Reason {
	case "spam", "abuse", "scam", "other":
	default:
		writeError(w, r, http.StatusBadRequest, "invalid_request", "The request is invalid.")
		return
	}
	if err := s.agreements.Report(r.Context(), id, source, string(body.Reason)); err != nil {
		s.agreementError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) GetInvitation(w http.ResponseWriter, r *http.Request, token apigen.InvitationToken) {
	info, ok := s.invitation(w, r, token)
	if !ok {
		return
	}
	notice := apigen.InvitationNotice{State: "closed", EmailHint: info.Hint}
	if info.Open {
		notice.State = "open"
	}
	// Someone who has proved the invited email may go straight to the agreement.
	if session, err := s.accounts.Session(r.Context(), bearer(r)); err == nil {
		if _, err := s.agreements.Participation(r.Context(), info.AgreementID, session.AccountID); err == nil {
			id := string(info.AgreementID)
			notice.AgreementId = &id
		}
	}
	writeJSON(w, http.StatusOK, notice)
}

func (s *server) CreateInvitationChallenge(w http.ResponseWriter, r *http.Request, token apigen.InvitationToken) {
	info, ok := s.invitation(w, r, token)
	if !ok {
		return
	}
	if !info.Open || info.Sealed == nil {
		writeError(w, r, http.StatusConflict, "invitation_closed", "This invitation has ended.")
		return
	}
	id, err := s.accounts.StartSealed(r.Context(), info.Sealed)
	if err != nil {
		s.authError(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, apigen.Challenge{
		ChallengeId:      string(id),
		ExpiresInSeconds: int(account.CodeTTL / time.Second),
		ResendInSeconds:  int(account.ResendAfter / time.Second),
	})
}

func (s *server) ReportInvitation(w http.ResponseWriter, r *http.Request, token apigen.InvitationToken) {
	if info, ok := s.invitation(w, r, token); ok {
		s.report(w, r, info.AgreementID, "link_holder")
	}
}

func (s *server) invitation(w http.ResponseWriter, r *http.Request, token string) (postgres.InvitationInfo, bool) {
	if s.agreements == nil {
		writeError(w, r, http.StatusServiceUnavailable, "unavailable", "Agreements are unavailable.")
		return postgres.InvitationInfo{}, false
	}
	info, err := s.agreements.Invitation(r.Context(), account.HashToken(token))
	if err != nil {
		s.agreementError(w, r, err)
		return info, false
	}
	return info, true
}

type command func(a *agreement.Agreement, actor agreement.ID, now time.Time) error

func (s *server) change(w http.ResponseWriter, r *http.Request, id string, body any, run command) {
	s.changeAs(w, r, id, body, nil, run)
}

// changeAs runs one command as the calling participant and answers with the new view.
func (s *server) changeAs(w http.ResponseWriter, r *http.Request, id string, body any, session *account.Session, run command) {
	me, p, ok := s.participant(w, r, id)
	if !ok {
		return
	}
	if session != nil {
		*session = me
	}
	if body != nil && !readJSONLimit(w, r, body, maxAgreementBody) {
		return
	}
	err := s.agreements.Update(r.Context(), agreement.ID(id), p.Actor, func(a *agreement.Agreement, now time.Time) error {
		return run(a, p.Actor, now)
	})
	if err != nil {
		s.agreementError(w, r, err)
		return
	}
	s.respond(w, r, http.StatusOK, agreement.ID(id), p)
}

func (s *server) respond(w http.ResponseWriter, r *http.Request, status int, id agreement.ID, p postgres.Participation) {
	if view, ok := s.view(w, r, id, p); ok {
		writeJSON(w, status, view)
	}
}

func (s *server) view(w http.ResponseWriter, r *http.Request, id agreement.ID, p postgres.Participation) (apigen.Agreement, bool) {
	// Read again, so the answer shows any change made by the other person meanwhile.
	if fresh, err := s.agreements.Participation(r.Context(), id, p.Account); err == nil {
		p = fresh
	}
	v, err := s.agreements.View(r.Context(), id, p.Actor)
	if err != nil {
		s.agreementError(w, r, err)
		return apigen.Agreement{}, false
	}
	return agreementBody(v, p), true
}

// assent takes the channel facts from the server's session, never from the request.
func assent(adult, method bool, session account.Session) agreement.Assent {
	return agreement.Assent{
		MethodAffirmed:      method,
		MethodClauseVersion: MethodClauseVersion,
		AdultAffirmed:       adult,
		AdultTextVersion:    AdultTextVersion,
		Channel:             session.Channel,
		ChannelVerifiedAt:   session.VerifiedAt,
	}
}

func terms(t apigen.Terms) agreement.Terms {
	return agreement.Terms{
		CreatorName: t.CreatorName,
		InviteeName: t.InviteeName,
		What:        t.What,
		DoneWhen:    t.DoneWhen,
		Due:         agreement.Due(t.Due),
		DueDate:     t.DueDate,
		AmountCents: t.AmountCents,
		Currency:    t.Currency,
	}
}

func agreementBody(v agreement.View, p postgres.Participation) apigen.Agreement {
	out := apigen.Agreement{
		Id:            string(v.ID),
		Role:          apigen.Role(v.Role),
		State:         apigen.AgreementState(v.State),
		ChangePending: v.ChangePending(),
		InviteeJoined: p.InviteeJoined,
		Blocked:       p.Blocked && v.Role == agreement.RoleInvitee,
		Versions:      []apigen.Version{},
		Events:        []apigen.Event{},
	}
	if v.TemplateID != "" {
		out.TemplateId = &v.TemplateID
	}
	for _, x := range v.Versions {
		item := apigen.Version{
			Id:               string(x.ID),
			Number:           x.Number,
			Author:           apigen.Role(x.Author),
			State:            apigen.VersionState(x.State),
			ContentAvailable: x.ContentAvailable,
			CreatedAt:        optionalTime(x.CreatedAt),
			SentAt:           optionalTime(x.SentAt),
			ExpiresAt:        optionalTime(x.ExpiresAt),
			AcceptedBy:       []apigen.Role{},
		}
		if x.BaseID != "" {
			base := string(x.BaseID)
			item.BaseId = &base
		}
		if x.ContentAvailable {
			t := x.Terms
			item.Terms = &apigen.Terms{
				CreatorName: t.CreatorName,
				InviteeName: t.InviteeName,
				What:        t.What,
				DoneWhen:    t.DoneWhen,
				Due:         string(t.Due),
				DueDate:     t.DueDate,
				AmountCents: t.AmountCents,
				Currency:    t.Currency,
			}
		}
		for _, role := range x.AcceptedBy {
			item.AcceptedBy = append(item.AcceptedBy, apigen.Role(role))
		}
		out.Versions = append(out.Versions, item)
	}
	for _, e := range v.Events {
		item := apigen.Event{Seq: e.Seq, Type: apigen.EventType(e.Type), VersionId: string(e.VersionID), At: seconds(e.At)}
		if e.Actor != "" {
			actor := apigen.Role(e.Actor)
			item.Actor = &actor
		}
		out.Events = append(out.Events, item)
	}
	return out
}

// Whole seconds: the Swift client's standard date decoder rejects fractions.
func seconds(t time.Time) time.Time { return t.UTC().Truncate(time.Second) }

func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	t = seconds(t)
	return &t
}

func (s *server) agreementError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *agreement.InvalidTermsError
	if errors.As(err, &invalid) {
		fields := make([]apigen.FieldProblem, len(invalid.Problems))
		for i, p := range invalid.Problems {
			fields[i] = apigen.FieldProblem{Field: p.Field, Problem: apigen.FieldProblemProblem(p.Problem)}
		}
		writeJSON(w, http.StatusBadRequest, apigen.Error{
			Code: "invalid_terms", Message: "Some terms need attention.", RequestId: requestID(r.Context()), Fields: &fields,
		})
		return
	}
	for _, c := range []struct {
		err     error
		status  int
		code    string
		message string
	}{
		{agreement.ErrNotFound, http.StatusNotFound, "not_found", "Resource not found."},
		{agreement.ErrNotDraft, http.StatusConflict, "not_draft", "Only a draft can change."},
		{agreement.ErrNotOpen, http.StatusConflict, "not_open", "This version is not waiting for a response."},
		{agreement.ErrClosed, http.StatusConflict, "closed", "This agreement has ended."},
		{agreement.ErrStaleDraft, http.StatusConflict, "stale_draft", "Something changed since this draft began."},
		{agreement.ErrNoChange, http.StatusConflict, "no_change", "The proposal changes nothing."},
		{agreement.ErrContentUnavailable, http.StatusConflict, "content_unavailable", "This content is unavailable."},
		{agreement.ErrNotAllowed, http.StatusForbidden, "not_allowed", "This action is not yours to take."},
		{agreement.ErrAdultRequired, http.StatusBadRequest, "adult_required", "Confirm that you are 18 or older."},
		{agreement.ErrMethodRequired, http.StatusBadRequest, "method_required", "Confirm how you accept."},
		{agreement.ErrChannelControlMissing, http.StatusUnauthorized, "unauthenticated", "Sign in to continue."},
		{agreement.ErrInvalidTemplate, http.StatusBadRequest, "invalid_request", "The request is invalid."},
		{agreement.ErrInvalidKey, http.StatusServiceUnavailable, "unavailable", "Sending is unavailable."},
		{postgres.ErrInviteeEmailRequired, http.StatusBadRequest, "invitee_email_required", "Say whom to invite."},
		{postgres.ErrInvitationRefused, http.StatusConflict, "invitation_refused", "This person cannot be invited."},
		{postgres.ErrTooManyReports, http.StatusTooManyRequests, "too_many_requests", "Too many requests."},
	} {
		if errors.Is(err, c.err) {
			writeError(w, r, c.status, c.code, c.message)
			return
		}
	}
	if errors.Is(err, context.Canceled) {
		return // the client went away
	}
	s.authError(w, r, err) // logs only the request ID
}
