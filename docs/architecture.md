# Host stack architecture

The Linux host-side software across the umbrella and xiao repos: how a
26-byte LoRa frame becomes a live SPA reading, a SQLite row, and a CLI
table, and which component owns what.

## Data flow

```
 field node (xiao-mag-lora firmware)            Linux host
 ┌──────────────────────────────┐      USB     ┌─────────────────────────────────┐
 │ RM3100/MCP9808 (dummy today) │   serial    │  host service (FastAPI, xiao   │
 │ SX1262 ── LoRa 915 MHz ──────┼──(RX node)──┤  src/host/service/server.py)   │
 │ 26 B frames, 1 rec/s         │             │  decode.py (single decoder)    │
 │ heartbeat on same UART       │             │   ├─ SQLite history (REQ-013)  │
 └──────────────────────────────┘             │   ├─ /ws WebSocket fan-out     │
                                              │   ├─ REST: status/health/      │
 control path (reverse):                       │   │        frames/control      │
 SPA button ── POST /api/control ──► type-0x04 config frame ──► node serial ──┘
                                              │
                    SPA (vanilla JS, REQ-014) ┘  and  maglora field client
                    served statically by the service   (Go static binary, REQ-012)
```

## Components

| Component | Repo / path | Role |
|---|---|---|
| `decode.py` | xiao `src/host/` | **Single decoder source of truth.** Streaming 26 B frame scanner (magic `0xA5 0x5A`, CCITT-FALSE CRC, resync), `--selftest` byte-exact vs the worked example. Imported by the service; mirrored by the firmware's `cmd.cpp` parser. |
| Host service | xiao `src/host/service/server.py` | FastAPI + SQLite. Sources: `--port` (real serial), `--replay` (captured JSONL), `--sim` (synthetic node, no hardware). Stores frames + heartbeats (REQ-013), pushes every event over `/ws`, serves the SPA statically, REST: `/api/status`, `/api/health`, `/api/frames`, `POST /api/control`. |
| SPA | xiao `src/host/spa/` | Vanilla JS + WebSocket console (REQ-014): status board, live telemetry, link-health sparkline, control buttons. No build step, no framework. |
| `maglora` field client | umbrella `src/` | Static Go binary (REQ-012 v1), stdlib-only. `status` / `frames` / `tail` (1 Hz poll) / `health` / `control test|sleep|config` / `version`; `--json`. Talks to the service REST API only. |

## Key decisions

- **Python service, Go client.** The service reuses the tested Python
  decoder (one decoder, zero drift); the client is a static binary for
  field-laptop portability (REQ-012). The client deliberately polls at
  1 Hz instead of holding a WebSocket — the node itself produces 1 rec/s.
- **Control frames are spec-conformant.** Control writes type-`0x04`
  config frames with the command id in the `rsvd` byte (offset 5) — not
  `rt`, which the decoder scales ×1000. Single definition:
  xiao `docs/payload_format.md`, "Host control frames".
- **Missing fields are first-class.** The XIAO board has no battery-voltage
  ADC net, so `vbat_pct` is permanently absent on this hardware; SNR/RSSI
  await a raw `GetPacketStatus` SPI read (bench). Every layer renders
  absent fields as `—` rather than guessing.
- **Sim mode is a test fixture.** `--sim` exercises the full stack
  (frames, heartbeats, WS, SPA) with no hardware; CI's smoke test runs it
  and asserts the control guard returns 501 (no serial source).

## Interfaces (contracts)

| Contract | Defined by | Consumed by |
|---|---|---|
| 26 B wire format | xiao `docs/payload_format.md` | firmware codec, `decode.py`, `cmd.cpp` |
| Heartbeat line | firmware `[hb] tx=… rx=… lost=… crc_err=… backlog=… clock=…` | `decode.py` → service → SPA/client |
| REST API | service module docstring + handlers | SPA, `maglora` (fixtures in `src/internal/api/client_test.go` copied from the live sim service) |
| Control actions | `test` \| `sleep` \| `config` → cmd ids 1/2/3 | SPA buttons, `maglora control`, firmware `cmd.cpp` |

## CI (REQ-015)

| Repo | Workflow | Jobs |
|---|---|---|
| xiao | `.github/workflows/ci.yml` | host (decoder self-test, 39 unit tests, `node --check`, service+SPA smoke test in sim) + device (ESP32-S3 build, versioned `dist/` artifacts) |
| umbrella | `.github/workflows/ci.yml` | client (go vet + tests + static binary + versioned artifact) |

Artifacts are versioned by tag (`v*` pushes) or short SHA otherwise.
RadioLib is pinned to tag 7.8.1 — CI caught unpinned-master drift on the
first run (see xiao CHANGELOG 2026-12-16).
