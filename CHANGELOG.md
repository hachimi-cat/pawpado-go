# Changelog

## 0.3.0
- `Client.API`: the webhook delivery log and the event catalogue — `WebhooksDeliveries` (filters `SubscriptionID`, `Status`, `Type`, `Limit`, `Cursor`), `WebhooksGetDeliveries`, `WebhooksDeliveriesRetry`, `WebhooksEventTypes`; `WebhooksUpdate` takes `URL` and `Events` as well as `Active` (regenerated). `WebhooksUpdateArgs.Active` is now a `*bool` — a PATCH may change only the URL or the events — so pass `pawpado.Ptr(false)`. `VerifyWebhookSignature` is unchanged (its doc named the header `X-Pawpado-Signature`; it is `Pawpado-Signature`).

## 0.2.0
- `Client.API`: every Pawpado customer route, one method each, generated from the API spec
  (`api_generated.go`, made by `scripts/apigen.sh`), sent through the client's own request
  engine (Bearer credential, refresh, retries, errors).
- `APIKey` takes a Pawpado API key (`paw_live_…`) or a Huudis access token; every customer
  route now accepts both.
- Breaking — the hand-written methods now match what the server takes and returns:
  `Credits.Topup(&TopupInput{AmountIDR | AmountUSDCents})` (was `AmountCents`/`Currency`),
  `Settings.Update(&SettingsPatch{IdleAutoStopMinutes, IdleAutoStopOff, PlayMode,
  LaunchOptions})` (was `StorageGB`/`Region`/`AutoStopMinutes`, which the server ignored),
  `Sessions.Pair(&PairInput{PIN})` (the PIN was never sent), `Billing.Storage` returns
  `StorageOptions{Presets, Min, Max}`, new `Billing.ResizeStorage`, `Account.Delete` POSTs
  `{"confirm":"DELETE"}` (it sent DELETE, which the server does not serve; person-only).
  Response types for sessions, credits, settings and connect follow the server.
- Pawpado's own error shape (`{"error":{"code","message"}}`) now surfaces as `*Error` with its
  code, instead of a generic `HTTP_ERROR`.
- Removed: `Account.Session` (the browser's own session probe) and `Admin` (operator-only).

## 0.1.0
- Initial release. Module path is github.com/hachimi-cat/pawpado-go.
