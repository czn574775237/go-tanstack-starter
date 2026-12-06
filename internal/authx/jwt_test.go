package authx

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestJWTRejectsMalformedAndWrongAlgorithmTokens(t *testing.T) {
	jwt := NewJWT("secret", time.Minute)
	for _, token := range []string{
		"", "a.b", "a.b.c.d", "!!!.!!!.!!!",
		base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." +
			base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"1"}`)) + ".",
	} {
		if _, err := jwt.Parse(token, "access"); err == nil {
			t.Fatalf("accepted malformed token %q", token)
		}
	}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"1","jti":"x","iat":1,"exp":9999999999,"typ":"refresh"}`))
	token := header + "." + payload + "." + base64.RawURLEncoding.EncodeToString([]byte("bad"))
	if _, err := jwt.Parse(token, "access"); err == nil {
		t.Fatal("accepted a bad signature")
	}
	if _, err := jwt.Parse(token, "refresh"); err == nil {
		t.Fatal("accepted a token with an invalid signature for another type")
	}
}

func TestJWTIssuesUniqueJTIAndHonoursClock(t *testing.T) {
	jwt := NewJWT("secret", time.Minute)
	a, err := jwt.IssueToken("1", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := jwt.IssueToken("1", []string{"user"})
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two tokens were identical")
	}
	claimsA, _ := jwt.Parse(a, "access")
	claimsB, _ := jwt.Parse(b, "access")
	if claimsA.JTI == claimsB.JTI {
		t.Fatal("jti was reused")
	}

	future := time.Now().Add(time.Hour)
	jwt.SetClock(func() time.Time { return future })
	if _, err := jwt.Parse(a, "access"); err == nil {
		t.Fatal("a token was accepted before its iat")
	}
	// A nil clock must not disable the clock.
	jwt.SetClock(time.Now)
	if _, err := jwt.Parse(a, "access"); err != nil {
		t.Fatalf("nil clock changed verification: %v", err)
	}
}

func TestParseClaimsWithoutSubjectFails(t *testing.T) {
	jwt := NewJWT("secret", time.Minute)
	// Sign a well-formed but claim-less payload using the package signer.
	token, err := jwt.sign(Claims{JTI: "x", IAT: time.Now().Unix(), EXP: time.Now().Add(time.Hour).Unix(), Type: "access"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jwt.Parse(token, "access"); err == nil {
		t.Fatal("accepted a token without a subject")
	}
	var roundTrip Claims
	raw, _ := json.Marshal(Claims{Sub: "1", Roles: []string{"admin"}})
	if json.Unmarshal(raw, &roundTrip) != nil || roundTrip.Sub != "1" {
		t.Fatal("claims JSON round trip failed")
	}
}

func TestRefreshTokenHashIsStableAndRandom(t *testing.T) {
	raw, hash, err := NewRefreshToken()
	if err != nil || len(raw) < 32 || hash != HashToken(raw) {
		t.Fatalf("unexpected refresh token: %q %q %v", raw, hash, err)
	}
	_, other, err := NewRefreshToken()
	if err != nil || other == hash {
		t.Fatal("refresh hashes collided")
	}
	if strings.Contains(hash, raw) {
		t.Fatal("the raw token leaked into its hash")
	}
	if !IsInvalidToken(ErrInvalidToken) {
		t.Fatal("IsInvalidToken did not recognise the sentinel")
	}
}

func TestJWTRejectsSignedButMalformedPayload(t *testing.T) {
	jwt := NewJWT("secret", time.Minute)
	body := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(`not-json`))
	mac := hmac.New(sha256.New, []byte("secret"))
	_, _ = mac.Write([]byte(body))
	token := body + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if _, err := jwt.Parse(token, "access"); err == nil {
		t.Fatal("accepted a signed token with a malformed payload")
	}
}
