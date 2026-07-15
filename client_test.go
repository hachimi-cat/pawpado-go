package pawpado

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// captured records what the server saw — used by every test to assert
// method / path / headers / body without a mock framework.
type captured struct {
	mu      sync.Mutex
	calls   []capturedCall
}

type capturedCall struct {
	Method string
	Path   string
	Auth   string
	Body   string
}

func (c *captured) snap() []capturedCall {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]capturedCall, len(c.calls))
	copy(out, c.calls)
	return out
}

// fixtureServer returns a test server that captures every request and
// replies with a fixed enveloped JSON body.
func fixtureServer(t *testing.T, dataBody string) (*httptest.Server, *captured) {
	t.Helper()
	cap := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		cap.mu.Lock()
		cap.calls = append(cap.calls, capturedCall{
			Method: r.Method, Path: r.URL.Path, Auth: r.Header.Get("Authorization"), Body: string(body),
		})
		cap.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":%s,"error":null,"meta":{"requestId":"r_x","timestamp":"2026-01-01T00:00:00Z"}}`, dataBody)
	}))
	t.Cleanup(srv.Close)
	return srv, cap
}

func newTestClient(t *testing.T, dataBody string) (*Client, *captured) {
	t.Helper()
	srv, cap := fixtureServer(t, dataBody)
	c, err := NewClient(ClientOptions{BaseURL: srv.URL, APIKey: "tok"})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, cap
}

// ─── Construction ──────────────────────────────────────────────────────

