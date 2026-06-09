# sol-go — Solace Pub/Sub Load Tester

Desktop app (Wails v2 + Go + Svelte) for Solace PubSub+ load testing: runtime-scalable
publishers and consumers with live metrics and logs. Connects to Solace over **AMQP 1.0**
(`github.com/Azure/go-amqp`, pure Go — builds natively on Windows/macOS/Linux).

## Prerequisites
- Go 1.23+
- Node.js 18+
- Wails v2 CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- A Solace PubSub+ broker with the AMQP service enabled (host, Message VPN, username, password)

## Develop
```
wails dev
```
Opens the app with hot reload.

## Build
```
wails build
```
Produces a native binary in `build/bin/`.

## Test
```
go test ./... -race
```

## Usage
1. Click **+ Add** under Publishers. Enter the broker connection:
   - **Host**: AMQP URL, e.g. `amqp://your-host:5672` (or `amqps://your-host:5671` for TLS).
     A bare `host:port` is assumed to be `amqp://`.
   - **VPN**: your Solace Message VPN (selected via the AMQP connection hostname).
   - **Username / Password**: SASL PLAIN credentials.
   Set a Topic (e.g. `trade/test`), a rate (msgs/sec), and a payload mode (fixed/random). Click **Add**, then **Start**.
2. Add a Consumer subscribed to the same topic (e.g. `trade/>`) and **Start** it.
3. Watch the summary bar, per-instance cards, and the log panel update live.

## Phase status
Phase 1 (MVP): plain-text AMQP connect, one+ publisher/consumer at runtime, fixed/random
payloads, direct topic publish/subscribe, live metrics + logs. Later phases add DB-driven
publishing (from a SQLite source), TLS, message identifiers, queue consumers, and charts.

## Architecture
- `internal/solace` — AMQP adapter behind small interfaces (swappable; fake broker for tests).
- `internal/publisher`, `internal/consumer` — one worker goroutine per instance, context-cancel
  lifecycle, atomic metrics, pause/resume/rate control.
- `internal/manager` — publisher/consumer managers owning instances and exposing UI read models.
- `internal/metrics`, `internal/logging` — atomic counters + rate tracker, ring-buffer logger.
- `app.go` — Wails bindings + a ~750ms ticker pushing dashboard state and logs to the Svelte UI.
