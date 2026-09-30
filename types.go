package pawpado

import "encoding/json"

// What Pawpado's routes take and return (frontend/src/app/api/v1/…/route.ts). Every
// route is also on Client.API (generated from the API spec); these types cover the
// hand-written namespaces.

// SessionRow is one run of the workspace's machine, as the session routes return it.
// (Session, in session.go, is the saved login.)
type SessionRow struct {
	ID          string  `json:"id"`
	State       string  `json:"state"` // requested|starting|running|stopping|stopped|failed
	InstanceID  *string `json:"instanceId,omitempty"`
	WorkspaceID string  `json:"workspaceId,omitempty"`
	UserID      string  `json:"userId,omitempty"`
}

// SessionResult is returned by Sessions.Start and Sessions.Stop.
type SessionResult struct {
	OK      bool       `json:"ok"`
	Session SessionRow `json:"session"`
	// Stop only: whether it was a forced stop, and a throwaway machine's teardown.
	Forced    *bool   `json:"forced,omitempty"`
	Destroyed *bool   `json:"destroyed,omitempty"`
	Saves     *string `json:"saves,omitempty"`
}

// SessionPoll is returned by Sessions.Poll: the live session (else the latest) and
// the machine behind it.
type SessionPoll struct {
	Session  *SessionRow   `json:"session"`
	Instance *MachineState `json:"instance"`
	Tailnet  *TailnetState `json:"tailnet,omitempty"`
	Error    string        `json:"error,omitempty"`
}

// MachineState is the EC2 view of the machine.
type MachineState struct {
	State    string  `json:"state"`
	PublicIP *string `json:"publicIp"`
}

// TailnetState says whether the machine has joined the tailnet.
type TailnetState struct {
	Ready bool `json:"ready"`
}

// StopInput is the body for Sessions.Stop.
type StopInput struct {
	// Force re-issues the stop forcefully (after a graceful stop overran).
	Force bool `json:"force,omitempty"`
}

// PairInput is the body for Sessions.Pair: the 4-digit PIN Moonlight shows.
type PairInput struct {
	PIN        string `json:"pin"`
	DeviceName string `json:"deviceName,omitempty"`
	// Via is "desktop" (public IP, the default) or "mobile" (tailnet).
	Via string `json:"via,omitempty"`
}

// PairResult is returned by Sessions.Pair.
type PairResult struct {
	OK bool `json:"ok"`
}

// ConnectInfo is returned by Sessions.Connect: how to reach the running machine.
// The RDP and Apollo credentials are secrets.
type ConnectInfo struct {
	Status         string            `json:"status"` // no_workspace|no_session|ready|registering|<session state>
	Session        *ConnectSession   `json:"session"`
	Desktop        *ConnectDesktop   `json:"desktop"`
	Mobile         *ConnectMobile    `json:"mobile"`
	RDP            *ConnectRDP       `json:"rdp"`
	Apollo         *ConnectApollo    `json:"apollo"`
	Moonlight      map[string]string `json:"moonlight"`
	TailscaleLinks map[string]string `json:"tailscaleLinks"`
}

// ConnectSession is the live session in ConnectInfo.
type ConnectSession struct {
	ID          string  `json:"id"`
	State       string  `json:"state"`
	InstanceID  *string `json:"instanceId"`
	UpdatedAtMs *int64  `json:"updatedAtMs"`
}

// ConnectDesktop is the machine's public address.
type ConnectDesktop struct {
	Host  *string `json:"host"`
	Ports struct {
		SunshineHTTPS int `json:"sunshineHttps"`
		SunshineWeb   int `json:"sunshineWeb"`
	} `json:"ports"`
}

// ConnectMobile is the machine's tailnet address.
type ConnectMobile struct {
	Host     *string `json:"host"`
	Hostname *string `json:"hostname"`
	Online   bool    `json:"online"`
}

// ConnectRDP is the machine's remote-desktop login.
type ConnectRDP struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// ConnectApollo is the streaming server's admin login.
type ConnectApollo struct {
	URL           string `json:"url"`
	AdminUser     string `json:"adminUser"`
	AdminPassword string `json:"adminPassword"`
}

// TailscaleKey is a single-use Tailscale auth key for a device (Sessions.TailscaleKey).
type TailscaleKey struct {
	OK         bool   `json:"ok"`
	Key        string `json:"key"`
	ExpiresAt  string `json:"expiresAt"`
	UsedStatic bool   `json:"usedStatic"`
}

// Credits is returned by Credits.Me: the wallet and its 25 latest transactions.
type Credits struct {
	Wallet       Wallet              `json:"wallet"`
	Transactions []WalletTransaction `json:"transactions"`
	Workspace    CreditsWorkspace    `json:"workspace"`
}

