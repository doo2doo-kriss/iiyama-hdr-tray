# AI-assisted development / Vibe coding disclosure

**This is an AI-assisted, vibe-coded project.** Much of the application source code, installer configuration, and documentation was created with generative AI based on a human project owner’s requests and feedback. The owner has tested the utility on their own monitor and provided bug reports; this is **not** a substitute for professional engineering review, a security audit, or broader hardware compatibility testing.

## What this means for users

- **Code provenance:** AI was substantially involved in writing and revising the source. Please review the public source yourself if you want to understand its behavior; do not assume generated code is correct or secure.
- **Testing:** Reported successful tests are from one user's setup. There has been **no independent audit**, no multi-device certification, and no broad automated end-to-end testing on physical monitors.
- **Hardware risk:** The app sends an **undocumented DDC/CI VCP `0xE9`** command to control HDR, confirmed on one GOB2701QSC-B1 unit. It may behave differently on other firmware or devices.
- **Security:** Binaries are unsigned. If Windows Defender reports a threat, **do not disable protection or whitelist the program** merely because it is an open-source or AI-assisted project. Investigate before running.
- **Official status:** This is an unofficial independent project, not made or endorsed by iiyama.

## Informacja po polsku

**Projekt jest tworzony metodą AI-assisted / vibe coding.** Duża część kodu aplikacji, instalatora i dokumentacji powstała z udziałem generatywnej AI na podstawie wymagań i poprawek zgłaszanych przez człowieka. Autor projektu testował działanie na własnym monitorze, ale **nie wykonano niezależnego przeglądu kodu, audytu bezpieczeństwa ani szerokich testów na różnych egzemplarzach**.

Program wysyła **nieudokumentowaną komendę DDC/CI `0xE9`**. Została sprawdzona na jednym egzemplarzu GOB2701QSC-B1; nie należy zakładać zgodności innych monitorów. Jeśli antywirus ostrzega, nie dodawaj programu do wyjątków bez zbadania przyczyny. Projekt jest nieoficjalny i niezwiązany z firmą iiyama.