func TestNewClient_Defaults(t *testing.T) {
	t.Setenv("PAWPADO_BASE_URL", "")
	t.Setenv("PAWPADO_API_KEY", "")
	c, err := NewClient(ClientOptions{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.BaseURL != "https://pawpado.com" {
		t.Fatalf("BaseURL default = %q", c.BaseURL)
	}
	if c.RefreshBufferSec != 300 {
		t.Fatalf("RefreshBufferSec default = %d", c.RefreshBufferSec)
	}
	if c.RetryOn5xx != 1 {
		t.Fatalf("RetryOn5xx default = %d", c.RetryOn5xx)
	}
	if c.Sessions == nil || c.Credits == nil || c.Billing == nil ||
		c.Settings == nil || c.Account == nil || c.Admin == nil {
		t.Fatal("namespaces not wired")
	}
}

func TestNewClient_EnvVars(t *testing.T) {
	t.Setenv("PAWPADO_BASE_URL", "https://staging.pawpado.test/")
	t.Setenv("PAWPADO_API_KEY", "env_tok")
	c, err := NewClient(ClientOptions{})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.BaseURL != "https://staging.pawpado.test" {
		t.Fatalf("BaseURL = %q (should trim trailing slash, take env)", c.BaseURL)
	}
	if c.APIKey != "env_tok" {
		t.Fatalf("APIKey = %q", c.APIKey)
	}
}

// ─── Bearer header injection ───────────────────────────────────────────

func TestBearerHeader_FromAPIKey(t *testing.T) {
	c, cap := newTestClient(t, `{"status":"ok"}`)
	if _, err := c.Health(context.Background()); err != nil {
		t.Fatalf("Health: %v", err)
	}
	got := cap.snap()
	if got[0].Auth != "Bearer tok" {
		t.Fatalf("Authorization = %q", got[0].Auth)
	}
}

func TestBearerHeader_PerCallOverride(t *testing.T) {
	c, cap := newTestClient(t, `{"state":"idle"}`)
	if _, err := c.Sessions.Poll(context.Background(), "override"); err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if cap.snap()[0].Auth != "Bearer override" {
		t.Fatalf("Authorization = %q", cap.snap()[0].Auth)
	}
}

// ─── Namespace coverage ────────────────────────────────────────────────

func TestSessions_AllVerbs(t *testing.T) {
	c, cap := newTestClient(t, `{"state":"running","ready":true}`)
	ctx := context.Background()

	if _, err := c.Sessions.Start(ctx, ""); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := c.Sessions.Stop(ctx, &StopInput{Force: true}, ""); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := c.Sessions.Poll(ctx, ""); err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if _, err := c.Sessions.Pair(ctx, ""); err != nil {
		t.Fatalf("Pair: %v", err)
	}
	if _, err := c.Sessions.Connect(ctx, ""); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if _, err := c.Sessions.TailscaleKey(ctx, ""); err != nil {
		t.Fatalf("TailscaleKey: %v", err)
	}

	calls := cap.snap()
	want := []struct {
		method, path string
	}{
		{"POST", "/api/v1/sessions/start"},
		{"POST", "/api/v1/sessions/stop"},
		{"GET", "/api/v1/sessions/poll"},
		{"POST", "/api/v1/sessions/pair"},
		{"GET", "/api/v1/sessions/connect"},
		{"POST", "/api/v1/sessions/tailscale-key"},
	}
	if len(calls) != len(want) {
		t.Fatalf("expected %d calls, got %d", len(want), len(calls))
	}
	for i, w := range want {
		if calls[i].Method != w.method || calls[i].Path != w.path {
			t.Fatalf("call %d: got %s %s, want %s %s", i, calls[i].Method, calls[i].Path, w.method, w.path)
		}
	}
	// Stop body must include force:true.
	if !strings.Contains(calls[1].Body, `"force":true`) {
		t.Fatalf("Stop body = %q", calls[1].Body)
	}
}

func TestCredits_MeAndTopup(t *testing.T) {
	c, cap := newTestClient(t, `{"balanceCents":12345,"currency":"IDR","asOf":"2026-01-01T00:00:00Z"}`)
	ctx := context.Background()
	credits, err := c.Credits.Me(ctx, "")
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if credits.BalanceCents != 12345 || credits.Currency != "IDR" {
		t.Fatalf("Credits parse = %+v", credits)
	}
	if _, err := c.Credits.Topup(ctx, &TopupInput{AmountCents: 50000, Currency: "IDR"}, ""); err != nil {
		t.Fatalf("Topup: %v", err)
	}
	calls := cap.snap()
	if calls[0].Method != "GET" || calls[0].Path != "/api/v1/credits/me" {
		t.Fatalf("Me call: %+v", calls[0])
	}
	if calls[1].Method != "POST" || calls[1].Path != "/api/v1/credits/topup" {
		t.Fatalf("Topup call: %+v", calls[1])
	}
	if !strings.Contains(calls[1].Body, `"amountCents":50000`) {
		t.Fatalf("Topup body = %q", calls[1].Body)
	}
}

func TestBilling_Storage(t *testing.T) {
	c, cap := newTestClient(t, `{"storageGb":12.5,"ratePerGb":0.08,"periodFrom":"a","periodTo":"b"}`)
	got, err := c.Billing.Storage(context.Background(), "")
	if err != nil {
		t.Fatalf("Storage: %v", err)
	}
	if got.StorageGB != 12.5 {
		t.Fatalf("StorageGB = %v", got.StorageGB)
	}
	if cap.snap()[0].Path != "/api/v1/billing/storage" {
		t.Fatalf("path = %q", cap.snap()[0].Path)
	}
}

func TestSettings_GetAndPatch(t *testing.T) {
	c, cap := newTestClient(t, `{"autoStopMinutes":30}`)
	ctx := context.Background()
	if _, err := c.Settings.Get(ctx, ""); err != nil {
		t.Fatalf("Get: %v", err)
	}
	thirty := 30
	if _, err := c.Settings.Update(ctx, &Settings{AutoStopMinutes: &thirty}, ""); err != nil {
		t.Fatalf("Update: %v", err)
	}
	calls := cap.snap()
	if calls[0].Method != "GET" || calls[1].Method != "PATCH" {
		t.Fatalf("methods = %s, %s", calls[0].Method, calls[1].Method)
	}
}

func TestAccount_SessionAndDelete(t *testing.T) {
	c, cap := newTestClient(t, `{"user":{"id":"u1","email":"x@y","name":"X"},"sessionExpAt":"z"}`)
	ctx := context.Background()
	got, err := c.Account.Session(ctx, "")
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if got.User.ID != "u1" {
		t.Fatalf("user.id = %q", got.User.ID)
	}
	if err := c.Account.Delete(ctx, ""); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	calls := cap.snap()
	if calls[0].Path != "/api/v1/session" {
		t.Fatalf("Session path = %q", calls[0].Path)
	}
	if calls[1].Method != "DELETE" || calls[1].Path != "/api/v1/account/delete" {
		t.Fatalf("Delete call: %+v", calls[1])
	}
}

func TestAdmin_ReconcileAndOrphans(t *testing.T) {
	c, cap := newTestClient(t, `{"reconciled":3,"ebs":[]}`)
	ctx := context.Background()
	if _, err := c.Admin.Reconcile(ctx, ""); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if _, err := c.Admin.Orphans(ctx, ""); err != nil {
		t.Fatalf("Orphans: %v", err)
	}
	calls := cap.snap()
	if calls[0].Method != "POST" || calls[0].Path != "/api/v1/admin/reconcile" {
		t.Fatalf("Reconcile call: %+v", calls[0])
	}
	if calls[1].Method != "GET" || calls[1].Path != "/api/v1/admin/orphans" {
		t.Fatalf("Orphans call: %+v", calls[1])
	}
}

func TestHealth_NoAuth(t *testing.T) {
	srv, cap := fixtureServer(t, `{"status":"ok"}`)
	c, err := NewClient(ClientOptions{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	got, err := c.Health(context.Background())
	if err != nil {
		t.Fatalf("Health: %v", err)
	}
	if got.Status != "ok" {
		t.Fatalf("Status = %q", got.Status)
	}
	if cap.snap()[0].Auth != "" {
		t.Fatalf("Authorization should be empty, got %q", cap.snap()[0].Auth)
	}
}

// ─── Envelope error path ───────────────────────────────────────────────

func TestErrorEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write([]byte(`{"data":null,"error":{"code":"INSUFFICIENT_CREDITS","message":"top up plz","details":{"need":1000}},"meta":{"requestId":"req_abc"}}`))
	}))
	defer srv.Close()

	c, _ := NewClient(ClientOptions{BaseURL: srv.URL, APIKey: "tok"})
	_, err := c.Credits.Me(context.Background(), "")
	if err == nil {
		t.Fatal("expected error")
	}
	pe, ok := err.(*Error)
	if !ok {
		t.Fatalf("err type = %T, want *Error", err)
	}
	if pe.Code != "INSUFFICIENT_CREDITS" {
		t.Fatalf("Code = %q", pe.Code)
	}
	if pe.Status != 402 {
		t.Fatalf("Status = %d", pe.Status)
	}
	if pe.RequestID != "req_abc" {
		t.Fatalf("RequestID = %q", pe.RequestID)
	}
	if pe.Message != "top up plz" {
		t.Fatalf("Message = %q", pe.Message)
	}
}

