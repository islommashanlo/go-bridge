package auth

import (
	"os"
	"testing"

	jwt "github.com/golang-jwt/jwt/v5"
)

func TestValidate_Success(t *testing.T) {
	os.Setenv("JWT_SECRET", "devsecret")
	defer os.Unsetenv("JWT_SECRET")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_code": "abc123",
	})
	str, err := token.SignedString([]byte("devsecret"))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	if _, err := Validate(str); err != nil {
		t.Fatalf("expected token to be valid, got error: %v", err)
	}
}

func TestValidate_InvalidSignature(t *testing.T) {
	os.Setenv("JWT_SECRET", "devsecret")
	defer os.Unsetenv("JWT_SECRET")

	// sign with wrong secret
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{})
	str, _ := token.SignedString([]byte("wrongsecret"))

	if _, err := Validate(str); err == nil {
		t.Fatalf("expected validation to fail for bad signature")
	}
}