// Wallet is the workspace's balance, in IDR cents.
type Wallet struct {
	WorkspaceID     string `json:"workspaceId"`
	BalanceIDRCents int64  `json:"balanceIdrCents"`
	UpdatedAt       string `json:"updatedAt"`
}

// WalletTransaction is one ledger entry.
type WalletTransaction struct {
	ID                   string  `json:"id"`
	Kind                 string  `json:"kind"`
	AmountIDRCents       int64   `json:"amountIdrCents"`
	BalanceAfterIDRCents int64   `json:"balanceAfterIdrCents"`
	Description          *string `json:"description"`
	SessionID            *string `json:"sessionId"`
	CreatedAt            string  `json:"createdAt"`
}

// CreditsWorkspace is the caller's workspace and role. Name is nil with an API key.
type CreditsWorkspace struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
	Role string  `json:"role"` // owner|admin|member
}

// TopupInput is the body for Credits.Topup: exactly one of AmountIDR (rupiah) or
// AmountUSDCents (US cents, charged via PayPal).
type TopupInput struct {
	AmountIDR      int64 `json:"amountIdr,omitempty"`
	AmountUSDCents int64 `json:"amountUsdCents,omitempty"`
}

// TopupSession is the hosted checkout to send the payer to.
type TopupSession struct {
	OK                bool   `json:"ok"`
	CheckoutURL       string `json:"checkoutUrl"`
	CheckoutSessionID string `json:"checkoutSessionId"`
}

// StorageOptions are the storage sizes on offer, in GB (Billing.Storage).
type StorageOptions struct {
	Presets []int `json:"presets"`
	Min     int   `json:"min"`
	Max     int   `json:"max"`
}

// StorageResizeInput is the body for Billing.ResizeStorage.
type StorageResizeInput struct {
	StorageGB int `json:"storageGb"`
}

// StorageResize is returned by Billing.ResizeStorage.
type StorageResize struct {
	OK        bool            `json:"ok"`
	StorageGB int             `json:"storageGb"`
	Result    json.RawMessage `json:"result"`
}

// Settings is a person's settings row.
type Settings struct {
	IdleAutoStopMinutes *int    `json:"idleAutoStopMinutes"` // nil: never stop an idle machine
	PlayMode            *string `json:"playMode"`            // browser|moonlight
	LaunchOptions       *string `json:"launchOptions"`       // JSON text of LaunchOptions
	ClientPrefs         *string `json:"clientPrefs,omitempty"`
}

// SettingsView is returned by Settings.Get.
type SettingsView struct {
	Settings Settings `json:"settings"`
	Presets  struct {
		IdleAutoStopMinutes []int `json:"idleAutoStopMinutes"`
	} `json:"presets"`
}

// LaunchOptions are the stream's options, validated by the server.
type LaunchOptions struct {
	FPS          int    `json:"fps,omitempty"`       // 30, 60 or 120
	HDR          *bool  `json:"hdr,omitempty"`       //
	Transport    string `json:"transport,omitempty"` // auto|webrtc|websocket
	MuteAudio    *bool  `json:"muteAudio,omitempty"`
	Resolution   string `json:"resolution,omitempty"` // 360p|720p|1080p|1440p|4k|full|custom
	CustomWidth  int    `json:"customWidth,omitempty"`
	CustomHeight int    `json:"customHeight,omitempty"`
}

// SettingsPatch is the body for Settings.Update: set only what changes.
type SettingsPatch struct {
	// IdleAutoStopMinutes stops an idle machine after this many minutes.
	IdleAutoStopMinutes *int
	// IdleAutoStopOff turns idle auto-stop off (sends null); wins over IdleAutoStopMinutes.
	IdleAutoStopOff bool
	// PlayMode is "browser" or "moonlight"; "" leaves it as it is.
	PlayMode      string
	LaunchOptions *LaunchOptions
}

// MarshalJSON sends only the fields that are set, and null for IdleAutoStopOff.
func (p SettingsPatch) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if p.IdleAutoStopOff {
		m["idleAutoStopMinutes"] = nil
	} else if p.IdleAutoStopMinutes != nil {
		m["idleAutoStopMinutes"] = *p.IdleAutoStopMinutes
	}
	if p.PlayMode != "" {
		m["playMode"] = p.PlayMode
	}
	if p.LaunchOptions != nil {
		m["launchOptions"] = p.LaunchOptions
	}
	return json.Marshal(m)
}

// SettingsUpdate is returned by Settings.Update.
type SettingsUpdate struct {
	OK       bool     `json:"ok"`
	Settings Settings `json:"settings"`
}

// AccountDeleteResult is returned by Account.Delete.
type AccountDeleteResult struct {
	OK      bool            `json:"ok"`
	Result  json.RawMessage `json:"result"`
	Message string          `json:"message,omitempty"`
}

// Health is the response from GET /health.
type Health struct {
	Status string         `json:"status"` // ok|degraded|error
	Checks map[string]any `json:"checks,omitempty"`
}
