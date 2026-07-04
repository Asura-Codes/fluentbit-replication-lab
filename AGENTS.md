# AGENTS.md

## What this is

FluentBit log replication demo: Go producers generate logs, FluentBit ships them to receivers over the forward protocol, receivers route/output to files. Two independent pipelines:

- **External pipeline** (`producer` → FluentBit forward → receivers): Producer writes JSON logs to files, FluentBit tails them and forwards to receivers. Receivers format as syslog and write to `output/<receiver>/external/`.
- **Internal pipeline** (`producer_syslog` → syslog TCP → receivers): Producer_syslog sends syslog-formatted lines directly to receivers via TCP. Receivers route to `output/<receiver>/critical/` or `normal/` based on log level.

Each receiver also runs its own `producer_syslog` instance (see `docker/receivers/supervisord.conf:24`).

## Structure

- `producer/` — Go module: generates JSON log files, rotator manages file rotation
- `producer_syslog/` — Go module: generates logs and sends as syslog over TCP; also has unit tests
- `tester/` — Go module: integration + chaos testing (collects output, verifies completeness, simulates failures)
- `docker/producers/` — FluentBit config + supervisord for producer containers
- `docker/receivers/` — FluentBit config + supervisord for receiver containers; includes Lua filter scripts
- `docker/docker-compose.yml` — 2 producers, 3 receivers

## Build & run

```bash
# Build containers (from repo root)
docker compose -f docker/docker-compose.yml up --build -d

# Tear down
docker compose -f docker/docker-compose.yml down -v

# Build Go binaries locally (Windows .exe)
cd producer && go build -o producer.exe ./cmd/producer
cd producer_syslog && go build -o producer_syslog.exe ./cmd/producer_syslog
```

## Tests

Unit tests exist only in `producer_syslog`:

```bash
cd producer_syslog && go test -v ./...
```

Integration and chaos tests live in `tester/`. The tester binary manages the full Docker stack lifecycle (build → up → wait healthy → generate → collect → verify → down). Run from the `tester/` directory:

```bash
cd tester

# All pipelines, default 60s duration
go run ./cmd/tester --pipeline all --duration 60

# External pipeline only
go run ./cmd/tester --pipeline fluentbit --duration 30

# Syslog pipeline only
go run ./cmd/tester --pipeline syslog --duration 30

# Chaos scenarios (receiver-down-up, producer-down-up, staggered-receiver-failures)
go run ./cmd/tester --scenario receiver-down-up --duration 40

# All chaos scenarios
go run ./cmd/tester --scenario all --duration 30
```

Key tester flags: `--duration`, `--rate` (logs/s per producer, default 50), `--tolerance` (min completeness %, default 97), `--scenario`, `--pipeline`, `--compose`, `--output`.

## Key ports (inside containers)

| Port | Purpose |
|------|---------|
| 2020 | FluentBit HTTP health/metrics API |
| 24224 | FluentBit forward input (receivers listen, producers forward to) |
| 2514 | FluentBit syslog TCP input |

Receivers expose these on host as 2021-2023, 24221-24223, 25141-25143.

## Gotchas

- `output/` is bind-mounted from host — containers write logs there. It's gitignored.
- `.env.override` is gitignored; use `LOG_RATE` env var to control log generation speed (default 50/s).
- The receiver Dockerfile builds `producer_syslog` and runs it alongside FluentBit inside each receiver container.
- Lua scripts in `docker/receivers/configs/` are the routing logic — `format_syslog.lua` for external pipeline, `route_syslog.lua` for internal pipeline.
- Go modules have no external dependencies (no `go.sum` files).
