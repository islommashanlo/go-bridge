package auth

import (
	"errors"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var secret []byte

func init() {
	secretEnv := os.Getenv("JWT_SECRET")
	secret = []byte(secretEnv)
}

// Validate parses and validates a JWT string using the secret from JWT_SECRET env variable.
// It returns the parsed token if valid, otherwise an error.
func Validate(tokenString string) (*jwt.Token, error) {
	envSecret := os.Getenv("JWT_SECRET")
	if envSecret == "" {
		return nil, errors.New("jwt secret not configured (JWT_SECRET env var)")
	}
	if string(secret) != envSecret {
		secret = []byte(envSecret)
	}
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return token, nil
}
