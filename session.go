package pawpado

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Session is the slim in-process credentials holder + single-flight refresh
// guard. Mirrors the Python SDK's pawpado.session.Session (which itself ports
// @forjio/sdk's Session). When a central forjio-sdk-go is extracted later,
// this moves there unchanged.
//
// Single-flight is critical for pawpado: the frontend polls /sessions/poll,
// so a flurry of in-flight requests can each see an expired access_token
// and race to call the OIDC refresh endpoint. Huudis revokes the entire
// refresh-token family on reuse — see memory note
// feedback_huudis_refresh_singleflight — so without the guard you burn
// the user's session.
//
// This implementation:
//
//   - Holds bearer state in memory only (no on-disk credentials store; the
//     pawpado portal/CLI manages persistence outside the SDK).
//   - Guards refresh with a single-flight Event-style channel: concurrent
//     callers all wait on one fetch and share the result.
//   - Defaults to the OIDC token endpoint at {Issuer}/api/v1/oidc/token;
//     tests can inject a RefreshFunc.
type Session struct {
	// Issuer is the Huudis base URL (e.g. https://huudis.com). Required.
	Issuer string
	// ClientID is the OIDC client identifier. Required.
	ClientID string

	// HTTP overrides the http.Client used for the token endpoint. Defaults
	// to http.DefaultClient.
	HTTP *http.Client

	// RefreshFunc, if set, replaces the default token-endpoint POST. Useful
	// for tests; production code should leave it nil.
	RefreshFunc RefreshFunc

	mu          sync.Mutex
	data        *ProfileData
	inflight    chan struct{} // closed when in-flight refresh completes
	inflightErr error
}

// ProfileData is the in-memory bearer state.
type ProfileData struct {
	AccessToken  string
	ExpiresAt    int64 // Unix seconds.
	RefreshToken string
	Scope        string
	AccountID    string
}

// RefreshResult is what RefreshFunc returns. Mirrors the OIDC token
// response.
type RefreshResult struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
}

// RefreshFunc is the swap-point for Session refresh. Called with the current
// refresh token; returns the new token-set or an error.
type RefreshFunc func(ctx context.Context, refreshToken string) (*RefreshResult, error)

// Data returns the current in-memory ProfileData. nil if SetData has not
// been called.
func (s *Session) Data() *ProfileData {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data
}

// SetData installs an in-memory ProfileData. Useful for boot-from-disk or
// tests. Pass nil to clear.
func (s *Session) SetData(d *ProfileData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = d
}

// IsExpired reports whether the current access token is past its
// ExpiresAt. Returns true when no data is loaded.
func (s *Session) IsExpired() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		return true
	}
	return time.Now().Unix() >= s.data.ExpiresAt
}

// WillExpireSoon reports whether the access token will expire within
// bufferSec. Returns true when no data is loaded.
func (s *Session) WillExpireSoon(bufferSec int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		return true
	}
	return time.Now().Unix()+int64(bufferSec) >= s.data.ExpiresAt
}

// Refresh atomically refreshes the access token. Concurrent callers share
// the same in-flight refresh and all receive the same result/error.
//
// Critical for pawpado's polling endpoints: see Session godoc.
func (s *Session) Refresh(ctx context.Context) error {
	s.mu.Lock()
	if s.inflight != nil {
		ch := s.inflight
		s.mu.Unlock()
		select {
		case <-ch:
			s.mu.Lock()
			err := s.inflightErr
			s.mu.Unlock()
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if s.data == nil {
		s.mu.Unlock()
		return newErr("NO_SESSION", "SetData() before Refresh()")
	}
	if s.data.RefreshToken == "" {
		s.mu.Unlock()
		return newErr("NO_REFRESH_TOKEN", "session has no refresh_token")
	}
	ch := make(chan struct{})
	s.inflight = ch
	s.inflightErr = nil
	refreshToken := s.data.RefreshToken
	s.mu.Unlock()

	err := s.doRefresh(ctx, refreshToken)

	s.mu.Lock()
	s.inflightErr = err
	s.inflight = nil
	s.mu.Unlock()
	close(ch)
	return err
}

func (s *Session) doRefresh(ctx context.Context, refreshToken string) error {
	fn := s.RefreshFunc
	if fn == nil {
		fn = s.defaultRefresh
	}
	res, err := fn(ctx, refreshToken)
	if err != nil {
		return err
	}
	if res.AccessToken == "" {
		return newErr("REFRESH_FAILED", "token endpoint returned no access_token")
	}
	expiresIn := res.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.data = &ProfileData{}
	}
	s.data.AccessToken = res.AccessToken
	s.data.ExpiresAt = time.Now().Unix() + int64(expiresIn)
	if res.RefreshToken != "" {
		s.data.RefreshToken = res.RefreshToken
	}
	if res.Scope != "" {
		s.data.Scope = res.Scope
	}
	return nil
}

func (s *Session) defaultRefresh(ctx context.Context, refreshToken string) (*RefreshResult, error) {
	if s.Issuer == "" {
		return nil, newErr("MISSING_ISSUER", "Session.Issuer is empty")
	}
	if s.ClientID == "" {
		return nil, newErr("MISSING_CLIENT_ID", "Session.ClientID is empty")
	}
	body := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {s.ClientID},
	}
	if s.data != nil && s.data.Scope != "" {
		body.Set("scope", s.data.Scope)
	}
	hc := s.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(s.Issuer, "/")+"/api/v1/oidc/token",
		strings.NewReader(body.Encode()))
	if err != nil {
		return nil, newErr("REFRESH_FAILED", err.Error())
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := hc.Do(req)
	if err != nil {
		return nil, newErr("NETWORK_ERROR", err.Error())
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		var errBody struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		_ = json.Unmarshal(raw, &errBody)
		code := errBody.Error
		if code == "" {
			code = "REFRESH_FAILED"
		}
		msg := errBody.ErrorDescription
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", res.StatusCode)
		}
		return nil, newErr(strings.ToUpper(code), msg)
	}
	out := &RefreshResult{}
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, newErr("REFRESH_FAILED", err.Error())
	}
	return out, nil
}
