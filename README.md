# Thunder 2.5 — Windows x64 Audio DSP Enhancer

A lightweight, open-source Windows audio enhancer built on **Equalizer APO** with original C DSP engines for **IEMs, earbuds, earphones, soundbars, and speakers**.

## Download
Go to [**Releases → v2.5**](../../releases/latest) and download **`Thunder-2.5-PreampFix.zip`**.

## What's New in 2.5
- **Equalizer APO `-6 dB` Preamp Auto-Detect & 1-Click Fix** — Equalizer APO installs with `Preamp: -6 dB` by default, which cuts system volume in half. Thunder 2.5 detects negative preamps outside Thunder's managed blocks, shows an inline clickable warning, and restores `Preamp: 0 dB` with a timestamped backup (leaves Thunder's own EQ preamp untouched).
- **Backup Rotation** — Keeps the latest 10 `config.txt.wave-*.bak` backups instead of growing indefinitely.
- **23/23 Go unit tests passing** (including `TestFindAndNeutralizeNegativePreamp`).

## Features
- **Instant Live Dynamic Mode** — Continuously adapts bass, loudness, and 4× peak limiting in real time during playback (no 60-second wait). Includes **Punch** and **Gentle** profiles for earphones/IEMs.
- **Per-Device Profiles** — Separate `Device:` blocks inside Equalizer APO's `config.txt`, so switching between IEMs and speakers in Windows automatically applies the right profile (once both devices are enabled in Equalizer APO).
- **Dedicated Profiles** — `Game`, `Movie`, `Music`, `Voice`, `Auto`, `IEM`, and `Personalize` (custom EQ).
- **Upgraded Virtual Stereo (`Thunder241Virtual.dll`)** — Side-projected binaural crossfeed + 4-tap micro-room reflections with flat mono vocal response and stereo-linked soft-knee limiting.
- **Clean Dark UI** — Minimal Windows desktop interface with built-in **Setup Guide** (`SETUP_GUIDE.txt`) covering IEMs, earbuds, earphones, soundbars, and speakers.
- **Offline WAV Tester (`ThunderRender.exe`)** — Drag & drop any 16/24/32-bit PCM `.wav` to preview processing without changing Windows audio.
- **Safe Backups & Rollback** — Click the top-left power button to remove Thunder from an output.

## Latency (Lookahead at 48 kHz)
- **Game mode:** `0 ms` extra lookahead
- **Virtual Stereo:** `0 ms` extra lookahead
- **Movie / Music / Voice / Auto / IEM:** `~1 ms` lookahead (peak limiting)
- **Live Dynamic:** `~3.3 ms` lookahead (`3 ms + 16 samples` for 4× peak limiting)
*(On top of standard Windows / Equalizer APO shared-mode audio latency.)*

## Quick Start
1. Extract the zip into a new folder and run `Thunder.exe`.
2. If Equalizer APO is missing, allow setup — Thunder automatically fetches the official **Equalizer APO x64 1.4.2** installer from SourceForge and verifies its SHA-256 checksum.
3. Select the same playback device in Windows Sound settings and Thunder, start at **low volume**, pick a profile, and click **Apply mix**.
4. If Thunder shows a negative preamp warning (`Preamp: -6 dB`), click it to restore full volume safely.
5. Open **Settings → Setup Guide** (or read `SETUP_GUIDE.txt`) for device-specific settings.

## Third-Party Dependency
Requires [Equalizer APO](https://sourceforge.net/projects/equalizerapo/) (GPL, not bundled; downloaded directly from official SourceForge only if missing).

## Security & Notes
- Windows Defender scan report: see `SECURITY_SCAN_REPORT.txt` (**no threats found**).
- File integrity checksums: see `SHA256SUMS.txt`.
- **Unsigned Beta Notice:** `Thunder.exe` is unsigned — Windows SmartScreen or Windows 11 Smart App Control (if enabled) may block/warn on unsigned apps. Full Go + C source code is right here in this repository.
- Always start at **low playback volume** before clicking **Apply mix**.

## License
Original Thunder code and DSP engines are released under the **MIT License** (see `LICENSE`), provided "as is" without warranty.
