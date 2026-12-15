# iiyama HDR Tray

**Unofficial community project · v1.8.1 beta · Windows 11 x64**

[Instrukcja po polsku](README_PL.md) · [AI development disclosure](AI_DISCLOSURE.md) · [Security notes](SECURITY.md) · [Release checklist](RELEASE_CHECKLIST.md)

> **🤖 AI-VIBE-CODED PROJECT.** Much of this application and its installer was generated with AI assistance, guided and tested iteratively by a human project owner. It has **not** undergone independent code review or security auditing. This is experimental software that controls a monitor using an undocumented DDC/CI command. [Read the full disclosure](AI_DISCLOSURE.md).

A small tray utility designed for **iiyama G-Master GOB2701QSC-B1 Titan Falcon**. It watches Windows HDR state and attempts to synchronize the monitor's HDR mode via DDC/CI.

> **Experimental monitor control.** The VCP code `0xE9` (0=off, 1=on) is **undocumented by iiyama**, tested on only one physical unit, and may not work on other revisions or devices. This is **not official iiyama software**. Do not use it with another monitor or without confirming that this model supports the behavior.

## Features

- Synchronizes monitor HDR with Windows HDR (`Win + Alt + B`).
- Native Win32 tray utility, precompiled Go EXE: no PowerShell or browser runtime.
- Single dark dashboard with **Status / Settings** tabs; **English** (default) / **Polski**.
- Manual OSD change protection: if you change the monitor HDR setting yourself, the app does not immediately overwrite it.
- Watchdog/backoff, reconnect after sleep, app startup option, and local rotating logs.
- Target monitor validation by DDC/CI `model(RTK)` and VCP `0x7C=280` or an explicit Windows PnP name match. The DDC/CI value is not the dynamic FreeSync refresh rate.

## Download

[Download the beta installer](https://github.com/doo2doo-kriss/iiyama-hdr-tray/releases/download/v1.8.1-beta/IiyamaHDRTray_1.8.1_Setup.exe) · [Release notes and SHA-256 checksum](https://github.com/doo2doo-kriss/iiyama-hdr-tray/releases/tag/v1.8.1-beta) · [Report a bug](https://github.com/doo2doo-kriss/iiyama-hdr-tray/issues/new?template=bug_report.md)

The release includes:

- `IiyamaHDRTray_1.8.1_Setup.exe` — dark Inno Setup 7 installer, per-user install, optional auto-start.
- `SHA256SUMS.txt` — file hashes to compare with the downloads.

**Do not download an EXE from random mirrors.** Releases should be built from the public source by the included workflow and reviewed before publication.

## Before first use

1. Windows 11 x64, monitor GOB2701QSC-B1 connected, DDC/CI enabled.
2. Confirm that your monitor's **exact unit** is compatible; `0xE9` is an undocumented command. A Yes/No acknowledgement in the app is not a hardware compatibility test.
3. Install using the Setup EXE; the app asks for explicit acknowledgement before enabling writes.
4. Verify `Win + Alt + B` and make sure HDR switches both ways. Test manual OSD changes too.

If the monitor repeatedly disconnects from DDC/CI, shows unexpected behavior, or Windows Defender raises an alert, stop the program. **Never disable antivirus to run it.**

## Development

Requires Go 1.23+ for the application and Inno Setup **7** for the dark installer.

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
New-Item -ItemType Directory -Force dist | Out-Null
go vet ./...
go build -trimpath -ldflags '-H windowsgui -s -w' -o dist/IiyamaHDRTray.exe .
& 'C:\Program Files\Inno Setup 7\ISCC.exe' installer.iss
```

A Windows GitHub Actions build is included in `.github/workflows/build-windows.yml`. The workflow builds the app for inclusion in the dark installer, generates the installer's checksum, and uploads only the installer and checksum. **It does not publish to Releases automatically.** This allows manual review of files and antivirus results before a public release.

## Privacy and uninstall

- No networking, analytics, remote server or updater is implemented in this source.
- Settings and logs: `%LOCALAPPDATA%\IiyamaHDRTray` (logs may contain local paths; review before sharing).
- Autostart: only the `IiyamaHDRTray` value in the current user's Windows Run key.
- The installer adds a standard Windows uninstall entry. Uninstall retains settings/logs for reinstall.
- Unsigned EXE and installer; no independent security audit. An antivirus warning cannot be dismissed as a false positive without investigation.

## Licensing / trademarks

MIT license (see [LICENSE](LICENSE)). Not affiliated with, endorsed by, or supported by **iiyama**. Product and brand names are the property of their respective owners.
