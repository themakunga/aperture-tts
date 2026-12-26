package chatgpt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "https://auth.openai.com"
const resource = "https://api.openai.com/v1"

type credentials struct {
	HostID       string    `json:"host_id"`
	ClientID     string    `json:"client_id"`
	Subject      string    `json:"subject"`
	Email        string    `json:"email"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	IDToken      string    `json:"id_token"`
	Scope        string    `json:"scope"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	Scope        string `json:"scope"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "aperture-chat", "chatgpt.json"), nil
}
func random(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func hostID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
func read() (credentials, error) {
	var c credentials
	p, err := path()
	if err != nil {
		return c, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(b, &c)
	return c, err
}
func save(c credentials) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".chatgpt-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), p)
}
func exchange(ctx context.Context, values url.Values) (tokenResponse, error) {
	var t tokenResponse
	req, err := http.NewRequestWithContext(ctx, "POST", issuer+"/api/accounts/oauth/token", strings.NewReader(values.Encode()))
	if err != nil {
		return t, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return t, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return t, fmt.Errorf("token exchange failed: HTTP %d", res.StatusCode)
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&t)
	if err != nil {
		return t, err
	}
	if t.AccessToken == "" || t.RefreshToken == "" || t.ExpiresIn <= 0 || !strings.EqualFold(t.TokenType, "bearer") {
		return t, fmt.Errorf("incomplete token response")
	}
	return t, nil
}
func verify(ctx context.Context, raw, clientID, nonce string) (jwt.MapClaims, error) {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		kid, ok := t.Header["kid"].(string)
		if !ok || kid == "" || t.Method != jwt.SigningMethodRS256 {
			return nil, fmt.Errorf("invalid token header")
		}
		req, e := http.NewRequestWithContext(ctx, "GET", issuer+"/.well-known/jwks.json", nil)
		if e != nil {
			return nil, e
		}
		res, e := http.DefaultClient.Do(req)
		if e != nil {
			return nil, e
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return nil, fmt.Errorf("could not retrieve signing keys")
		}
		var jwks struct {
			Keys []struct {
				Kty string `json:"kty"`
				Kid string `json:"kid"`
				N   string `json:"n"`
				E   string `json:"e"`
			} `json:"keys"`
		}
		if e = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&jwks); e != nil {
			return nil, e
		}
		var result *rsa.PublicKey
		for _, k := range jwks.Keys {
			if k.Kid != kid || k.Kty != "RSA" {
				continue
			}
			if result != nil {
				return nil, fmt.Errorf("duplicate signing key")
			}
			n, e := base64.RawURLEncoding.DecodeString(k.N)
			if e != nil {
				return nil, e
			}
			exp, e := base64.RawURLEncoding.DecodeString(k.E)
			if e != nil || len(exp) == 0 || len(exp) > 4 {
				return nil, fmt.Errorf("invalid signing key")
			}
			v := 0
			for _, b := range exp {
				v = v*256 + int(b)
			}
			result = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: v}
		}
		if result == nil {
			return nil, fmt.Errorf("unknown signing key")
		}
		return result, nil
	}, jwt.WithValidMethods([]string{"RS256"}), jwt.WithIssuer(issuer), jwt.WithAudience(clientID), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithLeeway(5*time.Second))
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid identity token")
	}
	issuedAt, err := claims.GetIssuedAt()
	if err != nil || issuedAt == nil {
		return nil, fmt.Errorf("identity token missing issued-at time")
	}
	if claims["nonce"] != nonce {
		return nil, fmt.Errorf("invalid identity nonce")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return nil, fmt.Errorf("missing identity subject")
	}
	return claims, nil
}
func hasScope(scope string) bool {
	for _, s := range strings.Fields(scope) {
		if s == "chatgpt.tokens.use.direct" {
			return true
		}
	}
	return false
}

// Login prints a browser URL and waits for an authorized loopback callback.
func Login(ctx context.Context, out io.Writer) error {
	unlock, err := lock()
	if err != nil {
		return err
	}
	defer unlock()
	c, err := read()
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if c.HostID == "" {
		c.HostID, err = hostID()
		if err != nil {
			return err
		}
		if err = save(c); err != nil {
			return err
		}
	}
	state, err := random(32)
	if err != nil {
		return err
	}
	nonce, err := random(32)
	if err != nil {
		return err
	}
	verifier, err := random(48)
	if err != nil {
		return err
	}
	challenge := sha256.Sum256([]byte(verifier))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	redirect := "http://" + listener.Addr().String() + "/auth/callback"
	clientID := c.ClientID
	if clientID == "" {
		clientID = "dynamic_agent_client"
	}
	values := url.Values{"client_id": {clientID}, "ext_agent_host_id": {c.HostID}, "response_type": {"code"}, "redirect_uri": {redirect}, "scope": {"openid profile email offline_access resource.invoke chatgpt.tokens.use.direct"}, "resource": {resource}, "state": {state}, "nonce": {nonce}, "code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}}
	if c.ClientID == "" {
		values.Set("agent_name_hint", "Aperture Chat")
	}
	result := make(chan url.Values, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || q.Get("state") != state {
			http.Error(w, "Invalid authorization", 400)
			return
		}
		select {
		case result <- q:
			fmt.Fprint(w, "Authorization received. You may close this window.")
		default:
			http.Error(w, "Already received", 400)
		}
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer server.Close()
	go server.Serve(listener)
	fmt.Fprintf(out, "Open this URL and authorize Aperture Chat:\n%s\n", issuer+"/api/accounts/authorize?"+values.Encode())
	var q url.Values
	select {
	case q = <-result:
	case <-ctx.Done():
		return ctx.Err()
	}
	if q.Get("error") != "" {
		return fmt.Errorf("authorization was declined")
	}
	issued := q.Get("client_id")
	if c.ClientID != "" {
		if issued != "" && issued != c.ClientID {
			return fmt.Errorf("unexpected client ID")
		}
		issued = c.ClientID
	}
	if issued == "" || issued == "dynamic_agent_client" || q.Get("code") == "" {
		return fmt.Errorf("incomplete authorization callback")
	}
	if c.ClientID == "" {
		c.ClientID = issued
		if err := save(c); err != nil {
			return err
		}
	}
	t, err := exchange(ctx, url.Values{"grant_type": {"authorization_code"}, "client_id": {issued}, "code": {q.Get("code")}, "code_verifier": {verifier}, "redirect_uri": {redirect}, "resource": {resource}})
	if err != nil {
		return err
	}
	if !hasScope(t.Scope) {
		return fmt.Errorf("ChatGPT plan permission was not granted")
	}
	identity, err := verify(ctx, t.IDToken, issued, nonce)
	if err != nil {
		return err
	}
	subject := identity["sub"].(string)
	if c.Subject != "" && c.Subject != subject {
		return fmt.Errorf("account does not match existing registration")
	}
	c.ClientID = issued
	c.Subject = subject
	c.Email, _ = identity["email"].(string)
	c.AccessToken = t.AccessToken
	c.RefreshToken = t.RefreshToken
	c.IDToken = t.IDToken
	c.Scope = t.Scope
	c.ExpiresAt = time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)
	return save(c)
}

// AccessToken returns a valid token, refreshing it when necessary.
func AccessToken(ctx context.Context) (string, error) {
	unlock, err := lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	c, err := read()
	if err != nil {
		return "", fmt.Errorf("sign in with aperture-chat --login: %w", err)
	}
	if !hasScope(c.Scope) || c.AccessToken == "" {
		return "", fmt.Errorf("sign in with aperture-chat --login")
	}
	if time.Until(c.ExpiresAt) > time.Minute {
		return c.AccessToken, nil
	}
	t, err := exchange(ctx, url.Values{"grant_type": {"refresh_token"}, "client_id": {c.ClientID}, "refresh_token": {c.RefreshToken}, "resource": {resource}})
	if err != nil {
		return "", err
	}
	if t.Scope != "" {
		c.Scope = t.Scope
	}
	if !hasScope(c.Scope) {
		return "", fmt.Errorf("ChatGPT plan permission is no longer granted")
	}
	c.AccessToken = t.AccessToken
	c.RefreshToken = t.RefreshToken
	c.ExpiresAt = time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)
	if err = save(c); err != nil {
		return "", err
	}
	return c.AccessToken, nil
}

// Models returns the models visible to the connected account.
func Models(ctx context.Context) ([]string, error) {
	token, err := AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, resource+"/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("model list failed: HTTP %d", res.StatusCode)
	}
	var result struct {
		Models []struct {
			Slug       string `json:"slug"`
			Visibility string `json:"visibility"`
		} `json:"models"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&result); err != nil {
		return nil, err
	}
	var models []string
	for _, model := range result.Models {
		if model.Visibility == "list" && model.Slug != "" {
			models = append(models, model.Slug)
		}
	}
	return models, nil
}

func lock() (func(), error) {
	p, err := path()
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return nil, err
	}
	lock := p + ".lock"
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("chat session is locked; retry later")
	}
	f.Close()
	return func() { _ = os.Remove(lock) }, nil
}
