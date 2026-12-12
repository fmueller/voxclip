# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Ctrl+C, Ctrl+Z, SIGTERM and SIGHUP now cancel active backends and trigger temporary file cleanup. The default flow no longer overwrites recordings saved in the same second.
- Failed transcriptions no longer leave partial text on disk or echo Whisper output in errors. Voxclip now reports `xclip` failures instead of claiming the copy succeeded.
- `examples/vpaste-toggle.sh` no longer exits on first run under `/bin/sh` with `set -e` when the PID file is absent.

### Changed

- Example docs now include explicit macOS permission steps (Microphone, Accessibility, Automation), hotkey conflict guidance, and troubleshooting notes for `vpaste.sh`/`vpaste-toggle.sh`.
- Toggle hotkey docs now describe editing script flags directly instead of using undocumented `VOXCLIP_MODEL` environment configuration.

## [1.1.0] - 2026-03-24

### Added

- Homebrew cask support: `brew tap fmueller/tap && brew install --cask voxclip`.
- `--pid-file` flag for toggle-style keyboard shortcut workflows: press a hotkey to start recording, press again to stop, then transcribe and paste automatically.
- `--duration` now works alongside `--pid-file` as a safety timeout — recording stops on whichever comes first (signal or duration).
- `--copy-newline` flag to append a trailing newline to the clipboard text.
- `vpaste-toggle.sh` example script for binding voxclip to a single toggle hotkey (now includes `--duration 5m` as recommended practice).

### Changed

- Default model is now `tiny` on Linux (was `small`); macOS still defaults to `small`.
- `--model` flag help text now lists available model names.

## [1.0.1] - 2026-02-27

### Fixed

- Bundled whisper-cli no longer crashes with "illegal instruction" on CPUs without AVX/AVX2 support.
- Install script now works on systems where `/bin/sh` is not Bash (e.g., Debian/Ubuntu with dash).
- Install script no longer prints a spurious "parameter not set" error after successful installation.

## [1.0.0] - 2026-02-26

### Added

- Native Go CLI with `voxclip`, `record`, `transcribe`, `devices`, and `setup` commands.
- One-command default flow to record audio, transcribe locally, and copy the transcript to the clipboard.
- `voxclip setup` workflow for model download and verification.
- `voxclip devices` diagnostics for recording backends and audio devices.
- Cross-platform recording backend support (`pw-record`, `arecord`, `ffmpeg` on Linux; `ffmpeg` on macOS).
- `--input` flag selects the recording device across all supported backends.
- Automatic silence detection to skip near-silent audio and reduce hallucinated transcripts.
- Preflight transcription-readiness checks before recording starts.
- Release installer support with OS/arch detection, checksum verification, and optional version pinning.

### Changed

- `--input` flag help text updated with cross-platform examples (macOS, PipeWire, ALSA).
- Flags are now strictly command-scoped; unsupported flags on a command now return an unknown-flag error instead of being silently accepted from inherited global flags.
- Installation is centered on official release artifacts and the installer script.
- Default flow now removes temporary recordings after completion.
- Input device and recording format flags are handled consistently across commands.
- Recording now falls back across implemented backends at runtime; errors are surfaced only after all backend attempts fail.
- PipeWire duration recording no longer depends on `pw-record --duration`; voxclip now stops timed recordings itself for broader version compatibility.
- Release archives now include `THIRD_PARTY_NOTICES.md` to document dependency licenses for redistribution.

[1.1.0]: https://github.com/fmueller/voxclip/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/fmueller/voxclip/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/fmueller/voxclip/releases/tag/v1.0.0
