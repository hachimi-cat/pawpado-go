// Package pawpado is the official Go SDK for Pawpado — the single-user AWS
// GPU gaming portal.
//
// Pick one auth strategy (both are sent as "Authorization: Bearer …"):
//
//   - APIKey: a Pawpado API key (paw_live_…, Settings → API keys) — what a
//     program should use. It acts for its workspace with the role of the
//     person who made it. A Huudis access token also works here.
//   - Session: a Huudis device-flow login (`pawpado auth login`); the SDK
//     does proactive + reactive refresh under a single-flight guard.
//   - Neither: only Health() works without auth.
//
// Every route of the API is on Client.API, one method each, generated from
// the API spec (api_generated.go). The hand-written namespaces — sessions,
// credits, billing, settings, account — mirror the Node and Python SDKs.
package pawpado

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Client is the high-level Pawpado SDK surface.
//
// Construct via NewClient. Namespaces are exposed as fields so the
// call site reads like the Node SDK:
//
//	c.Sessions.Start(ctx, "")
//	c.Credits.Topup(ctx, &pawpado.TopupInput{AmountIDR: 100000}, "")
//	c.API.SnapshotsCreate(ctx, &pawpado.SnapshotsCreateArgs{Name: "before patch"})
type Client struct {
	BaseURL string
	HTTP    *http.Client

	// Auth — exactly one of these is typically set.
	Session *Session
	APIKey  string

	// RefreshBufferSec is how many seconds before ExpiresAt we proactively
	// refresh. Defaults to 300 (5min) — matches the Node + Python SDKs.
	RefreshBufferSec int

	// RetryOn5xx is how many extra attempts we make on 5xx responses.
	// Defaults to 1.
	RetryOn5xx int

	Sessions *SessionsResource
	Credits  *CreditsResource
	Billing  *BillingResource
	Settings *SettingsResource
	Account  *AccountResource

	// API has every feature route, one method each (generated from the API
	// spec: api_generated.go), sent like every other call.
	API *GeneratedAPI
}

// ClientOptions wires up NewClient. Mirrors the Node SDK's
// PawpadoClientOptions and the env-var defaults of the huudis-go SDK.
type ClientOptions struct {
	// BaseURL defaults to PAWPADO_BASE_URL env var, then https://pawpado.com.
	BaseURL string
	// Session enables Bearer + proactive/reactive refresh.
	Session *Session
	// APIKey is a Pawpado API key (paw_live_…) or a Huudis access token;
	// mutually exclusive with Session in practice (Session wins if both are set).
	APIKey string
	// HTTP overrides the default http.Client. Useful for tests.
	HTTP *http.Client
	// RefreshBufferSec — see Client.RefreshBufferSec.
	RefreshBufferSec int
	// RetryOn5xx — see Client.RetryOn5xx.
	RetryOn5xx int
}

// NewClient constructs a Pawpado client. Reads PAWPADO_BASE_URL and
// PAWPADO_API_KEY from env when the corresponding fields are empty —
// same convenience the Node + Python SDKs offer.
func NewClient(opts ClientOptions) (*Client, error) {
	if opts.BaseURL == "" {
		opts.BaseURL = os.Getenv("PAWPADO_BASE_URL")
	}
	if opts.BaseURL == "" {
		opts.BaseURL = "https://pawpado.com"
	}
	if opts.APIKey == "" && opts.Session == nil {
		opts.APIKey = os.Getenv("PAWPADO_API_KEY")
	}
	if opts.HTTP == nil {
		opts.HTTP = http.DefaultClient
	}
	if opts.RefreshBufferSec == 0 {
		opts.RefreshBufferSec = 300
	}
	if opts.RetryOn5xx == 0 {
		opts.RetryOn5xx = 1
	}
	c := &Client{
		BaseURL:          strings.TrimRight(opts.BaseURL, "/"),
		HTTP:             opts.HTTP,
		Session:          opts.Session,
		APIKey:           opts.APIKey,
		RefreshBufferSec: opts.RefreshBufferSec,
		RetryOn5xx:       opts.RetryOn5xx,
	}
	c.Sessions = &SessionsResource{c: c}
	c.Credits = &CreditsResource{c: c}
	c.Billing = &BillingResource{c: c}
	c.Settings = &SettingsResource{c: c}
	c.Account = &AccountResource{c: c}
	c.API = &GeneratedAPI{c: c}
	return c, nil
}

