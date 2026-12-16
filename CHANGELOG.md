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

### Changed

- `requirements.md`: added standing rule — maintain each component's
  `CHANGELOG.md` before every Gitea/GitHub commit. (Not committed; see working tree.)
