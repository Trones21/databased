package api

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Authenticator extracts and verifies the calling user's email from a request.
type Authenticator interface {
	// Authenticate returns the verified email, or an error if the request is not
	// authenticated. Authorization (allowlist) is enforced separately.
	Authenticate(r *http.Request) (email string, err error)
	// Enabled reports whether auth is on. When off, the API is open (dev only).
	Enabled() bool
}

// DisabledAuth allows all requests. Intended for local development only.
type DisabledAuth struct{}

func (DisabledAuth) Authenticate(*http.Request) (string, error) { return "", nil }
func (DisabledAuth) Enabled() bool                              { return false }

// ClerkAuth verifies a Clerk session JWT (Bearer token) against Clerk's JWKS
// and reads the user's email from a configured claim.
//
// Clerk's default session token does not include an email claim. Add one via a
// Clerk JWT template that maps {{user.primary_email_address}} to "email", or
// change EmailClaim to whatever claim you expose.
type ClerkAuth struct {
	JWKSURL    string // e.g. https://your-app.clerk.accounts.dev/.well-known/jwks.json
	EmailClaim string // default "email"

	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

// NewClerkAuth builds a Clerk authenticator. jwksURL is required.
func NewClerkAuth(jwksURL, emailClaim string) *ClerkAuth {
	if emailClaim == "" {
		emailClaim = "email"
	}
	return &ClerkAuth{JWKSURL: jwksURL, EmailClaim: emailClaim, keys: map[string]*rsa.PublicKey{}}
}

func (c *ClerkAuth) Enabled() bool { return true }

func (c *ClerkAuth) Authenticate(r *http.Request) (string, error) {
	auth := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || token == "" {
		return "", errors.New("missing bearer token")
	}
	claims, err := c.verify(r.Context(), token)
	if err != nil {
		return "", err
	}
	email, _ := claims[c.EmailClaim].(string)
	if email == "" {
		return "", fmt.Errorf("token has no %q claim", c.EmailClaim)
	}
	return strings.ToLower(email), nil
}

// verify checks the JWT signature against the JWKS and validates expiry.
func (c *ClerkAuth) verify(ctx context.Context, token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed jwt")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodeJSONSegment(parts[0], &hdr); err != nil {
		return nil, fmt.Errorf("jwt header: %w", err)
	}
	if hdr.Alg != "RS256" {
		return nil, fmt.Errorf("unsupported alg %q", hdr.Alg)
	}

	key, err := c.keyFor(ctx, hdr.Kid)
	if err != nil {
		return nil, err
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("jwt signature: %w", err)
	}
	signed := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, signed[:], sig); err != nil {
		return nil, errors.New("jwt signature invalid")
	}

	var claims map[string]any
	if err := decodeJSONSegment(parts[1], &claims); err != nil {
		return nil, fmt.Errorf("jwt claims: %w", err)
	}
	if exp, ok := claims["exp"].(float64); ok && time.Now().After(time.Unix(int64(exp), 0)) {
		return nil, errors.New("jwt expired")
	}
	return claims, nil
}

// keyFor returns the RSA public key for a kid, refreshing the JWKS at most once
// per minute on a miss.
func (c *ClerkAuth) keyFor(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if k, ok := c.keys[kid]; ok {
		return k, nil
	}
	if time.Since(c.fetched) < time.Minute {
		return nil, fmt.Errorf("unknown signing key %q", kid)
	}
	if err := c.refresh(ctx); err != nil {
		return nil, err
	}
	if k, ok := c.keys[kid]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("unknown signing key %q", kid)
}

func (c *ClerkAuth) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.JWKSURL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetch jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch jwks: status %d", resp.StatusCode)
	}

	var jwks struct {
		Keys []struct {
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return fmt.Errorf("decode jwks: %w", err)
	}

	keys := make(map[string]*rsa.PublicKey, len(jwks.Keys))
	for _, k := range jwks.Keys {
		nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(nBytes),
			E: int(new(big.Int).SetBytes(eBytes).Int64()),
		}
	}
	c.keys = keys
	c.fetched = time.Now()
	return nil
}

func decodeJSONSegment(seg string, v any) error {
	raw, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// contextKey for stashing the authenticated email.
type ctxKey int

const emailKey ctxKey = 0

// EmailFrom returns the authenticated email stored on the request context.
func EmailFrom(ctx context.Context) string {
	e, _ := ctx.Value(emailKey).(string)
	return e
}
