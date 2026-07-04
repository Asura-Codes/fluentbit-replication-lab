# FluentBit Log Replication

Verifying that every log message arrives intact across multiple producers and receivers — even when components fail.

## The Problem

In distributed systems, log shipping pipelines can silently lose messages. FluentBit forwards logs between services, but how do you prove nothing was dropped, duplicated, or misrouted? This project answers that question with automated completeness verification and chaos testing.

## How It Works

Two independent pipelines run simultaneously, each using a different transport mechanism. Every log entry carries a unique sequence ID, enabling exact verification against source truth.

### Pipeline Architecture

```
┌──────────────────────┐         ┌────────────────────────────────────┐
│   EXTERNAL PIPELINE  │         │                                    │
│                      │         │  Receivers (FluentBit)             │
│  producer (Go)       │────forward────▶  receiver1  ──▶ external/   │
│  writes JSON files   │────forward────▶  receiver2  ──▶ external/   │
│  FluentBit tails     │────forward────▶  receiver3  ──▶ external/   │
└──────────────────────┘         └────────────────────────────────────┘

┌─────────────────────┐         ┌──────────────────────────────────────┐
│   INTERNAL PIPELINE  │        │                                      │
│                      │        │   Receiver FluentBit instances       │
│  producer_syslog     │──TCP──▶  receiver1  ──▶ critical/  normal/   │
│  (in each receiver)  │──TCP──▶  receiver2  ──▶ critical/  normal/   │
│  sends syslog lines  │──TCP──▶  receiver3  ──▶ critical/  normal/   │
└─────────────────────┘         └──────────────────────────────────────┘
```

**External pipeline**: Go producer writes rotated JSON log files → FluentBit tails and forwards via FluentBit forward protocol → receivers receive, format as syslog, write to output files.

**Internal pipeline**: Go `producer_syslog` (running inside each receiver container) sends RFC 5424 syslog lines over TCP → FluentBit receives via syslog input → Lua scripts route by log level (WARN/ERROR → `critical/`, others → `normal/`).

### Verification

The tester compares source truth against receiver output:

- **Completeness**: What percentage of source sequence IDs appear in each receiver?
- **Deduplication**: Are there any duplicate entries?
- **Cross-receiver parity**: Do all receivers see the same set of entries?
- **Routing correctness**: Do critical directories contain only WARN/ERROR? Do normal directories contain only INFO/DEBUG?
- **Trace ID preservation**: Are correlation IDs maintained through the pipeline?

A configurable tolerance threshold (default 97%) accounts for realistic message loss under load.

## Project Structure

```
fluentbit_replication/
├── producer/              # Go: generates JSON log files with rotation
├── producer_syslog/       # Go: generates logs and sends syslog over TCP
├── tester/                # Go: integration + chaos testing harness
├── docker/
│   ├── docker-compose.yml # 2 producers + 3 receivers
│   ├── producers/         # FluentBit config + supervisord
│   └── receivers/         # FluentBit config + Lua routing scripts
└── output/                # Generated receiver output (gitignored)
```

All Go modules use only the standard library — no external dependencies.

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for running tests locally)

### Quick Start

```bash
# Start the full stack
docker compose -f docker/docker-compose.yml up --build -d

# Tear down
docker compose -f docker/docker-compose.yml down -v
```

### Running Tests

**Unit tests** (producer_syslog only):

```bash
cd producer_syslog && go test -v ./...
```

**Integration tests** (manages the full Docker lifecycle automatically):

```bash
cd tester

# All pipelines, 60-second run
go run ./cmd/tester --pipeline all --duration 60

# External pipeline only
go run ./cmd/tester --pipeline fluentbit --duration 30

# Syslog pipeline only
go run ./cmd/tester --pipeline syslog --duration 30
```

**Chaos scenarios** (simulate component failures):

```bash
# Single scenario
go run ./cmd/tester --scenario receiver-down-up --duration 40

# All chaos scenarios
go run ./cmd/tester --scenario all --duration 30
```

Available chaos scenarios:
- `receiver-down-up` — stops receiver1 mid-test, restarts, verifies remaining receivers
- `producer-down-up` — stops producer1 mid-test, restarts, verifies all receivers
- `staggered-receiver-failures` — cascading receiver failures at 10s intervals

### Tester Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--duration` | 60 | Test duration in seconds |
| `--rate` | 50 | Logs per second per producer |
| `--tolerance` | 97 | Minimum completeness percentage |
| `--pipeline` | all | `all`, `fluentbit`, or `syslog` |
| `--scenario` | — | Chaos scenario name or `all` |
| `--compose` | `../docker/docker-compose.yml` | Path to compose file |
| `--output` | `../output` | Output directory |

## Docker Topology

| Container | Role | Host Ports |
|-----------|------|------------|
| `fb-producer-1` | Log generator + FluentBit forward | — |
| `fb-producer-2` | Log generator + FluentBit forward | — |
| `fb-receiver-1` | FluentBit receiver + syslog sender | 24221, 25141, 2021 |
| `fb-receiver-2` | FluentBit receiver + syslog sender | 24222, 25142, 2022 |
| `fb-receiver-3` | FluentBit receiver + syslog sender | 24223, 25143, 2023 |

Internal ports (inside containers): `2020` (FluentBit health API), `24224` (forward input), `2514` (syslog TCP input).

## Configuration

Log generation rate is controlled via the `LOG_RATE` environment variable (default: 50 entries/second). Create a `.env.override` file in the repo root or pass it through Docker Compose.

File rotation occurs every 30 seconds, producing files named `logs_YYYYMMDD_HHMMSS.log`.

## How the Test Harness Works

1. Builds and starts the Docker stack
2. Waits for all containers to report healthy
3. Generates logs for the configured duration
4. Stops producers gracefully (Go app first via `supervisorctl`, then waits for FluentBit to drain buffers)
5. Collects output from bind-mounted `output/` directory
6. Runs verification checks against source truth
7. Tears down the stack and reports results
