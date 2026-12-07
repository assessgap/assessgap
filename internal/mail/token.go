package mail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

// Purposes a link token is signed for: a confirm token can't unsubscribe,
// and the other way round.
const (
	PurposeConfirm = "confirm"
	PurposeUnsub   = "unsubscribe"
)

// ErrToken is a link token that isn't one of ours: malformed, for another
// purpose, or signed with another secret.
var ErrToken = errors.New("invalid link token")

// MinSecret is the shortest signing secret accepted, in bytes.
const MinSecret = 32

// Keys signs and checks the tokens in email links, and derives the other
// keyed values, from the server's secret (ASSESSGAP_MAIL_SECRET).
type Keys struct{ secret []byte }

// NewKeys checks the secret's length.
func NewKeys(secret string) (Keys, error) {
	if len(secret) < MinSecret {
		return Keys{}, errors.New("the mail signing secret must be at least 32 bytes")
	}
	return Keys{secret: []byte(secret)}, nil
}

func (k Keys) mac(parts ...string) []byte {
	m := hmac.New(sha256.New, k.secret)
	m.Write([]byte(strings.Join(parts, "\x00")))
	return m.Sum(nil)
}

// Token is a link's token for a nonce (16 bytes, hex): the nonce and the
// first 16 bytes of its HMAC, base64url, 43 characters. It holds no address,
// PIN, township or row id.
func (k Keys) Token(purpose, nonce string) string {
	n, err := hex.DecodeString(nonce)
	if err != nil || len(n) != 16 {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(append(n, k.mac(purpose, nonce)[:16]...))
}

// Nonce checks a token for purpose and returns its nonce.
func (k Keys) Nonce(purpose, token string) (string, error) {
	b, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(b) != 32 {
		return "", ErrToken
	}
	nonce := hex.EncodeToString(b[:16])
	if !hmac.Equal(b[16:], k.mac(purpose, nonce)[:16]) {
		return "", ErrToken
	}
	return nonce, nil
}

// AddressKey is the address guard's key: an HMAC of the address with its
// plus tag dropped (and, for Gmail, its dots), so "ann+1@gmail.com" and
// "a.nn@gmail.com" count as the one inbox they reach.
func (k Keys) AddressKey(email string) string {
	local, domain, _ := strings.Cut(strings.ToLower(email), "@")
	local, _, _ = strings.Cut(local, "+")
	if domain == "gmail.com" || domain == "googlemail.com" {
		local, domain = strings.ReplaceAll(local, ".", ""), "gmail.com"
	}
	return hex.EncodeToString(k.mac("address", local+"@"+domain))
}

// Idem is a send's Resend Idempotency-Key: keyed, so Resend never sees a
// nonce.
func (k Keys) Idem(kind, nonce, win string) string {
	return hex.EncodeToString(k.mac("idem", kind, nonce, win)[:16])
}