// apigenRequest is the call behind Client.API (api_generated.go): the same
// Bearer credential, refresh, retries and error handling as every other call.
func (c *Client) apigenRequest(ctx context.Context, method, path string, query url.Values, body map[string]any) (json.RawMessage, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var in any
	if body != nil {
		in = body
	}
	var out json.RawMessage
	if err := c.do(ctx, strings.ToUpper(method), path, in, "", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Health hits the public /api/v1/health endpoint. No auth required.
func (c *Client) Health(ctx context.Context) (*Health, error) {
	var out Health
	if err := c.do(ctx, http.MethodGet, "/api/v1/health", nil, "", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ─── HTTP plumbing ─────────────────────────────────────────────────────

// do is the single request engine. Handles:
//
//   - Bearer header injection (per-call token > session > apiKey).
//   - Envelope unwrap ({data, error, meta}).
//   - Proactive refresh when session.WillExpireSoon.
//   - Reactive 401 retry with one refresh (when session is set).
//   - 5xx retry (RetryOn5xx times).
//
// out may be nil for void responses; a non-pointer or pointer-to-nil
// receiver are both rejected at the json decoder layer.
func (c *Client) do(ctx context.Context, method, path string, body any, overrideToken string, out any) error {
	if c.Session != nil && overrideToken == "" && c.Session.WillExpireSoon(c.RefreshBufferSec) {
		// Best-effort proactive refresh — ignore the error and let the
		// request go out; if the server bounces us, the 401 retry path
		// below picks up the slack.
		_ = c.Session.Refresh(ctx)
	}

	res, raw, err := c.send(ctx, method, path, body, overrideToken)
	if err != nil {
		return err
	}

	if res.StatusCode == http.StatusUnauthorized && c.Session != nil && overrideToken == "" {
		if rerr := c.Session.Refresh(ctx); rerr == nil {
			res, raw, err = c.send(ctx, method, path, body, overrideToken)
			if err != nil {
				return err
			}
		}
	}

	retries := c.RetryOn5xx
	for res.StatusCode >= 500 && retries > 0 {
		retries--
		res, raw, err = c.send(ctx, method, path, body, overrideToken)
		if err != nil {
			return err
		}
	}

	return c.unwrap(res, raw, out)
}

func (c *Client) send(ctx context.Context, method, path string, body any, overrideToken string) (*http.Response, []byte, error) {
	u := path
	if !hasScheme(path) {
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		u = c.BaseURL + path
	}
	var bodyReader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, nil, newErr("SERIALIZE_FAILED", err.Error())
		}
		bodyReader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return nil, nil, newErr("REQUEST_BUILD_FAILED", err.Error())
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	token := overrideToken
	if token == "" {
		if c.Session != nil {
			if d := c.Session.Data(); d != nil {
				token = d.AccessToken
			}
		}
		if token == "" {
			token = c.APIKey
		}
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, newErr("NETWORK_ERROR", err.Error())
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, nil, newErr("NETWORK_ERROR", err.Error())
	}
	return res, raw, nil
}

// unwrap parses the {data, error, meta} envelope and decodes into out.
// Non-enveloped 2xx responses (e.g. /health on early dev backends) are
// decoded directly. Non-2xx without an envelope surface as a generic
// HTTP_ERROR.
func (c *Client) unwrap(res *http.Response, raw []byte, out any) error {
	var parsed map[string]json.RawMessage
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			if res.StatusCode >= 400 {
				return newHTTPErr("NON_JSON_ERROR", string(raw), res.StatusCode, "", nil)
			}
			// Some endpoints (like /health) might return a bare object; if
			// it's not parseable as an object, that's a real protocol
			// violation.
			return newHTTPErr("INVALID_RESPONSE", "non-JSON response body", res.StatusCode, "", nil)
		}
	}

	_, hasData := parsed["data"]
	_, hasErr := parsed["error"]
	_, hasMeta := parsed["meta"]
	enveloped := hasData && hasErr && hasMeta

	if enveloped {
		var errEnv *struct {
			Code    string          `json:"code"`
			Message string          `json:"message"`
			Details json.RawMessage `json:"details,omitempty"`
		}
		if errRaw, ok := parsed["error"]; ok && len(errRaw) > 0 && string(errRaw) != "null" {
			if err := json.Unmarshal(errRaw, &errEnv); err == nil && errEnv != nil {
				reqID := ""
				if metaRaw, ok := parsed["meta"]; ok {
					var meta struct {
						RequestID string `json:"requestId"`
					}
					_ = json.Unmarshal(metaRaw, &meta)
					reqID = meta.RequestID
				}
				var details any
				if len(errEnv.Details) > 0 {
					_ = json.Unmarshal(errEnv.Details, &details)
				}
				code := errEnv.Code
				if code == "" {
					code = "UNKNOWN"
				}
				return newHTTPErr(code, errEnv.Message, res.StatusCode, reqID, details)
			}
		}
		if out != nil {
			if dataRaw, ok := parsed["data"]; ok && len(dataRaw) > 0 && string(dataRaw) != "null" {
				if err := json.Unmarshal(dataRaw, out); err != nil {
					return newErr("DECODE_FAILED", err.Error())
				}
			}
		}
		return nil
	}

	if res.StatusCode >= 400 {
		// Pawpado's own error shape: {"error": {"code", "message"}} (or, on a few
		// routes, {"error": "CODE", "message": "…"}). Anything else surfaces the raw body.
		if errRaw, ok := parsed["error"]; ok {
			var obj struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			}
			var code string
			if json.Unmarshal(errRaw, &obj) == nil && obj.Code != "" {
				code = obj.Code
			} else if json.Unmarshal(errRaw, &code) != nil {
				code = ""
			}
			if code != "" {
				msg := obj.Message
				if msg == "" {
					if m, ok := parsed["message"]; ok {
						_ = json.Unmarshal(m, &msg)
					}
				}
				if msg == "" {
					msg = http.StatusText(res.StatusCode)
				}
				return newHTTPErr(code, msg, res.StatusCode, "", nil)
			}
		}
		msg := http.StatusText(res.StatusCode)
		if len(raw) > 0 {
			msg = string(raw)
		}
		return newHTTPErr("HTTP_ERROR", msg, res.StatusCode, "", nil)
	}

	// Non-enveloped success (e.g. early /health). Decode straight into out.
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return newErr("DECODE_FAILED", err.Error())
		}
	}
	return nil
}

func hasScheme(s string) bool {
	if !strings.Contains(s, "://") {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && u.Scheme != ""
}
