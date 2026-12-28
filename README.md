# Thunder 2.4 — Windows x64 Audio DSP Enhancer

A lightweight, open-source Windows audio enhancer built on **Equalizer APO** with original C DSP engines for **IEMs, earbuds, earphones, soundbars, and speakers**.

## Download
Go to [**Releases → v2.4**](../../releases/latest) and download **`Thunder-2.4-GitHub-Ready.zip`**.

## Features
- **Instant Live Dynamic Mode** — Continuously adapts bass, loudness, and 4× peak limiting in real time during playback (no 60-second wait). Includes **Punch** and **Gentle** profiles for earphones/IEMs.
- **Dedicated Profiles** — `Game`, `Movie`, `Music`, `Voice`, `Auto`, `IEM`, and `Personalize` (custom EQ).
- **Upgraded Virtual Stereo (`Thunder241Virtual.dll`)** — Side-projected binaural crossfeed + 4-tap micro-room reflections with flat mono vocal response and stereo-linked soft-knee limiting.
- **Clean Dark UI** — Minimal Windows desktop interface with built-in **Setup Guide** (`SETUP_GUIDE.txt`) covering IEMs, earbuds, earphones, soundbars, and speakers.
- **Offline WAV Tester (`ThunderRender.exe`)** — Drag & drop any 16/24/32-bit PCM `.wav` to preview processing without changing Windows audio.
- **Safe Backups & Rollback** — Automatically backs up `config.txt` (rotates latest 10 backups). Click the top-left power button to remove Thunder from an output.

## Quick Start
1. Extract the zip into a new folder and run `Thunder.exe`.
2. If Equalizer APO is missing, allow setup — Thunder automatically fetches the official **Equalizer APO x64 1.4.2** installer from SourceForge and verifies its SHA-256 checksum.
3. Select the same playback device in Windows Sound settings and Thunder, start at **low volume**, pick a profile, and click **Apply mix**.
4. Open **Settings → Setup Guide** (or read `SETUP_GUIDE.txt`) for device-specific settings.

## Third-Party Dependency
Requires [Equalizer APO](https://sourceforge.net/projects/equalizerapo/) (GPL, not bundled; downloaded directly from official SourceForge only if missing).

## Security & Notes
- Windows Defender scan report: see `SECURITY_SCAN_REPORT.txt` (**no threats found**).
- File integrity checksums: see `SHA256SUMS.txt`.
- **Unsigned Beta Notice:** `Thunder.exe` is unsigned — Windows SmartScreen may show an "Unknown publisher" prompt on first launch.
- Always start at **low playback volume** before clicking **Apply mix**.

## License
Original Thunder code and DSP engines are released under the **MIT License** (see `LICENSE`), provided "as is" without warranty.
