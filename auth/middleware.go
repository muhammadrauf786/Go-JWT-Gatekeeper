package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// JWTConfig holds the secret used for signing.
type JWTConfig struct {
	Secret []byte
}

// Custom simple parser for JWT structure.
type JWTPayload struct {
	Exp int64 `json:"exp"`
	Sub string `json:"sub"`
}

// Middleware returns a new HTTP middleware handler.
func Middleware(config JWTConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "Unauthorized: Missing or invalid Authorization header", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			if err := validateToken(token, config.Secret); err != nil {
				http.Error(w, "Unauthorized: "+err.Error(), http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func validateToken(token string, secret []byte) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errors.New("malformed token")
	}

	headerPayload := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return errors.New("invalid signature encoding")
	}

	// Verify signature using HMAC-SHA256
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(headerPayload))
	expectedSignature := mac.Sum(nil)

	if !hmac.Equal(signature, expectedSignature) {
		return errors.New("invalid signature")
	}

	// Verify expiration
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errors.New("invalid payload encoding")
	}

	var payload JWTPayload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return errors.New("invalid payload json")
	}

	if payload.Exp != 0 && time.Now().Unix() > payload.Exp {
		return errors.New("token expired")
	}

	return nil
}
