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

    pawpado "github.com/hachimi-cat/pawpado-go"
)

func main() {
    c, err := pawpado.NewClient(pawpado.ClientOptions{
        APIKey: "tok_...", // or pass a Session for refresh
    })
    if err != nil { log.Fatal(err) }

    ctx := context.Background()
    status, err := c.Sessions.Poll(ctx, "")
    if err != nil { log.Fatal(err) }
    log.Println("state:", status.State)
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
    if s.Ready != nil && *s.Ready { break }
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
| `PAWPADO_API_KEY` | Static bearer token used when no `Session` is set. |

## Surface

| Namespace | Methods |
|---|---|
| `Sessions` | `Start`, `Stop`, `Poll`, `Pair`, `Connect`, `TailscaleKey` |
| `Credits` | `Me`, `Topup` |
| `Billing` | `Storage` |
| `Settings` | `Get`, `Update` |
| `Account` | `Session`, `Delete` |
| `Admin` | `Reconcile`, `Orphans` |
| top-level | `Health`, `VerifyWebhookSignature` |

Every namespace method takes a trailing `token string` — pass `""` to use
the client's `Session` / `APIKey`, or a per-call override.

## License

MIT
