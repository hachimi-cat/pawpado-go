package pawpado

import (
	"context"
	"net/http"
)

// SessionsResource is the /sessions namespace.
//
// All methods accept an optional per-call bearer token. Pass "" to use the
// client's Session / APIKey.
type SessionsResource struct{ c *Client }

// Start posts to /api/v1/sessions/start.
func (r *SessionsResource) Start(ctx context.Context, token string) (*SessionStatus, error) {
	var out SessionStatus
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/start", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Stop posts to /api/v1/sessions/stop. Pass nil for the default no-force
// behavior; pass &StopInput{Force: true} to force-stop a stuck instance.
func (r *SessionsResource) Stop(ctx context.Context, input *StopInput, token string) (*SessionStatus, error) {
	var out SessionStatus
	var body any
	if input != nil {
		body = input
	}
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/stop", body, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Poll gets /api/v1/sessions/poll. Designed to be called every few seconds
// — the Session's single-flight refresh exists specifically so this method
// can't burn a refresh-token family.
func (r *SessionsResource) Poll(ctx context.Context, token string) (*SessionStatus, error) {
	var out SessionStatus
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/sessions/poll", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Pair posts to /api/v1/sessions/pair.
func (r *SessionsResource) Pair(ctx context.Context, token string) (*PairInfo, error) {
	var out PairInfo
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/pair", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Connect gets /api/v1/sessions/connect.
func (r *SessionsResource) Connect(ctx context.Context, token string) (*ConnectInfo, error) {
	var out ConnectInfo
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/sessions/connect", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TailscaleKey posts to /api/v1/sessions/tailscale-key.
func (r *SessionsResource) TailscaleKey(ctx context.Context, token string) (*TailscaleKey, error) {
	var out TailscaleKey
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/tailscale-key", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreditsResource is the /credits namespace.
type CreditsResource struct{ c *Client }

// Me gets /api/v1/credits/me.
func (r *CreditsResource) Me(ctx context.Context, token string) (*Credits, error) {
	var out Credits
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/credits/me", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Topup posts to /api/v1/credits/topup.
func (r *CreditsResource) Topup(ctx context.Context, input *TopupInput, token string) (*TopupSession, error) {
	var out TopupSession
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/credits/topup", input, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BillingResource is the /billing namespace.
type BillingResource struct{ c *Client }

// Storage gets /api/v1/billing/storage.
func (r *BillingResource) Storage(ctx context.Context, token string) (*BillingStorage, error) {
	var out BillingStorage
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/billing/storage", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SettingsResource is the /settings namespace.
type SettingsResource struct{ c *Client }

// Get gets /api/v1/settings.
func (r *SettingsResource) Get(ctx context.Context, token string) (*Settings, error) {
	var out Settings
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/settings", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches /api/v1/settings.
func (r *SettingsResource) Update(ctx context.Context, patch *Settings, token string) (*Settings, error) {
	var out Settings
	if err := r.c.do(ctx, http.MethodPatch, "/api/v1/settings", patch, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AccountResource is the /session + /account namespace.
type AccountResource struct{ c *Client }

// Session gets /api/v1/session.
func (r *AccountResource) Session(ctx context.Context, token string) (*AccountSession, error) {
	var out AccountSession
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/session", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes /api/v1/account/delete.
func (r *AccountResource) Delete(ctx context.Context, token string) error {
	return r.c.do(ctx, http.MethodDelete, "/api/v1/account/delete", nil, token, nil)
}

// AdminResource is the /admin namespace (operator-only).
type AdminResource struct{ c *Client }

// Reconcile posts to /api/v1/admin/reconcile.
func (r *AdminResource) Reconcile(ctx context.Context, token string) (*AdminReconcileResult, error) {
	var out AdminReconcileResult
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/admin/reconcile", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Orphans gets /api/v1/admin/orphans.
func (r *AdminResource) Orphans(ctx context.Context, token string) (*OrphanList, error) {
	var out OrphanList
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/admin/orphans", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
