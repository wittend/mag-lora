# mag-lora — Current Status

**Date:** 2026-11-23 · **Snapshot of:** repo organization + component status, with recommended next steps.
**Last updated:** 2026-12-15 (xiao firmware command parser) — the SPA control buttons (TX test / sleep / config) are now implemented end-to-end: the firmware parses type-0x04 config frames from its USB serial port (command id in the `rsvd` byte; `src/firmware/src/cmd.cpp`, resyncing on the magic like `decode.py`) and answers on the same port — tx-test sends a marked data frame, sleep deep-sleeps 60 s, config is acked. 39/39 host tests, device build green; bench verification still pending the 4 SX1262 control pins. Hardware finding from the doc hunt: the XIAO ESP32-S3 in the Wio-S3 kit has **no battery-voltage ADC net** (`ADC_BAT`/GPIO10 exists only on the -Plus; no VBAT pin), so battery % is not obtainable on this board; SNR/RSSI await a bench-time raw `GetPacketStatus` SPI read (RadioLib 7.x exposes no API). Prior: 2026-12-15 (xiao host service + SPA) — **REQ-013/014 implemented** in `kicad/xiao-mag-lora`: FastAPI host service (`src/host/service/server.py`) with SQLite history, WebSocket live telemetry, status/health/frames REST and a control endpoint, plus a vanilla-JS console (`src/host/spa/`, no build step). Reuses `decode.py` as the single 26 B decoder; `make spa` (live serial) / `make spa-sim` (synthetic node) / `--replay capture.bin` all verified. Prior:
  **2026-11-30 (host-mag-usb U2 fix + routing session):** the **Wio-SX1262
(U2) land pattern was wrong** (authored 6+6 rows / 12.4 mm span) and was rebuilt from
**Seeed's own PADS reference** (`.efoo` in the OPL lib): 8+4 rows, 10.40 mm span,
1.6×0.6 mm pads — Dave's physical measurements of the sibling modules (Wio-S3
16.63×21.75 mm; XIAO-ESP32-S3 21.2×18.7 mm, 2.54 mm XIAO pitch) went in as
verification context. Also fixed a **power-topology bug**: F1 sat on the 5 V side,
feeding 5 V to the Wio VCC (3.6 V max) — now `VBUS→AMS1117→+3.3V{U2 VCC}→F1→+3.3VA`.
GND stitched (0.6/0.3 vias to the B.Cu pour). **All session lessons are persisted**
in `kicad/host-mag-usb/docs/lessons-learned.md` (+ condensed rules in umbrella
`AGENTS.md`) — DRC verification method, Wio-SX1262 12P geometry & source, power
topology, SOT-223 tab trap, konnect/router/zone-fill tooling status, board state
snapshot. The **kicad-tools router is abandoned for this board** (routes onto a
disabled inner layer on 2-layer designs). Board effective clearance is 0.2 mm (KiCad
10 keeps DRC rules in the board file), not the 0.1 assumed from the .kicad_pro.
**Remaining work: 16 nets / 39 pads hand-routed** → DRC 0 → commit + Gerbers.
**Convention:** keep this file current with each commit that changes project state.

## 1. Repository organization

Three git repos, nested:

```
mag-lora/                          ← umbrella repo (this one)
├── src/                           Go module `maglora` (host client — not started)
├── docs/ assets/ contrib/ tests/  umbrella-level material
├── requirements.md                goals / deliverables / constraints / non-goals
├── README.md                      umbrella layout + pointers
└── kicad/                         ← NOT tracked by the umbrella (gitignored)
    ├── README.md                  layout doc for the sub-projects
    ├── xiao-mag-lora/             ← standalone repo (active project)
    ├── wio-mag-lora/              ← standalone repo (production variant; Gitea since 2026-11-27)
    └── host-mag-usb/              ← standalone repo (host receiver; schematic v1 + placed PCB; Gitea since 2026-11-27)
```

