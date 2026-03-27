# Demo implementation of TCP/UDP tunnel over HTTP using Chisel
This is a minimal Go example using Chisel as a library (`github.com/thomasbruninx/chisel-uds`) to tunnel traffic over HTTP.

This repo uses the custom chisel fork (`github.com/thomasbruninx/chisel-uds`) as a direct module dependency for reverse Unix Domain Socket modes and telemetry extensions.

Both binaries read config files:
- Server reads `server.conf`
- Client reads `client.conf`
- Both support `--help` and `--config` plus full CLI overrides for all config options

## Config format

Simple `key=value` with comments supported via `#` or `;`.

### `server.conf`

```conf
listen_host=0.0.0.0
listen_port=8080
auth=demo:demo
reverse=true
otel_enabled=false
otel_host=127.0.0.1
otel_port=4318
```

### `client.conf`

```conf
server_url=http://192.168.1.193:8080
auth=demo:demo
keepalive_seconds=25
verbose=true
remote=R:18080:192.168.1.33:80
```

`R:18080:192.168.1.33:80` means:
- server listens on `127.0.0.1:18080`
- traffic is tunneled through the connected client
- client-side destination is `192.168.1.33:80`

Additional reverse UDS remotes are supported:
- `R:uds-listen:<socket_path>:<target_host>:<target_port>`
- `R:uds-pair:<socket_path>:<target_host>:<target_port>`

Examples:
- `R:uds-listen:/tmp/chisel-api.sock:127.0.0.1:8080`
- `R:uds-pair:/tmp/chisel-pair.sock:127.0.0.1:9000`

`uds-listen`:
- server creates and listens on the Unix socket path
- incoming Unix socket connections are tunneled to the owning client's target
- stale socket files are cleaned up; created socket permissions are set to `0660`

`uds-pair`:
- the socket path is used as a pairing key
- when two clients register the same path, the server opens one stream to each client target and relays bytes between them (FIFO 1:1 pairing)

## Telemetry

The server monitor now uses structured in-memory telemetry from the forked chisel server (not log parsing) for the top tabs.

Raw logs are still shown in the bottom pane for diagnostics, but clients/endpoints/counters are derived from server snapshot state.

### Session statuses
- `pending`: handshake started, config/auth not fully completed yet
- `connected`: session authenticated and tunnel is active
- `failed`: handshake/config/validation failed (error shown in monitor)
- `disconnected`: session previously connected and then closed

### Endpoint statuses
- `pending`: endpoint is being set up
- `active`: endpoint listener/pair registration is live
- `failed`: endpoint setup failed (error shown in monitor)
- `closed`: endpoint was active/pending and then closed due to shutdown/session end

### OpenTelemetry

OpenTelemetry export is disabled by default and enabled only when:
- `otel_enabled=true` in `server.conf`
- or `--otel` on the server CLI

`otel_port` defaults to `4318` and can be overridden with `--otel-port`.
`otel_host` defaults to `127.0.0.1` and can be overridden with `--otel-host`.

When enabled, the server exports OTLP/HTTP to:
- `http://<otel_host>:<otel_port>`

Signals included:
- traces for session handshake/config lifecycle, endpoint lifecycle, and stream events
- metrics for session/endpoint status gauges and failure/stream counters and duration histograms

Metric attributes are intentionally low-cardinality (status/protocol/mode only).

Note: this implementation uses manual OTEL SDK instrumentation. `otelinji` is not required at runtime and may be used later only as optional developer tooling.

## Run

Terminal 1:

```bash
go run ./cmd/server
```

Terminal 2:

```bash
go run ./cmd/client
```

Custom config path:

```bash
go run ./cmd/server --config ./my-server.conf
go run ./cmd/client --config ./my-client.conf
```

Show all options:

```bash
go run ./cmd/server --help
go run ./cmd/client --help
```

Run server with interactive monitor TUI:

```bash
go run ./cmd/server --monitor
```

CLI override examples:

```bash
go run ./cmd/server --config ./server.conf --listen-host 0.0.0.0 --listen-port 8080 --auth demo:demo --reverse
go run ./cmd/server --config ./server.conf --otel
go run ./cmd/server --config ./server.conf --otel --otel-host 127.0.0.1
go run ./cmd/server --config ./server.conf --otel --otel-port 4320
go run ./cmd/client --config ./client.conf --server-url http://192.168.1.193:8080 --auth demo:demo --keepalive-seconds 25 --verbose --remote R:18080:192.168.1.33:80
go run ./cmd/client --config ./client.conf --server-url http://192.168.1.193:8080 --auth demo:demo --remote R:uds-listen:/tmp/chisel-api.sock:127.0.0.1:8080
go run ./cmd/client --config ./client.conf --server-url http://192.168.1.193:8080 --auth demo:demo --remote R:uds-pair:/tmp/chisel-pair.sock:127.0.0.1:9000
```

## Build

```bash
make build-all
```

The project includes a root `Makefile` with cross-platform build targets.
All artifacts are written to `bin/` and use the naming format:
- `server-<arch>-<os>`
- `client-<arch>-<os>`

Build all targets:
```bash
make build-all
```

Available targets:
- `make build-server-macos-arm64`
- `make build-server-linux-x86_64`
- `make build-server-linux-arm7`
- `make build-client-macos-arm64`
- `make build-client-linux-x86_64`
- `make build-client-linux-arm5`
- `make build-client-linux-arm7`
- `make build-client-linux-mipsle`
- `make build-client-windows-x86`
- `make build-client-windows-x86_64`

Examples:
```bash
make build-server-linux-x86_64
make build-client-windows-x86_64
```

## Quick test

With server and client running, test from the server machine:

```bash
curl -i http://127.0.0.1:18080
```

Press `Ctrl+C` in either process to stop gracefully.
