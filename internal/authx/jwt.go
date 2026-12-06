package authx

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Claims are the access-token claims. Tokens are HS256-signed and carry sub,
// roles, iat, exp, and jti; no secret is placed in a claim.
type Claims struct {
	Sub   string   `json:"sub"`
	Roles []string `json:"roles"`
	JTI   string   `json:"jti"`
	IAT   int64    `json:"iat"`
	EXP   int64    `json:"exp"`
	Type  string   `json:"typ"`
}

// JWT signs and verifies access tokens with a secret from JWT_SECRET or
// APP_KEY. It uses only the standard library rather than another dependency.
type JWT struct {
	secret    []byte
	ttl       time.Duration
	now       func() time.Time
	clockSkew time.Duration
}

func NewJWT(secret string, ttl time.Duration) *JWT {
	return &JWT{
		secret:    []byte(secret),
		ttl:       ttl,
		now:       time.Now,
		clockSkew: 5 * time.Second,
	}
}

// SetClock replaces the token clock; tests pass a controllable clock.
func (j *JWT) SetClock(now func() time.Time) {
	if now != nil {
		j.now = now
	}
}

// IssueToken signs an access token for a subject and its roles.
func (j *JWT) IssueToken(subject string, roles []string) (string, error) {
	now := j.now().Unix()
	jti, err := randomID()
	if err != nil {
		return "", err
	}

	return j.sign(Claims{
		Sub: subject, Roles: roles, JTI: jti,
		IAT: now, EXP: now + int64(j.ttl/time.Second), Type: "access",
	})
}

func (j *JWT) sign(claims Claims) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, j.secret)
	_, _ = mac.Write([]byte(encoded))

	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

// Parse verifies the signature and standard claims, then returns the claims.
func (j *JWT) Parse(token, expectedType string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(headerBytes, &header) != nil || header.Alg != "HS256" {
		return nil, ErrInvalidToken
	}
	mac := hmac.New(sha256.New, j.secret)
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(mac.Sum(nil), signature) {
		return nil, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims Claims
	if json.Unmarshal(payload, &claims) != nil {
		return nil, ErrInvalidToken
	}
	now := j.now()
	if claims.EXP <= now.Add(-j.clockSkew).Unix() || claims.Sub == "" || claims.JTI == "" {
		return nil, ErrInvalidToken
	}
	if claims.IAT > now.Add(j.clockSkew).Unix() {
		return nil, ErrInvalidToken
	}
	if expectedType != "" && claims.Type != expectedType {
		return nil, ErrInvalidToken
	}

	return &claims, nil
}

// NewRefreshToken returns an opaque token and the hash stored in the database.
func NewRefreshToken() (raw, hash string, err error) {
	rawBytes := make([]byte, 32)
	if _, err = rand.Read(rawBytes); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(rawBytes)

	return raw, HashToken(raw), nil
}

// HashToken hashes a refresh token before storage.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return fmt.Sprintf("%x", sum[:])
}

func randomID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

// IsInvalidToken reports whether err is a token validation failure.
func IsInvalidToken(err error) bool {
	return errors.Is(err, ErrInvalidToken)
}