| Repo | Remotes | Role |
|---|---|---|
| `mag-lora` (umbrella) | Gitea `dave/mag-lora` · GitHub `wittend/mag-lora` | Shared requirements, cross-cutting docs, future Linux host client |
| `kicad/xiao-mag-lora` | Gitea `dave/xiao-mag-lora` · GitHub `wittend/xiao-mag-lora` | **The active project** — node firmware + host decoder + design docs |
| `kicad/wio-mag-lora` | Gitea `dave/wio-mag-lora` (2026-11-27) | Wio-S3 production variant — requirements + reference assets committed 2026-11-25 |
| `kicad/host-mag-usb` | Gitea `dave/host-mag-usb` (2026-11-27) | Host-side LoRa receiver USB dongle (Phase 3) — schematic v1 (`71d0d83`), PCB layout (`c78d516`), **J1/D1 fixed + nets assigned, DRC-clean** (`acb66c7`) |

The umbrella intentionally does **not** track the sub-project repos (see
`kicad/README.md`); each keeps its own history and remotes.

## 2. Component status

### 2.1 Umbrella (`mag-lora`)
- Scaffold + requirements + layout docs + **`docs/pcb_design_plan.md`**
  (PCB design sketch, 2026-11-25). **Host client not started**
  (`src/go.mod` exists: module `maglora`, Go 1.24).
- `tests/`, `assets/`, `contrib/` are placeholders.

### 2.2 `xiao-mag-lora` (active) — PAUSED since 2026-10-25
Solar-powered P2P LoRa node on XIAO ESP32-S3 + Wio-SX1262 (Kit SKU
113010003, in hand). 26-byte binary frames, 1 rec/s, GNSS clock-only
discipline. US915 §15.247 — **no TX duty cycle** (evidence in `assets/fcc/`).

**Verified on 2026-11-23 (ran locally):**
- ✅ Host unit tests **31/31 pass** (`src/firmware/test/run_host_test.sh`) —
  codec byte-exact vs the documented worked example, ring buffer, seq
  wrap/loss, `$GPRMC`→epoch, CRC/magic rejection.
- ✅ Decoder self-test passes byte-for-byte (`src/host/decode.py --selftest`).
- ✅ Device firmware builds green (PlatformIO, env `wio_s3_lora`), real
  **SX1262 driver active** (RadioLib 7.8.1 jgromes fork), US915 / SF9 /
  125 kHz / 17 dBm.
- ✅ Design docs complete: hardware strategy, BOM, payload spec, calculations,
  PoC bench walkthrough; project-docs lifecycle series in place.

**Done (software for the first 2-node link):** frame codec, sample store,
link layer (seq + gap retransmit), NMEA parser, `Radio` interface + real
SX1262 driver, host JSON decoder, bench `Makefile`
(`build/flashA/flashB/linktest/cap/decode/selftest`).

**2026-11-25 update:** asset reorg for the final design (Wio-S3 docs moved
to the wio sub-project; L76K doc set + RM3100-CB KiCad symbol/footprints
added; all duplicates removed, incl. a reference-design zip from
Jeremy Erhardt). Requirements deltas: prefer off-the-shelf XIAO-series
components; SPA shared with the wio sibling. L76K PCN reviewed:
fix-LED removed only — pin/electrical interface unchanged.

**2026-12-15 update:** host service + SPA (REQ-013/014) implemented in-repo —
FastAPI + SQLite + WebSocket + vanilla-JS console, `make spa` / `make spa-sim`;
verified against sim and replayed captures (frame resync, CRC skip, hb parse).
Decision: the host *service* is Python (boring, reuses the tested decoder); the
REQ-012 field client is Go (static binary) — v1 landed 2026-12-16 (see below).

**2026-12-15 (firmware) update:** serial command parser landed (see header
note) — `src/firmware/include/cmd.hpp` + `src/firmware/src/cmd.cpp`, 8 new
native tests (39/39 total), `docs/payload_format.md` documents the `rsvd`
reuse. Stale SPI-pin comment in `radio_sx1262.hpp` corrected (`xiao_pins.hpp`
is the source of truth).

**2026-12-15/16 (CI) update:** REQ-015 v1 landed — GitHub Actions workflow in
the xiao repo (decoder self-test + host unit tests + SPA check + service/SPA
smoke test in sim + ESP32-S3 device build with versioned `dist/` artifacts).
First CI run exposed a real dependency-drift bug: `lib_deps` referenced
unpinned RadioLib `master`; CI's fresh clone got v8.x (API break), local was
only green via the `.pio` cache — now pinned to tag 7.8.1.

