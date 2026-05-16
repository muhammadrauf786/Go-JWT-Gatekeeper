package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func createTestToken(secret []byte, exp int64) string {
	header := `{"alg":"HS256","typ":"JWT"}`
	payloadMap := map[string]interface{}{"sub": "test_user"}
	if exp != 0 {
		payloadMap["exp"] = exp
	}
	
	payloadBytes, _ := json.Marshal(payloadMap)

	encodedHeader := base64.RawURLEncoding.EncodeToString([]byte(header))
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadBytes)

	headerPayload := encodedHeader + "." + encodedPayload

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(headerPayload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return headerPayload + "." + signature
}

func TestAuthMiddleware(t *testing.T) {
	secret := []byte("super_secret_key")
	config := JWTConfig{Secret: secret}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	handler := Middleware(config)(nextHandler)

	// Test 1: No Header
	req1, _ := http.NewRequest("GET", "/", nil)
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %v", rr1.Code)
	}

	// Test 2: Valid Token
	validToken := createTestToken(secret, time.Now().Add(1*time.Hour).Unix())
	req2, _ := http.NewRequest("GET", "/", nil)
	req2.Header.Set("Authorization", "Bearer "+validToken)
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Errorf("Expected 200, got %v", rr2.Code)
	}

	// Test 3: Expired Token
	expiredToken := createTestToken(secret, time.Now().Add(-1*time.Hour).Unix())
	req3, _ := http.NewRequest("GET", "/", nil)
	req3.Header.Set("Authorization", "Bearer "+expiredToken)
	rr3 := httptest.NewRecorder()
	handler.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for expired token, got %v", rr3.Code)
	}

	// Test 4: Invalid Signature
	invalidToken := validToken + "bad"
	req4, _ := http.NewRequest("GET", "/", nil)
	req4.Header.Set("Authorization", "Bearer "+invalidToken)
	rr4 := httptest.NewRecorder()
	handler.ServeHTTP(rr4, req4)
	if rr4.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 for invalid signature, got %v", rr4.Code)
	}
}
