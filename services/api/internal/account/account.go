// Package account gives access by proving control of a channel (decision D7).
//
// Control of an email address is not proof of who someone is and must never be presented
// as that. The address and the code are never stored or logged: storage gets keyed values.
package account

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"regexp"
	"strings"
	"time"

	"agreements/api/internal/agreement"
)

const (
	CodeTTL        = 10 * time.Minute
	ResendAfter    = 30 * time.Second
	SessionTTL     = 30 * 24 * time.Hour
	MaxAttempts    = 5
	codeLength     = 6
	maxEmailLength = 254
	tokenBytes     = 32
)

var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidCode     = errors.New("invalid or expired code")
	ErrTooManyRequests = errors.New("too many requests")
	ErrUnavailable     = errors.New("sign-in is unavailable")
	ErrUnauthenticated = errors.New("not signed in")
	ErrInvalidKey      = errors.New("invalid auth key")
)

type ID = agreement.ID

// Email hides itself from formatting, JSON and logs. Only a provider should call Reveal.
type Email struct{ address string }

func (e Email) Reveal() string       { return e.address }
func (e Email) String() string       { return "Email(redacted)" }
func (e Email) GoString() string     { return e.String() }
func (e Email) LogValue() slog.Value { return slog.StringValue(e.String()) }