**2026-12-16 (client) update:** REQ-012 v1 — `maglora` field client in
umbrella `src/`: stdlib-only Go, single static binary (`make client` →
`dist/maglora`), commands `status`/`frames`/`tail`/`health`/`control
<test|sleep|config>`/`version` against the xiao host service REST API.
Verified live against the sim service (all commands incl. the 501 control
guard and `--json`). Umbrella CI workflow added (REQ-015): vet + tests +
static artifact to `dist/`. Not yet in scope: direct-to-radio backends,
provisioning (region/channel/keys), firmware update.

**2026-12-16 (docs) update:** all four repos now carry MkDocs + Material
sites (`mkdocs.yml` + `docs/` + `.readthedocs.yaml`; builds verified):
umbrella (new `index.md`, `architecture.md`, progress log 002), xiao (new
`index.md`, `architecture.md`, `development.md`; completion report §2–§6
filled with evidence; progress report 002), host-mag-usb (`index.md`),
wio-mag-lora (`index.md`, new README, `software_requirements.md` →
`docs/`). Standing rule in `AGENTS.md`: docs stay current with every
state-changing commit.

**Open / blocking:**
- 🔶 **The one remaining unknown for the bench:** the 4 SX1262 **control
  pins** (CS/DIO1/BUSY/RST) in `include/xiao_pins.hpp` are `[BENCH-VERIFY]`
  best-guesses (SPI D8/D9/D10 confirmed). Firmware prints the pin map +
  `begin: OK/FAIL` at boot — fix path is a one-line edit per pin.
- **Not started:** real RM3100 + MCP9808 sensor reads (dummy sample today),
  GNSS on-device verification, WiFi/BLE provisioning (off in normal op),
  field node (solar + LiFePO4 + PVC enclosure), range evaluation.
  (SPA + history storage live in the xiao repo — 2026-12-15; CI v1 green on
  GitHub Actions + REQ-012 client v1 — 2026-12-16.)
- 🏗️ **KiCad project scaffolded** (`kicad/xiao-carrier`, KiCad 10, 5 subsystem
  sheets, lib tables) — schematic capture not started. Footprint gap: **L76K
  (109100021) not in the OPL library**; XIAO ESP32-S3 + Wio-SX1262 available
  there. Teardown decisions D1/D5 may reshape scope before capture.
- 160 MB on disk is the gitignored `.pio` toolchain cache, not source.

### 2.3 `wio-mag-lora` (production variant)
Initial commit 2026-11-25 (`6b2fefd`); **Gitea remote `dave/wio-mag-lora` pushed 2026-11-27.** Requirements +
software requirements + reference assets (incl. the official Seeed Wio-S3
KiCad package) are committed. This is the home of the Wio-S3 production
form factor; xiao remains the active bench/PoC path.

### 2.4 `host-mag-usb` (host receiver, Phase 3) — new 2026-11-26
Standalone sub-repo (`fb08706`; **Gitea `dave/host-mag-usb` pushed 2026-11-27**). Seeded from Dave's
`USBStick-MagExtender` project (July 2026, USB/I2C magnetometer extender
power-rail skeleton: USB-C VBUS → AMS1117-3.3, ferrite bead, LEDs) —
renamed to `host-mag-usb` and brought into the project. Vendor USB-C/ESD
component libs retained (2sayle template origin, no upstream LICENSE —
noted in its README). **Q1 (interop surface) answered 2026-11-26** —
`docs/magusb_interop.md`: Option A — the dongle emulates the Pololu USB-I²C
adapter (115200 CDC-ACM) + RM3100 (0x20) + MCP9808, so stock mag-usb,
mag-recorder, and gmag_webui run **unmodified**; fallback B (patch mag-usb)
with a dongle input backend; bench path C (host-side JSONL relay) first.
**Q2 decided 2026-11-26: ESP32-S3** (in-field config via WiFi + node parity);
**Q4 decided: RX-only v1** (TX kept for future re-provisioning);
**Q3 decided 2026-11-26: IPEX + whip (or IPEX→SMA pigtail)** — the module's own IPEX connector satisfies this.

