// Package auth signs and verifies the access tokens issued to users and admins.
//
// User and admin tokens are signed with the same key but carry different
// audiences, so a token of one kind is never accepted where the other is expected.
package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AudienceUser  = "zekke-user"
	AudienceAdmin = "zekke-admin"
)

// UserClaims are the claims of a user access token.
type UserClaims struct {
	ID       uint
	Email    string
	FullName string
	Role     string
	jwt.RegisteredClaims
}

// AdminClaims are the claims of an admin access token.
type AdminClaims struct {
	AdminID        uint
	Email          string
	FullName       string
	PrivilegeGroup string
	jwt.RegisteredClaims
}

// NewRegisteredClaims returns the standard claims for a token issued now and
// valid for ttl.
func NewRegisteredClaims(issuer, audience string, now time.Time, ttl time.Duration) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{audience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
}

// Sign signs the claims with HS256.
func Sign(claims jwt.Claims, secret string) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseUser verifies a user access token and returns its claims.
func ParseUser(tokenString, secret, issuer string) (*UserClaims, error) {
	claims := &UserClaims{}
	if err := parse(tokenString, claims, secret, issuer, AudienceUser); err != nil {
		return nil, err
	}
	return claims, nil
}

// ParseAdmin verifies an admin access token and returns its claims.
func ParseAdmin(tokenString, secret, issuer string) (*AdminClaims, error) {
	claims := &AdminClaims{}
	if err := parse(tokenString, claims, secret, issuer, AudienceAdmin); err != nil {
		return nil, err
	}
	return claims, nil
}

func parse(tokenString string, claims jwt.Claims, secret, issuer, audience string) error {
	options := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	}
	if issuer != "" {
		options = append(options, jwt.WithIssuer(issuer))
	}

	_, err := jwt.ParseWithClaims(tokenString, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}, options...)
	return err
}
