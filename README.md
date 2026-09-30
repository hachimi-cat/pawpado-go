# pawpado (Go)

Official Go SDK for [Pawpado](https://pawpado.com) — the single-user AWS GPU
gaming portal. Mirrors the Node and Python SDKs.

## Install

```bash
go get github.com/hachimi-cat/pawpado-go
```

## Quickstart

```go
package main

import (
    "context"
    "log"
    "os"

    pawpado "github.com/hachimi-cat/pawpado-go"
)

func main() {
    c, err := pawpado.NewClient(pawpado.ClientOptions{
        APIKey: os.Getenv("PAWPADO_API_KEY"), // a paw_live_… key; or pass a Session
    })
    if err != nil { log.Fatal(err) }

    ctx := context.Background()
    status, err := c.Sessions.Poll(ctx, "")
    if err != nil { log.Fatal(err) }
    if status.Session != nil {
        log.Println("state:", status.Session.State)
    }

    // Every route of the API, one method each (generated from the API spec):
    snap, err := c.API.SnapshotsCreate(ctx, &pawpado.SnapshotsCreateArgs{Name: "before patch"})
    if err != nil { log.Fatal(err) }
    log.Println(string(snap))
}
```

### Using a Session (Bearer + refresh)

```go
sess := &pawpado.Session{
    Issuer:   "https://huudis.com",
    ClientID: "oc_pawpado_cli",
}
sess.SetData(&pawpado.ProfileData{
    AccessToken:  bootstrapped.AccessToken,
    RefreshToken: bootstrapped.RefreshToken,
    ExpiresAt:    bootstrapped.ExpiresAt,
})

c, _ := pawpado.NewClient(pawpado.ClientOptions{Session: sess})

// /sessions/poll is a common loop; single-flight refresh is critical here.
for {
    s, err := c.Sessions.Poll(ctx, "")
    if err != nil { log.Fatal(err) }
    if s.Session != nil && s.Session.State == "running" { break }
    time.Sleep(2 * time.Second)
}
```

Huudis revokes the entire refresh-token family on reuse, so any polling
client must serialize refresh attempts. `Session.Refresh` is single-flight
internally — concurrent callers all wait on one in-flight refresh.

### Environment variables

| Var | Effect |
|---|---|
| `PAWPADO_BASE_URL` | Base URL; defaults to `https://pawpado.com`. |
| `PAWPADO_API_KEY` | A Pawpado API key (`paw_live_…`, Settings → API keys), used when no `Session` is set. A Huudis access token also works. |

## Surface

`c.API` has every customer route of the API, one method each, generated from the
API spec (`api_generated.go`): `c.API.<Area><Action>(ctx, [path params…], *<Name>Args)`
returns the response as `json.RawMessage`. The hand-written namespaces:

| Namespace | Methods |
|---|---|
| `Sessions` | `Start`, `Stop`, `Poll`, `Pair` (the PIN Moonlight shows), `Connect`, `TailscaleKey` |
| `Credits` | `Me`, `Topup` (`AmountIDR` or `AmountUSDCents`) |
| `Billing` | `Storage` (sizes on offer), `ResizeStorage` |
| `Settings` | `Get`, `Update` (`IdleAutoStopMinutes` / `IdleAutoStopOff`, `PlayMode`, `LaunchOptions`) |
| `Account` | `Delete` (browser session only — an API key or token gets 401) |
| top-level | `Health`, `VerifyWebhookSignature` |

Every namespace method takes a trailing `token string` — pass `""` to use
the client's `Session` / `APIKey`, or a per-call override. Refusals come back as
`*pawpado.Error` with the route's `Code` (e.g. `NO_LIVE_SESSION`) and `Status`.

## License

MIT
