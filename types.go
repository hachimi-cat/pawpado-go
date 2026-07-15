package pawpado

// SessionStatus mirrors the Node SDK's SessionStatus type.
type SessionStatus struct {
	State      string  `json:"state"` // idle|provisioning|starting|running|stopping|stopped|failed
	InstanceID *string `json:"instanceId,omitempty"`
	PublicIP   *string `json:"publicIp,omitempty"`
	TailnetIP  *string `json:"tailnetIp,omitempty"`
	StartedAt  *string `json:"startedAt,omitempty"`
	Ready      *bool   `json:"ready,omitempty"`
	Message    *string `json:"message,omitempty"`
}

// Credits is the wallet view.
type Credits struct {
	BalanceCents   int64   `json:"balanceCents"`
	Currency       string  `json:"currency"` // IDR | USD
	StorageGB      *int    `json:"storageGb,omitempty"`
	FreeStorageGB  *int    `json:"freeStorageGb,omitempty"`
	AsOf           string  `json:"asOf"`
}

// TopupSession is the hosted checkout URL returned by /credits/topup.
type TopupSession struct {
	URL       string `json:"url"`
	SessionID string `json:"sessionId"`
}

// TopupInput is the body for POST /credits/topup.
type TopupInput struct {
	AmountCents int64  `json:"amountCents"`
	Currency    string `json:"currency,omitempty"` // IDR | USD
}

// Settings is the per-user pawpado settings document.
type Settings struct {
	StorageGB       *int     `json:"storageGb,omitempty"`
	Region          *string  `json:"region,omitempty"`
	PreferredHours  []string `json:"preferredHours,omitempty"`
	AutoStopMinutes *int     `json:"autoStopMinutes,omitempty"`
}

// PairInfo is returned by POST /sessions/pair.
type PairInfo struct {
	PIN       string `json:"pin"`
	PairURL   string `json:"pairUrl"`
	ExpiresAt string `json:"expiresAt"`
}

// ConnectInfo is returned by GET /sessions/connect.
type ConnectInfo struct {
	Host     string  `json:"host"`
	Port     int     `json:"port"`
	Password *string `json:"password,omitempty"`
}

// TailscaleKey is the short-lived auth key from POST /sessions/tailscale-key.
type TailscaleKey struct {
	AuthKey   string `json:"authKey"`
	ExpiresAt string `json:"expiresAt"`
}

// StopInput is the body for POST /sessions/stop.
type StopInput struct {
	Force bool `json:"force,omitempty"`
}

// BillingStorage is the response from GET /billing/storage.
type BillingStorage struct {
	StorageGB  float64 `json:"storageGb"`
	RatePerGB  float64 `json:"ratePerGb"`
	PeriodFrom string  `json:"periodFrom"`
	PeriodTo   string  `json:"periodTo"`
}

// UserProfile is the embedded user in /session response.
type UserProfile struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	EmailVerified *bool  `json:"emailVerified,omitempty"`
}

// AccountSession is the response from GET /session.
type AccountSession struct {
	User         UserProfile `json:"user"`
	SessionExpAt string      `json:"sessionExpAt"`
}

// AdminReconcileResult is the response from POST /admin/reconcile.
type AdminReconcileResult struct {
	Reconciled int            `json:"reconciled"`
	Details    map[string]any `json:"details,omitempty"`
}

// OrphanList is the response from GET /admin/orphans.
type OrphanList struct {
	EBS  []OrphanEBS `json:"ebs"`
	AMIs []OrphanAMI `json:"amis,omitempty"`
}

// OrphanEBS is one entry in OrphanList.EBS.
type OrphanEBS struct {
	VolumeID  string  `json:"volumeId"`
	SizeGB    float64 `json:"sizeGb"`
	CreatedAt string  `json:"createdAt"`
}

// OrphanAMI is one entry in OrphanList.AMIs.
type OrphanAMI struct {
	ImageID   string  `json:"imageId"`
	SizeGB    float64 `json:"sizeGb"`
	CreatedAt string  `json:"createdAt"`
}

// Health is the response from GET /health.
type Health struct {
	Status string `json:"status"`
}
