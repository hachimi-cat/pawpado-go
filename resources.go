package pawpado

import (
	"context"
	"net/http"
)

// SessionsResource is the /sessions namespace: the workspace's machine.
//
// All methods accept an optional per-call bearer token (an API key or a Huudis
// access token). Pass "" to use the client's Session / APIKey. Every other route:
// Client.API.
type SessionsResource struct{ c *Client }

// Start starts the machine (provisioning it on the first start). It returns at once
// with Session.State "starting"; poll until it is "running".
func (r *SessionsResource) Start(ctx context.Context, token string) (*SessionResult, error) {
	var out SessionResult
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/start", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Stop stops the machine. Pass nil for a graceful stop; &StopInput{Force: true}
// re-issues it forcefully.
func (r *SessionsResource) Stop(ctx context.Context, input *StopInput, token string) (*SessionResult, error) {
	var out SessionResult
	body := any(map[string]any{})
	if input != nil {
		body = input
	}
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/stop", body, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Poll returns the live session (else the latest) and the machine behind it.
// Designed to be called every few seconds — the Session's single-flight refresh
// exists specifically so this method can't burn a refresh-token family.
func (r *SessionsResource) Poll(ctx context.Context, token string) (*SessionPoll, error) {
	var out SessionPoll
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/sessions/poll", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Pair pairs a Moonlight client with the running machine: send the 4-digit PIN
// Moonlight shows.
func (r *SessionsResource) Pair(ctx context.Context, input *PairInput, token string) (*PairResult, error) {
	if input == nil || input.PIN == "" {
		return nil, newErr("VALIDATION", "Pair needs the PIN Moonlight shows")
	}
	var out PairResult
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/pair", input, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Connect returns how to reach the running machine: its addresses and the RDP and
// Apollo credentials.
func (r *SessionsResource) Connect(ctx context.Context, token string) (*ConnectInfo, error) {
	var out ConnectInfo
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/sessions/connect", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TailscaleKey mints a single-use Tailscale auth key for a device.
func (r *SessionsResource) TailscaleKey(ctx context.Context, token string) (*TailscaleKey, error) {
	var out TailscaleKey
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/sessions/tailscale-key", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreditsResource is the /credits namespace: the workspace's wallet.
type CreditsResource struct{ c *Client }

// Me returns the wallet (balance in IDR cents), its 25 latest transactions and the
// caller's role.
func (r *CreditsResource) Me(ctx context.Context, token string) (*Credits, error) {
	var out Credits
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/credits/me", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Topup starts a hosted checkout: set exactly one of AmountIDR (rupiah) or
// AmountUSDCents. Owner/admin only (an API key: the role of the person who made it).
func (r *CreditsResource) Topup(ctx context.Context, input *TopupInput, token string) (*TopupSession, error) {
	if input == nil || (input.AmountIDR > 0) == (input.AmountUSDCents > 0) {
		return nil, newErr("VALIDATION", "Topup needs exactly one of AmountIDR or AmountUSDCents")
	}
	var out TopupSession
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/credits/topup", input, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BillingResource is the /billing namespace: the workspace's storage.
type BillingResource struct{ c *Client }

// Storage returns the storage sizes on offer (GB).
func (r *BillingResource) Storage(ctx context.Context, token string) (*StorageOptions, error) {
	var out StorageOptions
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/billing/storage", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResizeStorage grows the workspace's disk (disks only grow; owner/admin).
func (r *BillingResource) ResizeStorage(ctx context.Context, input *StorageResizeInput, token string) (*StorageResize, error) {
	if input == nil || input.StorageGB <= 0 {
		return nil, newErr("VALIDATION", "ResizeStorage needs StorageGB")
	}
	var out StorageResize
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/billing/storage", input, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SettingsResource is the /settings namespace: a person's play preferences.
type SettingsResource struct{ c *Client }

// Get returns the settings and the offered idle auto-stop presets.
func (r *SettingsResource) Get(ctx context.Context, token string) (*SettingsView, error) {
	var out SettingsView
	if err := r.c.do(ctx, http.MethodGet, "/api/v1/settings", nil, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes only the fields set in patch.
func (r *SettingsResource) Update(ctx context.Context, patch *SettingsPatch, token string) (*SettingsUpdate, error) {
	if patch == nil {
		return nil, newErr("VALIDATION", "Update needs a SettingsPatch")
	}
	var out SettingsUpdate
	if err := r.c.do(ctx, http.MethodPatch, "/api/v1/settings", patch, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AccountResource is the /account namespace.
type AccountResource struct{ c *Client }

// Delete deletes the account: POST /api/v1/account/delete {"confirm":"DELETE"}.
//
// Person-only: Pawpado accepts it from the signed-in browser session alone. Called
// with an API key or a Huudis access token it gets 401 — by design, so a leaked key
// cannot lock the owner out.
func (r *AccountResource) Delete(ctx context.Context, token string) (*AccountDeleteResult, error) {
	var out AccountDeleteResult
	if err := r.c.do(ctx, http.MethodPost, "/api/v1/account/delete", map[string]string{"confirm": "DELETE"}, token, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
