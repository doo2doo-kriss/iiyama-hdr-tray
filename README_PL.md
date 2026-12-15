# iiyama HDR Tray

**Nieoficjalny projekt społecznościowy · v1.8.1 beta · Windows 11 x64**

[English README](README.md) · [Informacja o użyciu AI](AI_DISCLOSURE.md) · [Bezpieczeństwo](SECURITY.md) · [Lista kontroli przed publikacją](RELEASE_CHECKLIST.md)

> **🤖 PROJEKT AI VIBE-CODED.** Znaczna część kodu aplikacji i instalatora powstała z pomocą AI, według wskazówek człowieka i z jego testami na własnym sprzęcie. Kod **nie przeszedł niezależnego przeglądu ani audytu bezpieczeństwa**. To eksperymentalne oprogramowanie sterujące monitorem za pomocą nieudokumentowanej komendy DDC/CI. [Szczegóły](AI_DISCLOSURE.md).

Mała aplikacja do zasobnika Windows, przygotowana dla monitora **iiyama G-Master GOB2701QSC-B1 Titan Falcon**. Sprawdza HDR Windows i synchronizuje tryb HDR monitora przez DDC/CI.

> **Ostrzeżenie:** sterowanie używa **nieudokumentowanego** kodu VCP `0xE9` (0=off, 1=on). Potwierdzono go na jednym egzemplarzu. Nie jest to oficjalne oprogramowanie iiyamy. Nie zakładaj zgodności innych modeli lub wersji sprzętowych.

## Funkcje

- Synchronizacja z `Win + Alt + B` oraz ustawieniami HDR Windows.
- Natywny program Win32 z ikoną w zasobniku, bez PowerShella w tle.
- Jeden ciemny panel Status / Ustawienia, angielski domyślnie, język polski do wyboru.
- Ochrona ręcznych zmian w menu monitora, ponowne wykrywanie, watchdog i obsługa wybudzania.
- Identyfikacja monitora przez `model(RTK)` i VCP `0x7C=280` lub dokładną nazwę PnP; **280 nie jest bieżącą liczbą Hz FreeSync**.

## Pobieranie i instalacja

[Pobierz instalator bety](https://github.com/doo2doo-kriss/iiyama-hdr-tray/releases/download/v1.8.1-beta/IiyamaHDRTray_1.8.1_Setup.exe) · [Opis wydania i suma SHA-256](https://github.com/doo2doo-kriss/iiyama-hdr-tray/releases/tag/v1.8.1-beta) · [Zgłoś błąd](https://github.com/doo2doo-kriss/iiyama-hdr-tray/issues/new?template=bug_report.md)

Wydanie zawiera:

- `IiyamaHDRTray_1.8.1_Setup.exe` — klasyczny ciemny instalator Inno Setup 7 z wyborem katalogu i autostartu.
- `SHA256SUMS.txt` — sumy kontrolne plików.

Przed pierwszym użyciem **potwierdź zgodność swojego egzemplarza monitora**. Samo kliknięcie „Tak” na pytanie w aplikacji nie dowodzi kompatybilności. Włącz DDC/CI w monitorze, sprawdź przełączanie w obie strony i ręczną zmianę HDR. Przy nietypowym zachowaniu monitora zatrzymaj program.

Jeżeli Windows Defender wykryje zagrożenie, **nie dodawaj wyjątku** — zatrzymaj instalację i zbadaj powód.

## Budowanie i publikacja

Do kompilacji: Go 1.23+ i Inno Setup **7**. Workflow w `.github/workflows/build-windows.yml` buduje aplikację na potrzeby instalatora, a do pobrania udostępnia wyłącznie instalator i jego sumę SHA-256. Po kontroli artefaktów utwórz wydanie **Pre-release**. Workflow nie publikuje plików automatycznie.

Zobacz [GITHUB_PUBLISH_PL.md](GITHUB_PUBLISH_PL.md), jeśli zakładasz pierwsze repozytorium.

## Dane i bezpieczeństwo

- Ustawienia/logi: `%LOCALAPPDATA%\IiyamaHDRTray`.
- Autostart: tylko wpis `IiyamaHDRTray` w Run bieżącego użytkownika.
- Brak funkcji sieciowych i telemetrii w tym kodzie.
- Po odinstalowaniu logi i ustawienia pozostają do ewentualnego ponownego użycia.
- Program i instalator nie mają podpisu cyfrowego ani niezależnego audytu bezpieczeństwa.

Licencja: [MIT](LICENSE). Projekt nie jest powiązany z producentem iiyama.
