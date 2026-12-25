# iiyama HDR Tray 2.0.0 beta

Nieoficjalna aplikacja dla Windows 11 x64 i monitora **G-Master GOB2701QSC-B1 Titan Falcon**. Wersja eksperymentalna napisana w Ruście z pomocą AI. [Informacja o projekcie](AI_DISCLOSURE.md) · [Historia zmian](CHANGELOG.md)

## Instalacja

1. Otwórz [GitHub Actions](https://github.com/doo2doo-kriss/iiyama-hdr-tray/actions/workflows/build-windows.yml) i wybierz udaną kompilację wersji 2.0.0. Zaloguj się do GitHuba i pobierz archiwum w sekcji Artifacts. [Wcześniejsze wydanie 1.8.1](https://github.com/doo2doo-kriss/iiyama-hdr-tray/releases/tag/v1.8.1-beta) pozostaje dostępne.
2. Wypakuj ZIP. Porównaj wynik polecenia `Get-FileHash .\IiyamaHDRTray_2.0.0_Setup.exe` z SHA256SUMS.txt. Instalator jest niepodpisany. Nie wyłączaj ochrony Windows.
3. Zamknij poprzednią aplikację z zasobnika i uruchom instalator. Wybierz język, folder oraz opcje autostartu i skrótu.
4. Tylko jeśli Twój egzemplarz obsługuje nieudokumentowane polecenie DDC/CI 0xE9, włącz synchronizację w panelu. Pierwsza synchronizacja może od razu zmienić tryb monitora.

## Działanie

Skrót Win + Alt + B przełącza HDR Windows. Program rozpoznaje ekran po ścieżce systemowej i identyfikatorze modelu, bez sprawdzania Hz. Wstrzymuje nowe żądania po otrzymaniu informacji o wygaszeniu. Polecenia wysłanego wcześniej do sterownika nie można anulować.

Karta monitora pokazuje ostatni odczyt. Po zmianie w menu monitora użyj przycisku „Sprawdź monitor”. Dziennik wersji 2 znajduje się w `%LOCALAPPDATA%\IiyamaHDRTray\rust.log`. Trwają testy z VRR i uśpieniem. Szczegóły kompilacji zawiera [README po angielsku](README.md).
