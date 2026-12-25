# iiyama HDR Tray 2.0.0 beta

[Polski](README_PL.md) · [AI disclosure](AI_DISCLOSURE.md) · [Changelog](CHANGELOG.md)

Unofficial Rust rewrite of doo2doo-kriss/iiyama-hdr-tray for Windows 11 x64. Unofficial, unsigned, experimental. See AI_DISCLOSURE.md for the original project's disclosure. The original owner's testing does not validate this rewrite.

## Installation

Sign in to GitHub and download the installer ZIP from Artifacts on a successful [Windows build](https://github.com/doo2doo-kriss/iiyama-hdr-tray/actions/workflows/build-windows.yml). Extract the ZIP and compare the installer SHA-256 with SHA256SUMS.txt. [Previous release 1.8.1](https://github.com/doo2doo-kriss/iiyama-hdr-tray/releases/tag/v1.8.1-beta) is still available.

Exit the previous tray utility first. Run IiyamaHDRTray_2.0.0_Setup.exe. Select Enable sync only on a verified GOB2701QSC-B1 with DDC/CI enabled. This allows undocumented 0xE9 writes (0/1) including an initial sync. Pause before manually changing monitor modes. The language switch is the bottom settings row. Startup uses the current executable path and replaces the previous IiyamaHDRTray Run value only if selected. Keep the executable in place. Settings and logs are stored in %LOCALAPPDATA%/IiyamaHDRTray (rust.ini, accepted-v2, rust.log).

Windows is polled every 850 or 2500 ms when active. Only unique non-cloned IVM7665/7666 targets with matching model labels and RTK capabilities qualify. No rate check. The dashboard shows the last panel reading. Check monitor refreshes it without forcing a write. No periodic DDC polling. Reads retry twice on failure. A write attempt is never automatically repeated for the same event. Power notifications block new requests while dimmed/off or suspended. An already running driver call cannot be cancelled.

## Development

Build with Rust stable x86_64-pc-windows-msvc, MSVC and Windows 10/11 SDK. Run cargo test --offline and cargo build --release --offline. Copy target/release/IiyamaHDRTray.exe to dist, then compile installer.iss with Inno Setup 7 if available. Run ignored preview, native_session and hardware_read tests individually in separate processes. hardware_read requires the target awake and reads DDC/CI.

Before release, verify HDR in both directions under VRR, manual OSD changes, sleep and resume, display timeout for at least 5 minutes, duplicate monitors, tray recovery and installer upgrades. Compare disconnect sounds with the app fully exited. No physical HDR writes, long-duration sleep tests, performance benchmarks or manual upgrade tests from 1.8.1 have been completed.

