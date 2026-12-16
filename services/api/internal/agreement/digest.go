package agreement

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
)

const digestFormat = "agreement-version/1"

// Key is the secret for keyed digests (D6). It cannot be printed, marshaled or logged by accident.
type Key struct {
	id     string
	secret []byte
}

func NewKey(id string, secret []byte) (Key, error) {
	if id == "" || len(secret) < sha256.Size {
		return Key{}, ErrInvalidKey
	}
	return Key{id, append([]byte(nil), secret...)}, nil
}

func (k Key) String() string       { return "Key(" + k.id + ")" }
func (k Key) GoString() string     { return k.String() }
func (k Key) LogValue() slog.Value { return slog.StringValue(k.String()) }

// Digest detects accidental inconsistency. It does not prove identity, stop someone who
// holds the key, or make anything enforceable.
type Digest struct {
	KeyID string
	MAC   string
}

// canonicalVersion is frozen. A new field needs a new digestFormat.
type canonicalVersion struct {
	Format      string `json:"format"`
	Agreement   ID     `json:"agreement"`
	Version     ID     `json:"version"`
	Number      int    `json:"number"`
	Base        ID     `json:"base"`
	Author      ID     `json:"author"`
	CreatorName string `json:"creator_name"`
	InviteeName string `json:"invitee_name"`
	What        string `json:"what"`
	DoneWhen    string `json:"done_when"`
	Due         Due    `json:"due"`
	DueDate     string `json:"due_date"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

func digestOf(agreement ID, v Version, key Key) (Digest, error) {
	if key.id == "" || len(key.secret) < sha256.Size {
		return Digest{}, ErrInvalidKey
	}
	t := v.Terms
	body, err := json.Marshal(canonicalVersion{
		digestFormat, agreement, v.ID, v.Number, v.BaseID, v.AuthorID,
		t.CreatorName, t.InviteeName, t.What, t.DoneWhen, t.Due, t.DueDate, t.AmountCents, t.Currency,
	})
	if err != nil {
		return Digest{}, err
	}
	mac := hmac.New(sha256.New, key.secret)
	mac.Write(body)
	return Digest{key.id, hex.EncodeToString(mac.Sum(nil))}, nil
}

// VerifyDigest reports whether stored content still matches its digest.
// Erased content cannot be verified.
func VerifyDigest(agreement ID, v Version, key Key) bool {
	if !v.Erased.IsZero() || v.Digest.KeyID != key.id {
		return false
	}
	want, err := digestOf(agreement, v, key)
	return err == nil && hmac.Equal([]byte(want.MAC), []byte(v.Digest.MAC))
}
