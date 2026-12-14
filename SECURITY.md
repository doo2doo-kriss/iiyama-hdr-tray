# Security policy (beta)

**AI-assisted / vibe-coded software:** Much of the source and installer was AI-generated with human direction and testing on one device. The code has not been independently reviewed or security-audited. AI generation is not a security guarantee. See [AI_DISCLOSURE.md](AI_DISCLOSURE.md).

**This is an experimental utility that sends an undocumented DDC/CI write to a physical monitor.** The command `0xE9` was verified on one GOB2701QSC-B1 unit. There is no guarantee of compatibility with any other hardware/firmware revision.

- Do not use the utility on other monitor models or without verified device compatibility.
- Do not bypass Microsoft Defender, add antivirus exclusions, or run the app as administrator just to silence an alert.
- Releases should be reproducibly built from public sources, accompanied by SHA-256 checksums, and scanned before public publication.
- No network protocol, remote access, account access, telemetry, or auto-updater is implemented in this source tree.
- Settings and logs are stored under `%LOCALAPPDATA%\IiyamaHDRTray`. Check logs before attaching them to public issues; they may include user paths or device details.
- There has been no independent security audit, no signed release, and no broad hardware compatibility test.

When GitHub private vulnerability reporting is enabled, report security issues privately under Security → Report a vulnerability. Until then, do not publish personal information, exploit details, or log files publicly. You may instead contact the repository owner privately.
