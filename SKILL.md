---
name: grpc-replayer-operator
description: Operate grpc-replayer to send Poisson gRPC replay traffic safely and consistently.
---

# grpc-replayer operator skill

Use this skill to run replay traffic from a replay pod to a target endpoint.

## What this skill should do

- Run `grpc-replayer` with correct flags for the requested load profile.
- Ask for missing required inputs before running.
- Prefer takeover mode in MC replay pods unless user requests otherwise.
- Report command used and high-level outcome.

## Required inputs to ask user

Ask for these before execution if not already provided:

1. Target endpoint (`--target`)
   - Accept:
     - `host:port`
     - `(host,port)`
     - `["host","port"]`
2. Target QPS (`--qps`)
3. Duration (`--duration`)
4. Execution mode:
   - takeover mode (`--take-over-mc-replay`)
   - or explicit file/cert/key mode

If **not** using takeover mode, also ask for:

- replay file path (`--file`)
- TLS mode (`--tls`/`--insecure`)
- cert/key paths (`--cert`, `--key`) when TLS client auth is required

## Recommended command patterns

### Takeover mode (recommended on MC replay pods)

```bash
/home/spopuri/tools/grpc-replayer/grpc-replayer \
  --take-over-mc-replay \
  --target "<host:port or (host,port)>" \
  --qps <QPS> \
  --duration <DURATION> \
  --insecure
```

### Explicit mode

```bash
/home/spopuri/tools/grpc-replayer/grpc-replayer \
  --file <REPLAY_FILE> \
  --target <HOST:PORT> \
  --qps <QPS> \
  --duration <DURATION> \
  --tls \
  --cert <CERT_PATH> \
  --key <KEY_PATH> \
  --insecure
```

## Guardrails

- Keep `--target` explicit. Never auto-guess production targets.
- Do not silently change requested QPS/duration.
- Do not run with missing required inputs.
- Keep errors visible; do not mask failed runs.
- If user asks for a sweep, run each step separately and keep output traceable per step.
