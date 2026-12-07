package mail

import (
	"strings"
	"testing"
)

// TestToken: a token opens only its own purpose, and only with our secret;
// any changed character fails.
func TestToken(t *testing.T) {
	k, _ := NewKeys(testSecret)
	other, _ := NewKeys(strings.Repeat("x", 40))
	const nonce = "00112233445566778899aabbccddeeff"
	tok := k.Token(PurposeUnsub, nonce)
	if len(tok) != 43 {
		t.Fatalf("token %q: %d characters", tok, len(tok))
	}
	if got, err := k.Nonce(PurposeUnsub, tok); err != nil || got != nonce {
		t.Errorf("round trip: %q, %v", got, err)
	}
	if _, err := k.Nonce(PurposeConfirm, tok); err == nil {
		t.Error("an unsubscribe token confirmed")
	}
	if _, err := other.Nonce(PurposeUnsub, tok); err == nil {
		t.Error("another secret accepted the token")
	}
	for i := range tok {
		c := byte('A')
		if tok[i] == 'A' {
			c = 'B'
		}
		bad := tok[:i] + string(c) + tok[i+1:]
		if _, err := k.Nonce(PurposeUnsub, bad); err == nil {
			t.Errorf("changing character %d still verified", i)
		}
	}
	for _, bad := range []string{"", "x", tok + "A", tok[:42], strings.Repeat("A", 43)} {
		if _, err := k.Nonce(PurposeUnsub, bad); err == nil {
			t.Errorf("%q verified", bad)
		}
	}
	if _, err := NewKeys("short"); err == nil {
		t.Error("a short secret was accepted")
	}
}

// TestAddressKey: the throttle counts one inbox once.
func TestAddressKey(t *testing.T) {
	k, _ := NewKeys(testSecret)
	same := [][2]string{
		{"ann@gmail.com", "a.n.n+tax@googlemail.com"},
		{"bo@example.com", "BO+x@Example.com"},
	}
	for _, p := range same {
		if k.AddressKey(p[0]) != k.AddressKey(p[1]) {
			t.Errorf("%s and %s have different keys", p[0], p[1])
		}
	}
	if k.AddressKey("a.nn@example.com") == k.AddressKey("ann@example.com") {
		t.Error("dots matter outside Gmail")
	}
}
