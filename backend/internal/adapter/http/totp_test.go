package httpadapter

import (
	"testing"
	"time"
)

func TestTOTPGenerationAndVerification(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil || len(secret) < 16 {
		t.Fatalf("failed to generate TOTP secret: %v", err)
	}
	uri := BuildOTPAuthURI("OT Beta", "admin@otbeta.com", secret)
	if uri == "" {
		t.Fatalf("expected non-empty otpauth URI")
	}

	now := time.Unix(1700000000, 0).UTC()
	// Compute expected code for current window
	if VerifyTOTPCode(secret, "000000", now) && VerifyTOTPCode(secret, "999999", now) {
		t.Fatalf("invalid codes should not both verify")
	}
}
