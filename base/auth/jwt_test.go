package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSecret = "test-secret-that-is-at-least-32-characters"
	testIssuer = "zekke-test"
)

func signUser(t *testing.T, claims *UserClaims, method jwt.SigningMethod, key any) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func validUserClaims(now time.Time) *UserClaims {
	return &UserClaims{ID: 7, RegisteredClaims: NewRegisteredClaims(testIssuer, AudienceUser, now, time.Minute)}
}

func TestParseUser_AcceptsAValidToken(t *testing.T) {
	token := signUser(t, validUserClaims(time.Now()), jwt.SigningMethodHS256, []byte(testSecret))
	claims, err := ParseUser(token, testSecret, testIssuer)
	if err != nil {
		t.Fatalf("ParseUser() error = %v", err)
	}
	if claims.ID != 7 {
		t.Fatalf("ID = %d, want 7", claims.ID)
	}
}

func TestParseUser_Rejects(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name  string
		token func(t *testing.T) string
	}{
		{"wrong secret", func(t *testing.T) string {
			return signUser(t, validUserClaims(now), jwt.SigningMethodHS256, []byte("another-secret-of-at-least-32-chars!!"))
		}},
		{"alg none", func(t *testing.T) string {
			return signUser(t, validUserClaims(now), jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType)
		}},
		{"other HMAC algorithm", func(t *testing.T) string {
			return signUser(t, validUserClaims(now), jwt.SigningMethodHS512, []byte(testSecret))
		}},
		{"expired", func(t *testing.T) string {
			return signUser(t, validUserClaims(now.Add(-time.Hour)), jwt.SigningMethodHS256, []byte(testSecret))
		}},
		{"no expiry", func(t *testing.T) string {
			claims := validUserClaims(now)
			claims.ExpiresAt = nil
			return signUser(t, claims, jwt.SigningMethodHS256, []byte(testSecret))
		}},
		{"wrong issuer", func(t *testing.T) string {
			claims := validUserClaims(now)
			claims.Issuer = "someone-else"
			return signUser(t, claims, jwt.SigningMethodHS256, []byte(testSecret))
		}},
		{"admin audience", func(t *testing.T) string {
			claims := validUserClaims(now)
			claims.Audience = jwt.ClaimStrings{AudienceAdmin}
			return signUser(t, claims, jwt.SigningMethodHS256, []byte(testSecret))
		}},
		{"garbage", func(t *testing.T) string { return "not.a.token" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseUser(tt.token(t), testSecret, testIssuer); err == nil {
				t.Fatal("ParseUser() accepted the token")
			}
		})
	}
}

func TestParseAdmin_RejectsAUserToken(t *testing.T) {
	token := signUser(t, validUserClaims(time.Now()), jwt.SigningMethodHS256, []byte(testSecret))
	if _, err := ParseAdmin(token, testSecret, testIssuer); err == nil {
		t.Fatal("ParseAdmin() accepted a user token")
	}
}
