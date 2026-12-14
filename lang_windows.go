//go:build windows

package main

import "strings"

// Each key has Polish and English labels. No external language resources are required.
var phrases = map[string][2]string{
	"on": {"WŁĄCZONY", "ON"}, "off": {"WYŁĄCZONY", "OFF"}, "unknown": {"Nieznany", "Unknown"},
	"error": {"Błąd", "Error"}, "startupError": {"Błąd uruchamiania", "Startup error"},
	"paused": {"Wstrzymano", "Paused"}, "starting": {"Uruchamianie", "Starting"},
	"checkStatus": {"Sprawdź stan", "Check status"}, "checking": {"Sprawdzanie monitora…", "Checking monitor…"},
	"monitorHDR": {"Monitor HDR", "Monitor HDR"}, "windowsHDR": {"HDR Windows", "Windows HDR"},
	"mismatch": {"Niezgodność HDR", "HDR mismatch"}, "ddcError": {"Błąd komunikacji DDC/CI", "DDC/CI communication error"},
	"openPanel": {"Otwórz panel", "Open dashboard"}, "pauseSync": {"Wstrzymaj synchronizację", "Pause synchronization"},
	"resumeSync": {"Wznów synchronizację", "Resume synchronization"}, "settings": {"Ustawienia", "Settings"},
	"openLog": {"Otwórz log", "Open log"}, "diagnostics": {"Diagnostyka", "Diagnostics"},
	"autostart": {"Uruchamiaj wraz z Windows", "Start with Windows"}, "about": {"O programie", "About"},
	"quit": {"Zakończ", "Exit"}, "sync": {"Synchronizacja", "Synchronization"},
	"state": {"Stan", "State"}, "details": {"Szczegóły", "Details"},
	"statusTab": {"Status", "Status"}, "settingsTab": {"Ustawienia", "Settings"},
	"subtitle":   {"Titan Falcon  •  synchronizacja HDR", "Titan Falcon  •  HDR synchronization"},
	"syncState":  {"STAN SYNCHRONIZACJI", "SYNC STATUS"},
	"hdrEnabled": {"HDR aktywny", "HDR enabled"}, "hdrDisabled": {"HDR wyłączony", "HDR disabled"},
	"inSync":          {"System i monitor są zsynchronizowane", "Windows and monitor are in sync"},
	"manualMismatch":  {"Ręczna zmiana OSD nie jest nadpisywana", "Manual OSD changes are not overridden"},
	"noConnection":    {"Brak połączenia", "No connection"},
	"retrying":        {"Oczekiwanie na komunikację DDC/CI", "Waiting for DDC/CI communication"},
	"checkingMonitor": {"Sprawdzanie monitora", "Checking monitor"},
	"waitingState":    {"Oczekiwanie na potwierdzenie stanu HDR", "Waiting to confirm HDR state"},
	"syncPaused":      {"Synchronizacja jest wstrzymana", "Synchronization is paused"},
	"monitorStatus":   {"Stan monitora przez DDC/CI", "Monitor state via DDC/CI"},
	"systemStatus":    {"Stan HDR systemu", "System HDR state"},
	"noRead":          {"Brak odczytu", "No reading"},
	"pause":           {"Wstrzymaj", "Pause"}, "resume": {"Wznów", "Resume"},
	"viewLog": {"Zobacz log", "View log"}, "support": {"Diagnostyka", "Diagnostics"},
	"winPolling":      {"Sprawdzanie HDR Windows", "Windows HDR check interval"},
	"winPollingHelp":  {"Odczyt stanu HDR systemu", "Poll Windows HDR state"},
	"ddcPolling":      {"Odczyt kontrolny monitora", "Monitor verification interval"},
	"ddcPollingHelp":  {"Nie zmienia częstotliwości zapisów", "Does not increase write frequency"},
	"resumeWake":      {"Synchronizuj po wybudzeniu", "Resync after wake"},
	"language":        {"Język aplikacji", "Application language"},
	"languageValuePL": {"Polski", "Polski"}, "languageValueEN": {"English", "English"},
	"save": {"Zapisz", "Save"}, "cancel": {"Anuluj", "Cancel"},
	"settingsSaved":  {"Zapis ustawień", "Save settings"},
	"autostartError": {"Ustawienia zapisano, ale nie udało się zmienić autostartu:", "Settings saved, but startup could not be updated:"},
	"alreadyRunning": {"Aplikacja jest już uruchomiona (sprawdź zasobnik).", "The application is already running (check the tray)."},
	"anotherSync":    {"Inny synchronizator DDC/CI jest już uruchomiony. Zamknij go przed startem.", "Another DDC/CI synchronizer is running. Close it before starting."},
	"aboutMessage":   {"iiyama HDR Tray 1.8.1\nNieoficjalna aplikacja dla G-Master GOB2701QSC-B1.\nLicencja MIT • Bez powiązań z producentem.", "iiyama HDR Tray 1.8.1\nUnofficial app for G-Master GOB2701QSC-B1.\nMIT License • Not affiliated with the manufacturer."},
	"vcpTitle":       {"Zgoda na nieudokumentowany kod HDR", "Undocumented HDR control consent"},
	"vcpConsent":     {"Ta aplikacja używa nieudokumentowanego kodu DDC/CI 0xE9 do sterowania HDR monitora GOB2701QSC-B1.\n\nUżywaj tylko wtedy, gdy sprawdziłeś, że wartości 0 i 1 poprawnie przełączają HDR na Twoim egzemplarzu.\n\nCzy potwierdzasz wcześniejszy udany test i zgadzasz się na użycie 0xE9?\n\nNie = brak komunikacji DDC/CI.", "This app uses undocumented DDC/CI code 0xE9 to control HDR on the GOB2701QSC-B1.\n\nOnly use it if you have verified that values 0 and 1 safely toggle HDR on your own unit.\n\nDo you confirm a successful prior test and consent to use 0xE9?\n\nNo = no DDC/CI communication."},
}

func textLang(lang, key string) string {
	pair, ok := phrases[key]
	if !ok {
		return key
	}
	if strings.ToLower(lang) == "en" {
		return pair[1]
	}
	return pair[0]
}
func L(key string) string {
	if prog == nil {
		return textLang("en", key)
	}
	_, _, cfg := prog.snapshot()
	return textLang(cfg.lang, key)
}
