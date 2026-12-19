package auth

import (
	"strings"
	"testing"
	"time"
)

func TestCodes(t *testing.T) {
	// Values from RFC 6238, appendix B, cut to six digits.
	secret := []byte("12345678901234567890")
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 20000000000: "353130"} {
		if got := Code(secret, at/30); got != want {
			t.Errorf("%d: %s, want %s", at, got, want)
		}
	}
	now := time.Unix(1234567890, 0)
	for shift, ok := range map[int64]bool{-2: false, -1: true, 0: true, 1: true, 2: false} {
		step := now.Unix()/30 + shift
		if got, valid := CheckCode(secret, Code(secret, step), now); valid != ok || ok && got != step {
			t.Errorf("shift %d: %v", shift, valid)
		}
	}
	if _, valid := CheckCode(secret, "", now); valid {
		t.Error("took an empty code")
	}
	if address, key := CodeAddress(secret, "a b@example.test"); !strings.Contains(address, "kam:a%20b@example.test?secret="+key) {
		t.Error(address)
	}
	if codes := RecoveryCodes(); len(codes) != 10 || len(codes[0]) != 19 || codes[0] == codes[1] {
		t.Error(codes)
	}
}
