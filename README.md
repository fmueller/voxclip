# Voxclip

[![CI](https://github.com/fmueller/voxclip/actions/workflows/ci.yml/badge.svg)](https://github.com/fmueller/voxclip/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/fmueller/voxclip)](https://github.com/fmueller/voxclip/blob/main/go.mod)
[![License](https://img.shields.io/github/license/fmueller/voxclip)](https://github.com/fmueller/voxclip/blob/main/LICENSE)

Voxclip is a command-line tool for voice capture and transcription on Linux and macOS. It runs locally with open-source speech models, and the default flow records audio, transcribes it, and copies the result to your clipboard in one command.

## Table of Contents

- [Installation](#installation)
- [Prerequisites](#prerequisites)
- [Quickstart](#quickstart)
- [Commands](#commands)
- [Flags](#flags)
- [Recording Backends](#recording-backends)
- [Troubleshooting](#troubleshooting)
- [Advanced Runtime Details](#advanced-runtime-details)
- [Examples](#examples)
- [Development](#development)

## Installation

Voxclip is installed from release artifacts. There is intentionally no `voxclip install` command.

### Homebrew

```bash
brew tap fmueller/tap
brew install --cask voxclip
```

The cask installs `voxclip` and the bundled whisper runtime. Run `voxclip setup` after install to download a speech model.

### Installer script (recommended)

**Default**

```bash
curl -fsSL https://raw.githubusercontent.com/fmueller/voxclip/main/scripts/install-voxclip.sh | sh
```

**Pinned**

```bash
curl -fsSL https://raw.githubusercontent.com/fmueller/voxclip/main/scripts/install-voxclip.sh | sh -s -- --version vX.Y.Z
```

**Review first**

```bash
curl -fsSL https://raw.githubusercontent.com/fmueller/voxclip/main/scripts/install-voxclip.sh -o install-voxclip.sh
less install-voxclip.sh
sh install-voxclip.sh
```

The installer:

- detects your OS/arch and downloads the matching release archive
- verifies archive integrity with `checksums.txt`
- installs `voxclip` to `~/.local/bin` and whisper runtime to `~/.local/libexec/whisper/whisper-cli`

Installer downloads come from **GitHub Releases assets** for the selected tag. The target machine does not build `whisper.cpp`; the release archive already contains a prebuilt `whisper-cli` binary.

### Manual install from release archive

1. Download the matching archive for your OS/arch from [GitHub Releases](https://github.com/fmueller/voxclip/releases).
2. Extract it and keep this layout intact:

```text
voxclip
libexec/whisper/whisper-cli
```

3. Put `voxclip` on your `PATH` and preserve its relative path to `libexec/whisper/whisper-cli`.

## Prerequisites

Voxclip requires a recording backend to capture audio.

**macOS:**

- `ffmpeg` (required) - install with `brew install ffmpeg`

**Linux** (at least one):

- `pw-record` (PipeWire) - preferred, usually pre-installed on modern distros
- `arecord` (ALSA utils) - fallback (`apt install alsa-utils` / `dnf install alsa-utils`)
- `ffmpeg` - last resort fallback (`apt install ffmpeg` / `dnf install ffmpeg`)

## Quickstart

```bash
voxclip version
voxclip setup
voxclip
```

- `voxclip setup` downloads and verifies the selected model.
- `voxclip` runs the default flow: record -> transcribe -> copy.
- Expected result: transcript prints in the terminal and is copied to your clipboard.

The default flow uses a private temporary directory and cleans it up before printing the transcript. Use `voxclip record` to keep a WAV file. With `--pid-file`, SIGUSR1 stops recording and lets the default flow continue to transcription.

During recording, transcription or copying, Ctrl+C, Ctrl+Z, SIGTERM and SIGHUP cancel the run. Ctrl+Z cancels rather than suspends so the recorder cannot keep capturing audio in the background. A forced kill (SIGKILL) prevents cleanup.

If the clipboard tool refuses the copy, the default flow warns and leaves the transcript on stdout. Use `voxclip transcribe <audio-file> --copy` when a copy failure should return a nonzero exit status.

## Commands

- `voxclip` run the default flow (record -> transcribe -> copy)
- `voxclip record` record audio to WAV
- `voxclip transcribe <audio-file>` transcribe existing audio
- `voxclip devices` list recording devices and backend diagnostics
- `voxclip setup` download and verify model assets

For complete command and flag reference, run `voxclip --help` and `voxclip <command> --help`.

## Flags

Flags are command-scoped. If you pass a flag to a command that does not support it, Voxclip returns an unknown-flag error.

### Default-flow flags (`voxclip`)

- `--model <name|path>` select a model name (tiny, base, small, medium, large-v3) or local model path (default: small on macOS, tiny on Linux)
- `--model-dir <path>` override model storage directory
- `--language <auto|en|de|...>` set transcription language
- `--auto-download` automatically download a missing model
- `--backend <auto|pw-record|arecord|ffmpeg>` choose recording backend
- `--input <selector>` choose input device (for example `:1` on macOS, a PipeWire node ID for `pw-record`, or `hw:1,0` for `arecord`)
- `--input-format <pulse|alsa>` force ffmpeg input format on Linux
- `--copy-empty` copy blank transcripts to clipboard
- `--copy-newline` append a trailing newline to the clipboard text
- `--silence-gate` enable near-silent WAV detection before transcription
- `--silence-threshold-dbfs <value>` set silence-gate threshold
- `--duration <duration>` set fixed recording duration, e.g. `10s`
- `--immediate` start recording immediately
- `--pid-file <path>` write PID to file and wait for SIGUSR1 to stop recording (for toggle-style hotkey workflows); combine with `--duration` as a safety timeout
- `--no-progress` disable spinner/progress indicators
- `--verbose` enable verbose logs
- `--json` output logs in JSON format

### Command-specific flags

- `voxclip record --help` includes recording-only flags such as `--output`.
- `voxclip transcribe --help` includes transcription/copy flags such as `--copy`.
- `voxclip setup --help` includes model setup flags only.
- `voxclip devices --help` has no operational flags.

## Recording Backends

Linux backend order:

1. `pw-record`
2. `arecord`
3. `ffmpeg`

macOS backend:

1. `ffmpeg` (`avfoundation`)

Use `voxclip devices` for diagnostics and `--backend` to force a backend.

If recording starts from the wrong microphone, run `voxclip devices`, find the desired input identifier, and pass it with `--input`:

- **macOS (ffmpeg/avfoundation):** `--input ":1"` or `--input ":2"` (device index)
- **Linux (pw-record):** `--input "42"` (PipeWire node ID from `pw-cli ls Node`)
- **Linux (arecord):** `--input "hw:1,0"` (ALSA PCM device from `arecord -L`)

## Troubleshooting

- No speech detected (`[BLANK_AUDIO]`) -> check mute state, input device, and microphone gain.
- Blank transcript not copied -> use `--copy-empty`.
- Wrong microphone selected -> run `voxclip devices` and set `--input`.
- Near-silent WAV false positives -> debug with `--silence-gate=false`, then tune `--silence-threshold-dbfs`.
- Missing recording backend -> install one of `pw-record`, `arecord`, or `ffmpeg`.
- Clipboard copy on Linux requires either `wl-copy` (Wayland sessions) or `xclip` (X11/XWayland sessions).
- Transcript output to stdout is intentional (for visibility/piping); clipboard copy is an additional convenience, not a replacement.
- Missing whisper runtime -> reinstall an official release so `libexec/whisper/whisper-cli` is present.

## Advanced Runtime Details

Voxclip expects this bundled layout in release archives:

```text
voxclip
libexec/whisper/whisper-cli
```

- Runtime lookup: Voxclip resolves `libexec/whisper/whisper-cli` relative to `voxclip`.
- Model storage (Linux): `$XDG_DATA_HOME/voxclip/models` or `~/.local/share/voxclip/models`
- Model storage (macOS): `~/Library/Application Support/voxclip/models`
- Model storage override: `--model-dir`
- GPU offload depends on how bundled `whisper-cli` is built per platform.
- Portability-first bundles may run CPU-only on some systems.
- If you require GPU acceleration everywhere, ship whisper binaries compiled for your target backend and driver stack.

## Examples

For voice-prompt workflows with terminal coding agents and voice notes, see `examples/README.md`.

## Development

For contributors working on Voxclip source and release tooling.

### Development prerequisites

**Both platforms:**

- Go 1.26+
- `git`

**Building whisper-cli** (optional, for local packaging):

- `cmake` (`brew install cmake` / `apt install cmake` / `dnf install cmake`)

**Optional convenience:**

- [go-task](https://taskfile.dev) (`brew install go-task` / `dnf install go-task`) for `Taskfile.yml` wrappers
- Ubuntu/Debian via apt requires adding Task's repo first:

```bash
curl -1sLf 'https://dl.cloudsmith.io/public/task/task/setup.deb.sh' | sudo -E bash
sudo apt install task
```

After cloning, stage a host-local whisper runtime once:

```bash
task whisper:build
```

Without Task installed:

```bash
./scripts/build-whisper-cli.sh
```

Go toolchain is the source of truth; Taskfile provides convenience wrappers:

```bash
task tidy
task build
task test
task test:integration
task test:e2e
```

### Commit policy

Install the optional local Git hooks with `task hooks:install`. Ordinary commits
must use a Conventional Commit subject followed by a blank line and a
descriptive body that explains intent, context, and non-obvious decisions. Wrap
body lines at 72 characters. Merge, revert, fixup, and squash commits are
exempt from the body requirement.

The e2e test requires a built whisper binary path via `VOXCLIP_E2E_WHISPER_PATH`.
Example:

```bash
task whisper:build
VOXCLIP_E2E_WHISPER_PATH="$(pwd)/packaging/whisper/linux_amd64/whisper-cli" task test:e2e
```

Adjust the whisper path to your host target directory (for example `darwin_arm64` on Apple Silicon).

You can optionally override the model cache location with `VOXCLIP_E2E_MODEL_DIR`.

For release process and packaging details, see `RELEASING.md`.
For user-facing release notes, see `CHANGELOG.md`.
