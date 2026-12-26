package chatgpt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestIdentityValidation(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString([]byte{1, 0, 1})
	old := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"keys":[{"kty":"RSA","kid":"test","n":"%s","e":"%s"}]}`, n, e))), Header: make(http.Header)}, nil
	})}
	defer func() { http.DefaultClient = old }()
	claims := jwt.MapClaims{"iss": issuer, "aud": "client", "sub": "subject", "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(), "nonce": "nonce"}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = "test"
	raw, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = verify(context.Background(), raw, "client", "nonce"); err != nil {
		t.Fatal(err)
	}
	if _, err = verify(context.Background(), raw, "client", "wrong"); err == nil {
		t.Fatal("accepted wrong nonce")
	}
	if _, err = verify(context.Background(), raw, "wrong", "nonce"); err == nil {
		t.Fatal("accepted wrong audience")
	}
}

func TestScopes(t *testing.T) {
	if !hasScope("openid chatgpt.tokens.use.direct") || hasScope("openid") {
		t.Fatal("scope validation failed")
	}
}
