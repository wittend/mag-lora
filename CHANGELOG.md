# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial project scaffold.
- `CURRENT_STATUS.md`: recorded the xiao host service + SPA completion
  (REQ-013/014, 2026-12-15) and the Python-service decision.
- `kicad/xiao-mag-lora`: firmware serial command parser (type-0x04 config
  frames, cmd id in the `rsvd` byte) — the SPA control buttons (TX test /
  sleep / config) are now implemented end-to-end; 39/39 host tests, device
  build green. Hardware finding: the XIAO ESP32-S3 in the Wio-S3 kit has no
  battery-voltage ADC net, so battery % is not obtainable on this board.
- `kicad/xiao-mag-lora`: CI v1 (REQ-015) — GitHub Actions workflow running
  the decoder self-test, firmware host unit tests, service/SPA smoke test
  (sim), and the ESP32-S3 device build with versioned `dist/` artifacts.
- REQ-012 **field client** v1: `maglora`, a static single-binary Go CLI in
  `src/` (module `maglora`, stdlib-only, `CGO_ENABLED=0`). Talks to the xiao
  host service over its REST API: `status`, `frames`, `tail` (1 Hz poll),
  `health`, `control <test|sleep|config>`, `version`; `--json` output, `—`
  for fields the node doesn't report (vbat on this board, SNR/RSSI pre-
  bench). Umbrella `Makefile` (`client`/`client-test`/`dist`) and a second
  CI workflow (`.github/workflows/ci.yml`) vet/test the module and upload a
  versioned static artifact to `dist/`. Not yet in scope: direct-to-radio
  backends, provisioning, firmware update.
- **Documentation system**: MkDocs + Material sites for all four repos
  (`mkdocs.yml` + `docs/` + `.readthedocs.yaml` + `docs/requirements.txt`,
  all builds verified). New pages: umbrella `docs/index.md` + `docs/
  architecture.md` (host stack) + `docs/progress/002-2026-12-16.md`;
  xiao `docs/index.md` + `architecture.md` + `development.md`;
  host-mag-usb `docs/index.md`; wio-mag-lora `docs/index.md` + new
  `README.md` (`software_requirements.md` moved into `docs/`). Xiao
  completion report §2–§6 filled with current evidence; progress reports
  appended (xiao 01-002, umbrella docs/progress 002). Standing rule added
  to `AGENTS.md`: docs stay current with every state-changing commit.

### Changed

- `requirements.md`: added standing rule — maintain each component's
  `CHANGELOG.md` before every Gitea/GitHub commit. (Not committed; see working tree.)