**Schematic v1 — generated + verified 2026-11-26** (`71d0d83`), **hardened 2026-11-27**
(`d325de2`, `02c2a3b`): `tools/gen_schematic.py` writes the full `.kicad_sch` (25
components, 15 embedded lib symbols) from a declarative per-component pin-map;
netlist export matches `docs/dongle_design.md` on every net. 2026-11-27 work:
- **U1 pin map verified** (all 12 signal pads + 3V3 + EN + 21 hidden GNDs)
  cross-checked against the stock `RF_Module:ESP32-S3-MINI-1` symbol; Espressif
  datasheet cross-check still open (JS-gated fetch).
- **R7 10 kΩ RFSW pulldown added** — found while verifying: RF_SW needs HIGH
  for RX (Seeed datasheet) but sits on GPIO3, an S3 boot-strapping pin (HIGH
  at reset = download mode). Pulldown = safe boot; firmware drives HIGH.
- **Footprints assigned** for all 25 components. U1 sourced from a
  community library (VanceVagell/kv4p-ht, Espressif.pretty) and cross-
  verified pad-for-pad against a second source (abhishekxece,
  64/65 exact; pad 61 = thermal); its courtyard was trimmed to the module
  body with the antenna keep-out kept as a silk outline; one decorative
  custom corner pad dropped from the 3×3 thermal array.
