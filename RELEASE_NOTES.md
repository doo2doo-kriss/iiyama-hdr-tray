# iiyama HDR Tray v1.8.1 Beta

First public beta of the **unofficial** iiyama HDR Tray utility for Windows 11 x64 and the G-Master GOB2701QSC-B1 Titan Falcon monitor.

**🤖 AI-assisted / vibe-coded:** Most of the implementation was developed with AI assistance, with direction and hands-on tests by a human. It has not been independently code-reviewed or security-audited; please treat this beta as experimental. See [AI_DISCLOSURE.md](AI_DISCLOSURE.md).

**Highlights**
- HDR synchronization with Windows using experimental DDC/CI VCP `0xE9`.
- Native precompiled Windows app; English/Polish, dark UI, system tray, optional startup.
- Manual OSD change protection, backoff/reconnection, resume handling, local logging.
- Dark Inno Setup 7 installer with standard Windows uninstaller.

**Read before installing**
- Not affiliated with iiyama; not supported by the manufacturer.
- VCP `0xE9` is undocumented and was tested on a single monitor unit; do not assume broad compatibility.
- Unsigned binaries; not independently audited. Do not bypass antivirus warnings.
- Beta: reports of install errors or monitor behavior should be filed after removing personal data from logs.
