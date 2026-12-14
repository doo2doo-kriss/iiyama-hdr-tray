# Publikacja iiyama HDR Tray na GitHubie

## 1. Nowe repozytorium

1. Na GitHubie kliknij `+` → **New repository**.
2. Nazwa: `iiyama-hdr-tray` (lub `iiyama-hdr-tray-unofficial`).
3. Najpierw wybierz **Private**, jeśli chcesz wszystko przetestować przed upublicznieniem. Potem możesz zmienić widoczność na Public.
4. **Nie dodawaj** automatycznego README, .gitignore ani licencji — są już w paczce.
5. Wypakuj folder repozytorium. Najłatwiej opublikować go przez GitHub Desktop: **File → Add local repository → Create a repository here** (jeśli nie ma jeszcze .git), a następnie **Publish repository**. Nie wysyłaj ZIP-a jako pojedynczego pliku — GitHub musi widzieć katalogi i `.github/workflows`.

## 2. Kontrola i budowa

1. Otwórz zakładkę **Actions**; pozwól na workflows, jeśli GitHub o to poprosi.
2. Uruchom **Build Windows beta → Run workflow**.
3. Sprawdź logi kompilacji i pobierz artefakt z exe aplikacji, exe instalatora i SHA256SUMS.txt.
4. Uruchom oba pliki na swoim Windowsie, przetestuj scenariusze z [RELEASE_CHECKLIST.md](RELEASE_CHECKLIST.md).
5. Jeśli workflow się nie powiedzie, **nie publikuj** plików. Najpierw przejrzyj komunikat błędu.

## 3. Wydanie v1.8.1-beta

1. W repozytorium: **Releases → Draft a new release**.
2. Wybierz **Create new tag** `v1.8.1-beta` (z gałęzi main).
3. Tytuł: `iiyama HDR Tray v1.8.1 Beta`.
4. Opisz ograniczenia: **AI-assisted / vibe-coded**, nieoficjalna aplikacja, komenda 0xE9 nieudokumentowana, tylko jeden testowany egzemplarz, pliki niepodpisane. Dodaj link do `AI_DISCLOSURE.md`.
5. Dodaj do sekcji Assets trzy pliki z artefaktu: `IiyamaHDRTray_1.8.1_Setup.exe`, `IiyamaHDRTray.exe`, `SHA256SUMS.txt`.
6. Zaznacz **Set as a pre-release**. Sprawdź treść i dopiero wtedy kliknij **Publish release**.

Po wydaniu warto dodać w ustawieniach repozytorium: Issues, Discussions (opcjonalnie), prywatne zgłaszanie luk oraz zasadę obowiązkowego review zmian w workflow.
