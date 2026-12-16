# mag-lora — agent context (personal, not shared)

Auto-loaded pi context file. Standing preferences and tooling notes for
working in this project tree.

## KiCad tooling — use the `konnect` MCP for PCB design work

Dave (2026-11-27): the **konnect** MCP server is available and should be
used when working on KiCad **PCB designs** in this project — preferred over
hand-editing `.kicad_pcb` s-expressions or kicad-cli alone.

- It's toolset-based: only `project` + `config` are loaded by default.
  Load what you need per task, e.g. for host-mag-usb PCB layout:
  `pcb_components` (place/repair footprints), `pcb_board` (outline/zones),
  `pcb_routing` (traces/vias/pours), `placement` (auto-placement),
  `verification` (DRC/design rules), `pcb_export` (Gerber/BOM/P&P).
- Other useful toolsets: `sch_components`/`sch_wiring`/`sch_batch`
  (schematic capture), `sch_export` (ERC, netlist, live-PCB sync),
  `sch_analysis`, `library` (author symbols/footprints), `integration`
  (Freerouting auto-routing, JLCPCB parts DB).
- Unload toolsets when done to keep context small.
- Plain `kicad-cli` via bash remains fine for quick one-off checks
  (`sch export netlist`, `pcb drc`) and for the xiao repo, which predates
  this note.
- Project layout context lives in `kicad/README.md` and
  `CURRENT_STATUS.md` (keep the latter current with each commit).

## Standing rules

- `CURRENT_STATUS.md` (umbrella) must be updated with each commit that
  changes project state.
- **Docs stay current** (Dave, 2026-12-16): every repo has a MkDocs site
  (`mkdocs.yml` + `docs/` + `.readthedocs.yaml`). A commit that changes
  project state must update the matching docs: `CURRENT_STATUS.md`,
  `CHANGELOG.md`, and — where the change alters behaviour, interfaces, or
  requirement status — the relevant `docs/` pages and the xiao
  `project-docs/` series (progress report + completion-report traceability
  matrix). Docs are part of the deliverable, not an afterthought.
- No pushes to Gitea/GitHub without explicit approval per push batch.
- Boring, standard tooling; C++ firmware; ESP32-S3; PlatformIO.
- Sub-project repos under `kicad/` are standalone git repos (gitignored
  from the umbrella) — each with Gitea `dave/*` remotes.

## KiCad PCB workflow — verified lessons (2026-11-30, do not re-learn)

Full detail: `kicad/host-mag-usb/docs/lessons-learned.md`. The non-negotiables:

- **DRC verification:** kicad-cli DRC report lines start with `[rule]:`, NEVER
  `ERROR`. Count violations with `grep -c '^\[' report` — `grep '^ERROR'` is a
  silent false-negative. `--exit-code-violations` exits 0 even with violations.
  Sanity-check the checker against a known-bad file before trusting a 0.
- **kicad-tools router is BROKEN on 2-layer boards** (routes onto disabled
  In3.Cu). Hand-route via Python segment-block scripts + kicad-cli DRC loop.
  `kicad-tools stitch` (GND vias), `drc`, `net-status`, `footprint-diff` are fine.
- **kicad-cli pcb zone fill: not available headless in KiCad 10.**
- **No F.Cu keepout under module bodies** — centre GND/thermal pads must reach
  the pour via vias. B.Cu GND under modules is standard.
- **After any konnect MCP batch edit:** DRC + spot-check pad nets vs schematic
  netlist (it once scrambled 40/53 nets).
- **Wio-SX1262 12P land pattern:** 1.27 mm pitch, 8+4 rows, 10.40 mm span,
  1.6×0.6 mm pads (source: Seeed PADS reference `.efoo` in OPL). NOT the 2.54 mm
  XIAO analysis. See lessons file + `WioSX1262_12P-1.27.kicad_mod`.
- **SOT-223-3_TabPin2 tab = pin 2 (VOUT on LDOs)** — verify tab net assignment;
  a tab on the wrong net silently shorts the rail.
- **Power topology (host-mag-usb):** VBUS→LDO→+3.3V→F1→+3.3VA (MCU SPI rail).
  Ferrite AFTER the LDO, never on the 5 V side.
- Before any footprint of an unobtainable module: find the manufacturer's
  PADS/land-pattern file — it beats the datasheet PDF.
