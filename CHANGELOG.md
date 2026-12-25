# Changelog

## v2.0.0-beta — Rust preview

- Native x64 Rust rewrite with a new dark dashboard and status icons.
- Use Windows display paths and model identity instead of the 280 Hz check.
- Gate DDC/CI on session display power and replace background DDC polling with event-driven checks.
- Require fresh opt-in before experimental writes. Hardware validation is incomplete.

## v1.8.1-beta — first public beta candidate

- Added prominent AI-assisted / vibe-coded disclosure to release documentation; no changes to application behavior.

- English is the default language for new installs. Polish can be selected in-app and in the installer.
- Dark one-window Status/Settings UI, simpler tray and About text.
- Native Windows EXE; no PowerShell required during app runtime.
- Packaged source for Inno Setup 7 dark wizard and GitHub Actions build with SHA-256 hashes.
- HDR control remains limited to DDC/CI VCP `0xE9`; no expansion of supported monitors.
- Release status: **beta / experimental**, with no independent audit or broad hardware validation.

