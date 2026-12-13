package httpadapter

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

// GenerateTOTPSecret creates a random 160-bit Base32 secret compatible with Google Authenticator / Authy.
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// BuildOTPAuthURI returns an otpauth://totp/... URI for authenticator apps.
func BuildOTPAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	return fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		label, url.QueryEscape(secret), url.QueryEscape(issuer))
}

// VerifyTOTPCode validates a 6-digit RFC 6238 TOTP code with +/- 2 step (60s) clock skew tolerance.
func VerifyTOTPCode(secret, code string, now time.Time) bool {
	cleanedCode := strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(cleanedCode) != 6 {
		return false
	}
	normSecret := strings.ToUpper(strings.TrimSpace(secret))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(normSecret)
	if err != nil {
		return false
	}

	step := now.Unix() / 30
	for offset := int64(-2); offset <= 2; offset++ {
		expected := computeTOTP(key, uint64(step+offset))
		if subtle.ConstantTimeCompare([]byte(cleanedCode), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

func computeTOTP(key []byte, counter uint64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset])&0x7f)<<24 |
		(uint32(sum[offset+1])&0xff)<<16 |
		(uint32(sum[offset+2])&0xff)<<8 |
		(uint32(sum[offset+3]) & 0xff)
	return fmt.Sprintf("%06d", binCode%1_000_000)
}

// EncryptTOTPSecret encrypts a Base32 TOTP secret at rest using AES-256-GCM.
func EncryptTOTPSecret(keyMaterial, plainSecret string) (string, error) {
	if strings.TrimSpace(plainSecret) == "" {
		return "", nil
	}
	key := sha256.Sum256([]byte(keyMaterial))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plainSecret), nil)
	return "enc:" + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptTOTPSecret decrypts an AES-256-GCM encrypted TOTP secret (or returns plaintext if unprefixed).
func DecryptTOTPSecret(keyMaterial, stored string) (string, error) {
	if !strings.HasPrefix(stored, "enc:") {
		return stored, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, "enc:"))
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(keyMaterial))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", fmt.Errorf("ciphertext too short")
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// GenerateRecoveryCodes returns count human-readable backup codes and their SHA-256 hex hashes.
func GenerateRecoveryCodes(count int) ([]string, []string, error) {
	plain := make([]string, 0, count)
	hashes := make([]string, 0, count)
	for i := 0; i < count; i++ {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, nil, err
		}
		code := fmt.Sprintf("%04X-%04X", binary.BigEndian.Uint16(b[:2]), binary.BigEndian.Uint16(b[2:]))
		sum := sha256.Sum256([]byte(code))
		plain = append(plain, code)
		hashes = append(hashes, hex.EncodeToString(sum[:]))
	}
	return plain, hashes, nil
}

// ConsumeRecoveryCode checks if candidate matches any hashed recovery code and returns the remaining hashes.
func ConsumeRecoveryCode(candidate string, hashes []string) (bool, []string) {
	norm := strings.ToUpper(strings.TrimSpace(candidate))
	if norm == "" || len(hashes) == 0 {
		return false, hashes
	}
	sum := sha256.Sum256([]byte(norm))
	target := hex.EncodeToString(sum[:])
	for i, h := range hashes {
		if subtle.ConstantTimeCompare([]byte(h), []byte(target)) == 1 {
			remaining := make([]string, 0, len(hashes)-1)
			remaining = append(remaining, hashes[:i]...)
			remaining = append(remaining, hashes[i+1:]...)
			return true, remaining
		}
	}
	return false, hashes
}
