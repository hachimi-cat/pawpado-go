package pawpado

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Client.API (api_generated.go) goes through the client's own request engine: the
// same Bearer credential and error handling as every hand-written call.
func TestAPISendsPathQueryBodyAndKey(t *testing.T) {
	var got struct {
		method, path, rawPath, query, auth string
		body                               map[string]any
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.rawPath, got.query = r.Method, r.URL.Path, r.URL.EscapedPath(), r.URL.RawQuery
		got.auth = r.Header.Get("Authorization")
		got.body = nil
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			_ = json.Unmarshal(raw, &got.body)
		}
		_, _ = w.Write([]byte(`{"ok":true,"snapshot":{"id":"snap_1"}}`))
	}))
	defer srv.Close()
	c, err := NewClient(ClientOptions{APIKey: "paw_live_test", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	out, err := c.API.SnapshotsCreate(ctx, &SnapshotsCreateArgs{Name: "before patch"})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"ok":true,"snapshot":{"id":"snap_1"}}` {
		t.Fatalf("data = %s", out)
	}
	if got.method != "POST" || got.path != "/api/v1/snapshots" || got.auth != "Bearer paw_live_test" || got.body["name"] != "before patch" {
		t.Fatalf("sent %+v", got)
	}

	if _, err := c.API.AuditLogList(ctx, &AuditLogListArgs{Limit: Ptr(5.0), Action: Ptr("pawpado.snapshot.deleted.v1")}); err != nil {
		t.Fatal(err)
	}
	if got.method != "GET" || got.path != "/api/v1/audit-log" || got.query != "action=pawpado.snapshot.deleted.v1&limit=5" || got.body != nil {
		t.Fatalf("sent %+v", got)
	}

	if _, err := c.API.WebhooksUpdate(ctx, "wh 1", &WebhooksUpdateArgs{Active: Ptr(false)}); err != nil {
		t.Fatal(err)
	}
	if got.method != "PATCH" || got.rawPath != "/api/v1/webhooks/wh%201" || got.body["active"] != false {
		t.Fatalf("sent %+v", got)
	}
}

// Pawpado answers a refusal with {"error": {"code", "message"}}; Client.API returns
// it as an *Error with the code and status.
func TestAPIReportsTheError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"snapshot not found"}}`))
	}))
	defer srv.Close()
	c, _ := NewClient(ClientOptions{APIKey: "paw_live_test", BaseURL: srv.URL})
	_, err := c.API.SnapshotsStatus(context.Background(), "snap_missing")
	e, ok := err.(*Error)
	if !ok || e.Status != 404 || e.Code != "NOT_FOUND" || e.Message != "snapshot not found" {
		t.Fatalf("err = %#v", err)
	}
}
