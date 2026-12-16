# mag-lora

A remote sensor for gathering magnetometer data from the PNI RM-3100-CM
via LoRa RF signalling, interoperable with the HAMSCI Personal Space
Weather Station and similar projects. This is the **umbrella** project:
shared requirements, cross-cutting design docs, and the Linux host-side
software.

## Contents

| Page | What it covers |
|---|---|
| [Host stack architecture](architecture.md) | Node → serial → host service → SPA / field-client data flow, components, decisions |
| [PCB design plan](pcb_design_plan.md) | Three-phase hardware plan: xiao carrier → wio carrier → host USB receiver |
| [Progress log](progress/002-2026-12-16.md) | Dated umbrella progress entries (append-only) |

## Sub-projects (standalone repos under `kicad/`)

| Sub-project | Path | Status | Docs |
|---|---|---|---|
| **xiao-mag-lora** | `kicad/xiao-mag-lora/` | **Active.** Solar-powered P2P LoRa telemetry node: XIAO ESP32-S3 + Wio-SX1262, C++/PlatformIO firmware, 26 B frame codec, host service + SPA | `kicad/xiao-mag-lora/docs/` |
| wio-mag-lora | `kicad/wio-mag-lora/` | Dormant. Earlier Wio-S3 integrated-module exploration | `kicad/wio-mag-lora/docs/` |
| host-mag-usb | `kicad/host-mag-usb/` | Dormant (phase 3). Host-side USB LoRa receiver dongle; schematic + PCB laid out | `kicad/host-mag-usb/docs/` |

Each sub-project carries its own `mkdocs.yml` + `.readthedocs.yaml` and can
be published as an independent Read the Docs site; this umbrella site covers
cross-cutting material only.

## Where the requirements live

- [`requirements.md`](https://github.com/wittend/mag-lora/blob/main/requirements.md)
  (repo root) — project-wide REQ-001…REQ-018, constraints, non-goals, and
  standing rules (including the changelog rule).
- Each sub-project's `project-docs/` (xiao) or `requirements/` (others) —
  the formal per-project series.

## Status snapshot

See `CURRENT_STATUS.md` at the repo root — updated with every commit that
changes project state. Latest: firmware PoC + host stack (service, SPA,
field client v1) complete and CI-green; first 2-node bench link test
pending hardware pin verification.
