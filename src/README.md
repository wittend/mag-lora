# mag-lora — host-side software (`src/`)

Linux host-side components for the mag-lora project. The Go module
`maglora` lives here; the active field client is `maglora` (REQ-012).

## maglora — field client (REQ-012)

A single **static** binary (Go, stdlib-only, `CGO_ENABLED=0`) for a field
operator's laptop. It talks to the xiao-mag-lora **host service**
(`kicad/xiao-mag-lora/src/host/service/server.py`) over its REST API and
renders node state:

| Command | What it does |
|---|---|
| `maglora status` | node liveness, last contact, clock, vbat/SNR/RSSI |
| `maglora frames [N]` | last N decoded frames (default 20) |
| `maglora tail [--duration D]` | live 1 Hz tail of new frames (Ctrl-C or D to stop) |
| `maglora health` | rx/lost/loss%/crc/backlog + last heartbeat fields |
| `maglora control <test\|sleep\|config>` | sends a type-0x04 config frame (see `docs/payload_format.md`, "Host control frames") |
| `maglora version` | client version |

Flags: `--host` (default `http://127.0.0.1:8077`), `--json` (raw JSON
output), `--timeout` (HTTP timeout).

```sh
# from this repo root:
make client        # -> dist/maglora (static, ~6 MB)
./dist/maglora --host http://10.0.0.20:8077 status
./dist/maglora --host http://10.0.0.20:8077 tail --duration 60s
./dist/maglora --host http://10.0.0.20:8077 control test
```

Design notes:

- **Stdlib only.** No third-party Go modules: security- and
  portability-first per REQ-012, and a boring audit surface. Live tailing
  is a 1 Hz poll of `/api/frames`, not a WebSocket — the node itself
  transmits at 1 Hz, so nothing is lost, and it avoids a WS dependency.
- **Missing fields render as `—`.** The XIAO board has no battery-voltage
  ADC, so `vbat_pct` is permanently `—` on this hardware; SNR/RSSI appear
  once the firmware bench work exposes them (see
  `kicad/xiao-mag-lora/CURRENT_STATUS.md`).
- **Control** writes the 26-byte type-0x04 frame to the node's serial
  port via the host service; the node's response comes back on the same
  LoRa port as any other frame. In service `--sim` mode control returns
  HTTP 501 (no serial source) — the client prints the service's detail.
- **Transient errors in `tail` don't abort** — field networks restart;
  the tail logs and keeps polling.

The wire format (26-byte frames) is specified in
`kicad/xiao-mag-lora/docs/payload_format.md`; the REST contract is the
host service's API (see that service's module docstring).

## Not yet here

- Direct-to-radio backends (talk to a node's LoRa/WiFi/BT without the
  USB host service) — REQ-012's "and/or" scope; the host service is the
  gateway for now.
- Node provisioning (region/channel/keys) and firmware update — next
  client milestones.