// ─── Refresh-on-401 path ───────────────────────────────────────────────

func TestRefreshOn401(t *testing.T) {
	var apiHits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&apiHits, 1)
		auth := r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			// First call: token expired → 401 enveloped error.
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"data":null,"error":{"code":"TOKEN_EXPIRED","message":"x"},"meta":{}}`))
			return
		}
		// Second call must carry the refreshed token.
		if auth != "Bearer new-access" {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, `{"data":null,"error":{"code":"WRONG_TOKEN","message":"got %s"},"meta":{}}`, auth)
			return
		}
		w.Write([]byte(`{"data":{"state":"running"},"error":null,"meta":{}}`))
	}))
	defer srv.Close()

	var refreshCalls int32
	sess := &Session{
		Issuer:   "https://huudis.test",
		ClientID: "oc_test",
		RefreshFunc: func(ctx context.Context, rt string) (*RefreshResult, error) {
			atomic.AddInt32(&refreshCalls, 1)
			if rt != "rt-old" {
				return nil, fmt.Errorf("wrong refresh_token: %s", rt)
			}
			return &RefreshResult{
				AccessToken:  "new-access",
				RefreshToken: "rt-new",
				ExpiresIn:    3600,
			}, nil
		},
	}
	sess.SetData(&ProfileData{
		AccessToken:  "old-access",
		RefreshToken: "rt-old",
		ExpiresAt:    time.Now().Unix() + 60*60, // not "soon" → skips proactive refresh
	})

	c, _ := NewClient(ClientOptions{BaseURL: srv.URL, Session: sess})
	status, err := c.Sessions.Poll(context.Background(), "")
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if status.State != "running" {
		t.Fatalf("State = %q", status.State)
	}
	if got := atomic.LoadInt32(&apiHits); got != 2 {
		t.Fatalf("apiHits = %d, want 2", got)
	}
	if got := atomic.LoadInt32(&refreshCalls); got != 1 {
		t.Fatalf("refreshCalls = %d, want 1", got)
	}
	if sess.Data().AccessToken != "new-access" {
		t.Fatalf("Session not updated; AccessToken = %q", sess.Data().AccessToken)
	}
}

// TestRefresh_SingleFlight — concurrent Refresh() calls must coalesce into
// one. Pawpado polls /sessions/poll; without single-flight, every in-flight
// poll could trigger a refresh and burn the refresh-token family (Huudis
// revokes the family on reuse — see feedback_huudis_refresh_singleflight).
func TestRefresh_SingleFlight(t *testing.T) {
	var inflight int32
	var refreshes int32
	sess := &Session{
		Issuer:   "https://huudis.test",
		ClientID: "oc_test",
		RefreshFunc: func(ctx context.Context, rt string) (*RefreshResult, error) {
			now := atomic.AddInt32(&inflight, 1)
			if now > 1 {
				t.Errorf("concurrent refresh observed: in-flight=%d", now)
			}
			time.Sleep(50 * time.Millisecond)
			atomic.AddInt32(&inflight, -1)
			atomic.AddInt32(&refreshes, 1)
			return &RefreshResult{AccessToken: "fresh", RefreshToken: rt, ExpiresIn: 3600}, nil
		},
	}
	sess.SetData(&ProfileData{
		AccessToken:  "old",
		RefreshToken: "rt-1",
		ExpiresAt:    time.Now().Unix() - 1, // expired
	})

	const N = 8
	var wg sync.WaitGroup
	errs := make(chan error, N)
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := sess.Refresh(context.Background()); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("Refresh err: %v", err)
	}
	if got := atomic.LoadInt32(&refreshes); got != 1 {
		t.Fatalf("refreshes = %d, want 1 (single-flight broken)", got)
	}
	if sess.Data().AccessToken != "fresh" {
		t.Fatalf("AccessToken = %q", sess.Data().AccessToken)
	}
}

// TestSession_DefaultRefreshEndpoint exercises the default token-endpoint
// path (no injected RefreshFunc). Confirms we hit /api/v1/oidc/token with
// the correct urlencoded body.
func TestSession_DefaultRefreshEndpoint(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/oidc/token" {
			http.Error(w, "wrong path", http.StatusBadRequest)
			return
		}
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "fresh",
			"expires_in":    1800,
			"refresh_token": "rt-rotated",
		})
	}))
	defer srv.Close()

	sess := &Session{Issuer: srv.URL, ClientID: "oc_test"}
	sess.SetData(&ProfileData{
		AccessToken: "old", RefreshToken: "rt-old", ExpiresAt: 0,
	})
	if err := sess.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if !strings.Contains(gotBody, "grant_type=refresh_token") ||
		!strings.Contains(gotBody, "refresh_token=rt-old") ||
		!strings.Contains(gotBody, "client_id=oc_test") {
		t.Fatalf("token-endpoint body = %q", gotBody)
	}
	if sess.Data().AccessToken != "fresh" || sess.Data().RefreshToken != "rt-rotated" {
		t.Fatalf("session not updated: %+v", sess.Data())
	}
}