- **U2 footprint rewritten** to classic KiCad format (the 20260206 version
  with `footprint_text` broke konnect's IPC parser).
- **PCB placed + DRC-clean** (konnect, explicit coordinates): **48×30 mm
  2-layer, single-sided assembly** — all 25 parts front (Dave's requirement;
  4 layers rejected, bottom stays a clean GND pour). J1 USB-C left edge,
  power chain in the J1–U1 column, U1 S3-MINI-1 center (antenna strip to the
  top edge), SPI resistors in the 1.85 mm U1–U2 gap, U2 LoRa right edge,
  bottom band = TPs + SW1 + LED + C4 (opposite the antenna zone).
  `score_placement` 100, zero courtyard overlaps. **DRC: 0 errors** — fixes:
  U2 pads 1.4×1.05 @ 1.27 pitch (0.22 mm gaps, no mask bridges); D1 local
  clearance 0.1 / mask margin 0.05 (vendor BGA 0.1461 mm DN/DP spacing);
  J1 courtyard X ±7.0 (vendor cable-bend conservatism); U1 courtyard ±7.25
  with antenna keep-out as silk. Full layout map in the sub-repo
  `docs/dongle_design.md` §9.
ERC residual benign: 31 `pin_not_connected` = intentional NCs; 82
`endpoint_off_grid` (cosmetic); 2 `footprint_link_issues` (CLI lib-table
resolution).
**PCB state 2026-11-28** (`acb66c7`): nets assigned via konnect
`update_pcb_from_schematic` (`differing_footprints: replace`) — 23
footprints updated, J1/D1 replaced, 137 pads netted, 0 conflicts; J1
re-rotated to the left edge (Feather-verified 2.92 mm inset, rot 270).
**2026-11-30 (this session):** U2 footprint rebuilt from Seeed's PADS reference
(§7 item 2 of the sub-repo design doc); power-topology bug fixed (F1 after the
LDO, Wio VCC on the 3.3 V rail); GND pads vias-stitched to the B.Cu pour;
routing via `kicad-tools route --preserve-existing` (kicad-tools 17-tool suite +
KiDiff + kikit installed this session). No module-body F.Cu keep-outs (S3-MINI-1
has center GND/thermal pads that must pour-via; B.Cu GND under bodies is a net
positive) — F.Cu-under-module is a pre-fab visual check. **Next:** finish the
remaining nets → DRC-clean (verify with `grep -c '^\['`) → commit + Gerbers.

KiCad 10 gotchas learned while building the generator (worth keeping):
- embedded `lib_symbols` names must be **qualified** (`Device:C`) to match the
  instance `lib_id` — bare names break pad resolution;
- `(italic)` must live inside `(font …)`, not at the `(effects …)` level;
- the pin's `(at)` point **is** the connection point, and symbol local Y is UP —
  sheet coords = `(inst_x + px, inst_y − py)`;
- embedded **alias** symbols (`(extends …)`) don't resolve pins — reference the
  base symbol (U3 uses `Regulator_Linear:AP1117-15`, value `AMS1117-3.3`);
- reference numbering must be per-family sequences from 1 (no unnumbered refs)
  or the sheet carries annotation errors; power symbols need unique `#PWRn` refs.

## 3. Recommended next steps

**A. Prove the link (highest value, unblocks everything else):**
1. Flash + bench the 2-node link: `make build && make flashA PORTA=… &&
   make flashB PORTB=… && make linktest PORTB=…` (in `kicad/xiao-mag-lora`).
2. Resolve the 4 control pins if `begin: FAIL` — read the real pins off the
   Wio-SX1262-for-XIAO board (datasheet PDF p.6 in `assets/`), edit
   `include/xiao_pins.hpp`, reflash. Gate details in `docs/poc_walkthrough.md`.
3. Confirm: receiver heartbeat `rx=↑ lost=0`, JSON on stdout, gap detection
   by separating the nodes.

**B. Then, in order:**
4. Wire the real sensor (RM3100 magnetometer + MCP9808 temperature, I2C) —
   replace the dummy `read_sample()`.
5. Verify L76K GNSS lock + clock discipline on-device.
6. WiFi/BLE provisioning mode (REQ-010).
7. ~~Start the Linux host client + SPA in the umbrella `src/` (REQ-012…014)~~ —
   SPA + history done **in the xiao repo** 2026-12-15 (Python service); REQ-012
   `maglora` field client v1 landed 2026-12-16 (static Go binary, see update
   above). Remaining REQ-012: direct-to-radio backends, provisioning
   (region/channel/keys), firmware update.
8. Field node: solar + LiFePO4 + PVC enclosure (REQ-008/009), incl. the
   P1-Pro power-wiring teardown (Q5).
9. Range evaluation to the ≤1 km LoS target (REQ-017).

**C. PCB design (plan: `docs/pcb_design_plan.md`):**
10. Phase 1: xiao carrier v1 — KiCad project scaffolded (`kicad/xiao-carrier`);
    run the P1 teardown (checklist in xiao `docs/`), then schematic capture.
11. Phase 2: wio carrier (production form factor) — port the
    power/RF/sensor/GNSS blocks onto the Wio-S3 connector.
12. Phase 3: host receiver — `kicad/host-mag-usb`: Q1–Q4 all decided (Option A
    interop, ESP32-S3, IPEX+whip, RX-only v1); **schematic v1 generated +
    netlist-verified** (`71d0d83`); **PCB v1 laid out, J1/D1 identities fixed,
    full netlist assigned, DRC-clean 2026-11-28** (`acb66c7`). Next: routing +
    Gerbers. First interop test: bench a host-side JSONL relay against
    mag-recorder.

**D. Housekeeping:**
13. ~~Create Gitea remotes for `wio-mag-lora` / `host-mag-usb`~~ — **done 2026-11-27** (both
    pushed; see §1 table). GitHub mirrors: open, on request.
13a. Add GitHub mirrors (`wittend/*`) for wio + host-mag-usb — parity with xiao, if wanted.
14. ~~Add CI to the xiao repo (REQ-015)~~ — **v1 landed 2026-12-15** (GitHub
    Actions: decoder self-test + host unit tests + service/SPA smoke test +
    device build with versioned `dist/` artifacts); umbrella CI added 2026-12-16 for the
    field client (static binary artifact). Remaining: a Gitea runner.
15. ~~Fill in the completion-report evidence (sections 3–4) in
    `kicad/xiao-mag-lora/project-docs/02-completion-report.md`~~ — **filled
    to current state 2026-12-16** (host-side REQs with evidence; bench REQs
    stay TBD until the bench closes them).

**E. Push policy:** umbrella + xiao pushed to both remotes (Gitea + GitHub);
wio-mag-lora + host-mag-usb to Gitea. Keep pushing as work lands.