var emailFormat = regexp.MustCompile(
	`^[a-z0-9_%+'-]+(\.[a-z0-9_%+'-]+)*@([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// ParseEmail accepts ASCII only, so look-alike letters cannot reach another person's account.
// Dots and plus tags are kept: whether they matter is up to each mail provider.
func ParseEmail(raw string) (Email, error) {
	s := strings.TrimSpace(raw)
	if len(s) > maxEmailLength {
		return Email{}, ErrInvalidEmail
	}
	for i := range len(s) {
		if s[i] > 127 { // checked before lowering, which maps some non-ASCII to ASCII
			return Email{}, ErrInvalidEmail
		}
	}
	s = strings.ToLower(s)
	if local, _, _ := strings.Cut(s, "@"); len(local) > 64 || !emailFormat.MatchString(s) {
		return Email{}, ErrInvalidEmail
	}
	return Email{s}, nil
}

// Provider is the replaceable adapter. Each real vendor needs separate approval (D7).
// Implementations must never log the address or the code.
type Provider interface {
	// Accepts says whether this provider may be used for the address. If not, nothing is stored.
	Accepts(to Email) bool
	NewCode() (string, error)
	Send(ctx context.Context, to Email, code string) error
}

// RandomCode is the code every real provider should use.
func RandomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", codeLength, n), nil
}

// ChannelRef identifies a channel without revealing it (D3).
type ChannelRef struct {
	Kind  agreement.ChannelKind
	KeyID string
	MAC   []byte
}

type Challenge struct {
	ID        ID
	Channel   ChannelRef
	CodeMAC   []byte // cleared once the challenge is closed
	CreatedAt time.Time
	ExpiresAt time.Time
	Attempts  int
	ClosedAt  time.Time
}

type Session struct {
	AccountID  ID
	Channel    agreement.ChannelKind
	VerifiedAt time.Time
	ExpiresAt  time.Time
}

// Grant is what a correct code earns. AccountID is used only if the channel has no account.
type Grant struct {
	SessionID ID
	AccountID ID
	TokenHash []byte
	Session   Session
}

// Limits apply per channel and in total. Limits per IP address belong to the hosting edge,
// the only place that sees the real address of someone using the web client (D9).
type Limits struct {
	PerHour      int
	PerDay       int
	TotalPerHour int
}

func DefaultLimits() Limits { return Limits{PerHour: 5, PerDay: 10, TotalPerHour: 1000} }

type Store interface {
	// AddChallenge enforces the limits atomically for each channel.
	AddChallenge(ctx context.Context, c Challenge, l Limits) error
	// Redeem runs attempt on the locked challenge and stores what it changed, even on refusal.
	Redeem(ctx context.Context, id ID, attempt func(*Challenge) error, g Grant) (Session, error)
	Session(ctx context.Context, tokenHash []byte, now time.Time) (Session, error)
	Revoke(ctx context.Context, tokenHash []byte, now time.Time) error
}

type Service struct {
	store      Store
	provider   Provider
	keyID      string
	channelKey []byte
	codeKey    []byte
	sealKey    []byte

	Limits Limits
	Now    func() time.Time
}

// NewService with a nil provider still checks and revokes sessions, but starts none.
func NewService(store Store, provider Provider, keyID string, secret []byte) (*Service, error) {
	s := &Service{store: store, provider: provider, keyID: keyID, Limits: DefaultLimits(), Now: time.Now}
	if provider == nil {
		return s, nil
	}
	if keyID == "" || len(secret) < sha256.Size {
		return nil, ErrInvalidKey
	}
	var err error
	if s.channelKey, err = hkdf.Key(sha256.New, secret, nil, "channel-id/1", sha256.Size); err != nil {
		return nil, err
	}
	if s.codeKey, err = hkdf.Key(sha256.New, secret, nil, "sign-in-code/1", sha256.Size); err != nil {
		return nil, err
	}
	if s.sealKey, err = hkdf.Key(sha256.New, secret, nil, "invited-channel/1", sha256.Size); err != nil {
		return nil, err
	}
	return s, nil
}

// Available says whether codes can be sent at all.
func (s *Service) Available() bool { return s.provider != nil }

// Invitee is an invited email in the forms the server keeps: keyed for matching and blocks (D3),
// sealed for sending a code, and masked for the link holder to recognize.
type Invitee struct {
	Channel ChannelRef
	Sealed  []byte
	Hint    string
}

// Invite prepares an email that the creator typed. Only a usable address is accepted.
func (s *Service) Invite(rawEmail string) (Invitee, error) {
	if s.provider == nil {
		return Invitee{}, ErrUnavailable
	}
	email, err := ParseEmail(rawEmail)
	if err != nil || !s.provider.Accepts(email) {
		return Invitee{}, ErrInvalidEmail
	}
	block, err := aes.NewCipher(s.sealKey)
	if err != nil {
		return Invitee{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return Invitee{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce) // crypto/rand.Read never returns an error
	return Invitee{
		Channel: s.emailChannel(email),
		Sealed:  gcm.Seal(nonce, nonce, []byte(email.address), []byte(s.keyID)),
		Hint:    hint(email),
	}, nil
}

// StartSealed sends a code to an invited email. The caller never learns the address.
func (s *Service) StartSealed(ctx context.Context, sealed []byte) (ID, error) {
	if s.provider == nil {
		return "", ErrUnavailable
	}
	block, err := aes.NewCipher(s.sealKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(sealed) < gcm.NonceSize() {
		return "", ErrUnavailable
	}
	plain, err := gcm.Open(nil, sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():], []byte(s.keyID))
	if err != nil {
		return "", ErrUnavailable // sealed under another key
	}
	email, err := ParseEmail(string(plain))
	if err != nil || !s.provider.Accepts(email) {
		return "", ErrUnavailable
	}
	return s.start(ctx, email)
}

// hint shows the first character and the domain: enough to know which inbox to check.
func hint(e Email) string {
	local, domain, _ := strings.Cut(e.address, "@")
	if len(domain) > 60 {
		domain = "…" + domain[len(domain)-59:]
	}
	return local[:1] + "•••@" + domain
}

func (s *Service) emailChannel(e Email) ChannelRef {
	return ChannelRef{
		Kind:  agreement.ChannelEmail,
		KeyID: s.keyID,
		MAC:   mac(s.channelKey, string(agreement.ChannelEmail), e.address),
	}
}

// NewToken returns a 256-bit bearer secret and the hash that is stored in its place.
func NewToken() (token string, hash []byte) {
	raw := make([]byte, tokenBytes)
	_, _ = rand.Read(raw) // crypto/rand.Read never returns an error
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token)
}

// HashToken hashes a token received from a client, or returns nil if it cannot be one.
func HashToken(token string) []byte {
	if !isToken(token) {
		return nil
	}
	return hashToken(token)
}

// Start sends a code. It never looks up accounts, so it cannot reveal whether one exists.
func (s *Service) Start(ctx context.Context, rawEmail string) (ID, error) {
	if s.provider == nil {
		return "", ErrUnavailable
	}
	email, err := ParseEmail(rawEmail)
	if err != nil {
		return "", err
	}
	if !s.provider.Accepts(email) {
		return "", ErrInvalidEmail
	}
	return s.start(ctx, email)
}

func (s *Service) start(ctx context.Context, email Email) (ID, error) {
	code, err := s.provider.NewCode()
	if err != nil || !isCode(code) {
		return "", ErrUnavailable
	}
	id, now := agreement.NewID(), s.now()
	challenge := Challenge{
		ID:        id,
		Channel:   s.emailChannel(email),
		CodeMAC:   mac(s.codeKey, string(id), code),
		CreatedAt: now,
		ExpiresAt: now.Add(CodeTTL),
	}
	if err := s.store.AddChallenge(ctx, challenge, s.Limits); err != nil {
		return "", err
	}
	if err := s.provider.Send(ctx, email, code); err != nil {
		return "", ErrUnavailable // a provider's error can quote the address
	}
	return id, nil
}

// Finish exchanges a code for a session. Every refusal looks the same.
func (s *Service) Finish(ctx context.Context, id ID, code string) (token string, _ Session, _ error) {
	if s.provider == nil {
		return "", Session{}, ErrUnavailable
	}
	token, hash := NewToken()
	now := s.now()
	grant := Grant{
		SessionID: agreement.NewID(),
		AccountID: agreement.NewID(),
		TokenHash: hash,
		Session:   Session{Channel: agreement.ChannelEmail, VerifiedAt: now, ExpiresAt: now.Add(SessionTTL)},
	}
	code = strings.TrimSpace(code)
	attempt := func(c *Challenge) error {
		if !c.ClosedAt.IsZero() {
			return ErrInvalidCode
		}
		if !now.Before(c.ExpiresAt) {
			c.ClosedAt, c.CodeMAC = now, nil
			return ErrInvalidCode
		}
		c.Attempts++
		if hmac.Equal(c.CodeMAC, mac(s.codeKey, string(id), code)) {
			c.ClosedAt, c.CodeMAC = now, nil
			return nil
		}
		if c.Attempts >= MaxAttempts {
			c.ClosedAt, c.CodeMAC = now, nil
		}
		return ErrInvalidCode
	}
	session, err := s.store.Redeem(ctx, id, attempt, grant)
	if err != nil {
		return "", Session{}, err
	}
	return token, session, nil
}

func (s *Service) Session(ctx context.Context, token string) (Session, error) {
	if !isToken(token) {
		return Session{}, ErrUnauthenticated
	}
	return s.store.Session(ctx, hashToken(token), s.now())
}

func (s *Service) SignOut(ctx context.Context, token string) error {
	if !isToken(token) {
		return ErrUnauthenticated
	}
	return s.store.Revoke(ctx, hashToken(token), s.now())
}

func (s *Service) now() time.Time { return s.Now().UTC().Truncate(time.Microsecond) }

func mac(key []byte, parts ...string) []byte {
	h := hmac.New(sha256.New, key)
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return h.Sum(nil)
}

// A token is 256 random bits, so a plain hash is enough to make a stolen table useless.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func isToken(token string) bool {
	return len(token) == base64.RawURLEncoding.EncodedLen(tokenBytes)
}

func isCode(code string) bool {
	if len(code) != codeLength {
		return false
	}
	for i := range len(code) {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}
