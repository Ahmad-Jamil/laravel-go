package feature_test

import (
	"encoding/base32"
	"regexp"
	"strings"
	"testing"
	"time"

	"app/actions"
)

func TestTOTPMatchesTheRFCVector(t *testing.T) {
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
	code, err := actions.TOTPCode(secret, time.Unix(59, 0))
	if err != nil || code != "287082" { // RFC 6238 gives 94287082 for 8 digits
		t.Fatalf("got %q, %v", code, err)
	}
}

func TestTOTPAcceptsOneStepOfClockDriftOnly(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	secret, _ := actions.NewTOTPSecret()
	code := func(d time.Duration) string {
		c, _ := actions.TOTPCode(secret, now.Add(d))
		return c
	}
	if !actions.VerifyTOTP(secret, code(30*time.Second), now) {
		t.Fatal("next step refused")
	}
	if !actions.VerifyTOTP(secret, code(-30*time.Second), now) {
		t.Fatal("previous step refused")
	}
	if actions.VerifyTOTP(secret, code(-60*time.Second), now) {
		t.Fatal("a code two steps old was accepted")
	}
	if actions.VerifyTOTP(secret, "12a456", now) || actions.VerifyTOTP(secret, "", now) {
		t.Fatal("malformed code accepted")
	}
}

func TestTOTPURIEscapesItsParts(t *testing.T) {
	got := actions.TOTPURI("My App", "a@b.com", "SECRET")
	want := "otpauth://totp/My%20App:a@b.com?secret=SECRET&issuer=My%20App"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestARecoveryCodeWorksOnce(t *testing.T) {
	plain, hashed, _ := actions.NewRecoveryCodes()
	if len(plain) != 10 || len(hashed) != 10 {
		t.Fatal("want 10 codes")
	}
	format := regexp.MustCompile(`^[a-z2-7]{5}-[a-z2-7]{5}$`)
	hexHash := regexp.MustCompile(`^[0-9a-f]{64}$`)
	seen := map[string]bool{}
	for i := range plain {
		if !format.MatchString(plain[i]) || !hexHash.MatchString(hashed[i]) || seen[plain[i]] {
			t.Fatalf("bad code %q or hash %q", plain[i], hashed[i])
		}
		seen[plain[i]] = true
	}
	rest, ok := actions.UseRecoveryCode(hashed, " "+strings.ToUpper(plain[3])+" ")
	if !ok || len(rest) != 9 {
		t.Fatal("a valid code was refused")
	}
	if _, ok := actions.UseRecoveryCode(rest, plain[3]); ok {
		t.Fatal("a used code was accepted again")
	}
}
