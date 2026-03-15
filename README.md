# grpc-replayer

`grpc-replayer` is a high-throughput Poisson traffic generator for replaying recorded gRPC payloads over the wire.

It is designed for:
- replay pod -> target pod load testing
- realistic inter-arrival timing (Poisson/exponential)
- mTLS identity-based traffic (using replay pod cert/key)
- per-second latency/QPS visibility and end-of-run summary

---

## What this project contains

- `main.go`: replayer binary
- `cmd/grpc-dummy-target/main.go`: lightweight TLS dummy gRPC target for validation
- `main_test.go`: unit tests for takeover/config/target parsing

---

## Request file format

Replay input is a binary stream of repeated records:

`[4B method_name_len][method_name_utf8][4B payload_len][raw_protobuf_bytes]`

The replayer sends raw protobuf bytes directly using a raw gRPC codec (no local proto generation needed).

---

## Quick start (human operator)

### 1) Build

```bash
cd /home/spopuri/tools/grpc-replayer
/tmp/go/bin/go test ./...
/tmp/go/bin/go build -o grpc-replayer .
```

### 2) Run with explicit file + certs

```bash
./grpc-replayer \
  --file /path/to/replay.bin \
  --target lva2-app000021.prod.linkedin.com:28826 \
  --qps 250 \
  --duration 10m \
  --tls \
  --cert /path/to/identity.cert \
  --key /path/to/identity.key \
  --insecure \
  --connections 32 \
  --workers 128
```

### 3) Run in takeover mode (recommended in MC replay pods)

```bash
./grpc-replayer \
  --take-over-mc-replay \
  --target lva2-app000021.prod.linkedin.com:28826 \
  --qps 250 \
  --duration 10m \
  --insecure
```

Takeover mode auto-discovers:
- install root (`/export/content/lid/apps/model-cloud-replay/install`, fallback GRS install)
- replay file (`replay_2gb.bin` preferred, fallback `recorded_requests.bin`)
- client cert/key (`var/identity.cert`, `var/identity.key`)
- optional CA (`var/identity.ca`, `var/identity-ca.crt`, `var/ca.crt`)

You can override with:
- `--mc-install-root`
- `--mc-replay-file`
- `--mc-cert`
- `--mc-key`
- `--mc-ca`

---

## `--target` formats

`--target` accepts:
- `host:port`
- `(host,port)` tuple
- `["host","port"]` tuple-like string

Examples:

```bash
--target lva2-app000021.prod.linkedin.com:28826
--target "(lva2-app000021.prod.linkedin.com,28826)"
--target "[\"lva2-app000021.prod.linkedin.com\",\"28826\"]"
```

All formats are normalized internally to `host:port` before dialing.

---

## Runtime output

Per-second line includes:
- target QPS
- sent/ok/err counts
- p50/p90/p99 latency
- inflight requests
- queue depth
- scheduler blocking and lag metrics

Final summary includes:
- total sent/ok/errors
- error rate
- achieved send/ok QPS
- aggregate latency stats

---

## Dummy target validation

Build dummy target:

```bash
cd /home/spopuri/tools/grpc-replayer
/tmp/go/bin/go build -o /tmp/grpc-dummy-target ./cmd/grpc-dummy-target
```

Run dummy target (TLS):

```bash
/tmp/grpc-dummy-target \
  --addr :28826 \
  --cert /export/content/lid/apps/model-cloud-replay/install/var/identity.cert \
  --key /export/content/lid/apps/model-cloud-replay/install/var/identity.key \
  --require-client-cert
```

With `--require-client-cert`, it logs the presented peer cert subject/issuer/fingerprint so you can verify replay identity.

---

## Development guide

### Prerequisites

- Go toolchain (current environment uses `/tmp/go/bin/go`)
- Kubernetes access for pod validation (if doing in-cluster tests)

### Common dev loop

```bash
cd /home/spopuri/tools/grpc-replayer
/tmp/go/bin/gofmt -w main.go main_test.go cmd/grpc-dummy-target/main.go
/tmp/go/bin/go test ./...
/tmp/go/bin/go build -o grpc-replayer .
```

### Local behavior checks

- Validate CLI/help:
  ```bash
  ./grpc-replayer --help
  ```
- Validate target parsing:
  - `host:port`
  - `(host,port)`
  - `["host","port"]`

### Pod/integration workflow

1. Copy replayer binary to source replay pod.
2. Copy dummy target binary to destination pod.
3. Start dummy target on destination.
4. Run replayer from source with takeover mode and desired QPS sweep.
5. Inspect per-run logs and summary lines.

### Tuning knobs

- `--connections`: more gRPC transport concurrency
- `--workers`: request sender concurrency
- `--queue-capacity`: buffering/backpressure
- `--request-timeout`: per-request timeout

Takeover mode auto-sets aggressive defaults for throughput, but these flags can override them.

