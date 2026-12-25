# Public beta release checklist (v2.0.0-beta)

Before pressing **Publish release**, verify each item on a real Windows 11 x64 system:

- [ ] The Inno Setup 7 installer builds without errors and launches in English on a fresh machine.
- [ ] The installer allows choosing a drive/folder; Polish is available; desktop shortcut and autostart are optional.
- [ ] An upgrade from 1.8/1.8.1 preserves user-selected language, resume preference, and logs and requests new write consent.
- [ ] Uninstall from Windows Installed Apps works and removes the app's autostart value without touching Discord, Steam, BatteryHub, or other startup entries.
- [ ] One and only one iiyama HDR Tray process runs; no PowerShell process is needed.
- [ ] HDR toggles in both directions using Win+Alt+B.
- [ ] Manual HDR changes in monitor OSD do not force a reverse write or crash.
- [ ] Temporary DDC/CI disconnect, FreeSync/VRR, sleep/wake, and unplug/replug do not cause unexpected writes.
- [ ] The app refuses to write when the monitor is not uniquely identified.
- [ ] Windows Defender scan of the Setup EXE and the installed app EXE completes without unresolved alerts; investigate detections instead of whitelisting.
- [ ] Review language text and installer UI on Windows with both Polish and English selected.
- [ ] Check the Actions workflow build, generated SHA256SUMS, and compare the installer EXE hash against downloaded assets.
- [ ] The public README and release description clearly say **AI-assisted / vibe-coded** and link to AI_DISCLOSURE.md; do not imply an independent code audit.
- [ ] Use **Pre-release** and mention: AI-assisted/vibe-coded, unofficial project, one tested monitor unit, undocumented VCP 0xE9, unsigned software, no independent security audit.
- [ ] Confirm the MIT license and artwork distribution rights with the repository owner.

