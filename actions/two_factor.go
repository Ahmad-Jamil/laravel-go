package actions

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpStep         = 30 * time.Second
	recoveryCodeSize = 10
)

var totpEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func NewTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return totpEncoding.EncodeToString(b), nil
}

func TOTPCode(secret string, at time.Time) (string, error) {
	key, err := totpEncoding.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", err
	}
	return totpAtCounter(key, uint64(at.Unix()/int64(totpStep.Seconds()))), nil
}

func totpAtCounter(key []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1_000_000)
}

func VerifyTOTP(secret, code string, now time.Time) bool {
	if len(code) != 6 {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	valid := false
	for _, drift := range []time.Duration{-totpStep, 0, totpStep} {
		expected, err := TOTPCode(secret, now.Add(drift))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			valid = true
		}
	}
	return valid
}

func TOTPURI(issuer, account, secret string) string {
	return "otpauth://totp/" + url.PathEscape(issuer) + ":" + url.PathEscape(account) +
		"?secret=" + queryEscape(secret) + "&issuer=" + queryEscape(issuer)
}

func NewRecoveryCodes() (plain []string, hashed []string, err error) {
	for range recoveryCodeSize {
		b := make([]byte, 7)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		s := strings.ToLower(totpEncoding.EncodeToString(b))[:10]
		code := s[:5] + "-" + s[5:]
		plain = append(plain, code)
		hashed = append(hashed, hashRecoveryCode(code))
	}
	return plain, hashed, nil
}

func UseRecoveryCode(hashed []string, code string) ([]string, bool) {
	want := hashRecoveryCode(strings.ToLower(strings.TrimSpace(code)))
	match := -1
	for i, h := range hashed {
		if subtle.ConstantTimeCompare([]byte(h), []byte(want)) == 1 {
			match = i
		}
	}
	if match < 0 {
		return hashed, false
	}
	rest := make([]string, 0, len(hashed)-1)
	rest = append(rest, hashed[:match]...)
	return append(rest, hashed[match+1:]...), true
}

func hashRecoveryCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func queryEscape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}
