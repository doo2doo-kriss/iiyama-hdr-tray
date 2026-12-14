//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed icons/on.bin
var iconOnData []byte

//go:embed icons/off.bin
var iconOffData []byte

//go:embed icons/warn.bin
var iconWarnData []byte

//go:embed icons/pause.bin
var iconPauseData []byte

//go:embed icons/start.bin
var iconStartData []byte

const (
	menuDashboard = 1010

	menuToggle      = 1001
	menuSettings    = 1002
	menuLog         = 1003
	menuDiagnostics = 1004
	menuFolder      = 1005
	menuStartup     = 1006
	menuAbout       = 1007
	menuExit        = 1008
	btnSave         = 2001
	btnCancel       = 2002
	ctrlWinPoll     = 2101
	ctrlDDCPoll     = 2102
	ctrlResume      = 2103
	ctrlAutostart   = 2104
)

type guiApp struct {
	hwnd, settingsWnd, dashboardWnd, instance uintptr
	dashboardControls                         map[int]uintptr
	dashboardTitleFont, dashboardStatusFont   uintptr
	dashboardHover, settingsHover             int
	dashboardSignature                        string
	settingsDraft                             settings
	settingsAuto                              bool
	settingsLang                              string
	activeTab                                 int
	icons                                     map[string]uintptr
	iconShown                                 string
	tipShown                                  string
	taskbarCreated                            uint32
	settingsControls                          map[int]uintptr
	lastState                                 status
}

var gui *guiApp

func registerWindowClass(name string, cb uintptr) error {
	instance := moduleHandle()
	cursor, _, _ := pLoadCursor.Call(0, 32512) // IDC_ARROW
	wc := wndClass{size: uint32(unsafe.Sizeof(wndClass{})), wndproc: cb, instance: instance, cursor: cursor, className: wstr(name)}
	r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		return fmt.Errorf("RegisterClassEx(%s): %v", name, err)
	}
	return nil
}
func createWindow(class, title string, style uintptr, x, y, w, h int, parent, menu uintptr) uintptr {
	r, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(wstr(class))), uintptr(unsafe.Pointer(wstr(title))), style, uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), uintptr(int32(h)), parent, menu, moduleHandle(), 0)
	return r
}
func createControl(class, text string, x, y, w, h int, style uintptr, parent uintptr, id int) uintptr {
	var cs uintptr = wsChild | wsVisible | style
	ex := uintptr(0)
	if class == "EDIT" {
		ex = wsExClientEdge
	}
	r, _, _ := pCreateWindowEx.Call(ex, uintptr(unsafe.Pointer(wstr(class))), uintptr(unsafe.Pointer(wstr(text))), cs, uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), moduleHandle(), 0)
	if r != 0 {
		font, _, _ := pGetStockObject.Call(17)
		pSendMessage.Call(r, wmSetFont, font, 1)
	}
	return r
}
func formatOnOff(i int) string {
	if i == 1 {
		return L("on")
	}
	if i == 0 {
		return L("off")
	}
	return L("unknown")
}
func (g *guiApp) statusLabel() (string, string) {
	s, en, cfg := prog.snapshot()
	if !en {
		return "pause", "iiyama HDR - " + L("paused")
	}
	old := time.Since(s.at) > time.Duration(max(25_000, cfg.monitorPoll*2+5_000))*time.Millisecond
	if s.kind == "OK" && !old && s.win == s.monitor {
		if s.monitor == 1 {
			return "on", "iiyama HDR - ON"
		}
		if s.monitor == 0 {
			return "off", "iiyama HDR - OFF"
		}
	}
	if s.kind == "START" && !old {
		return "start", "iiyama HDR - " + L("starting")
	}
	return "warn", "iiyama HDR - " + L("checkStatus")
}
func (g *guiApp) updateIcon(force bool) {
	k, tip := g.statusLabel()
	if !force && g.iconShown == k && g.tipShown == tip {
		return
	}
	if notify(g.hwnd, g.icons[k], tip, nimModify) {
		g.iconShown = k
		g.tipShown = tip
	}
}
func (g *guiApp) addIcon() {
	k, tip := g.statusLabel()
	if notify(g.hwnd, g.icons[k], tip, nimAdd) {
		g.iconShown = k
		g.tipShown = tip
	}
}
func (g *guiApp) menu() {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	s, en, cfg := prog.snapshot()
	stale := time.Since(s.at) > time.Duration(max(25_000, cfg.monitorPoll*2+5_000))*time.Millisecond
	text := L("checking")
	switch {
	case !en:
		text = L("paused")
	case s.kind == "OK" && !stale:
		text = L("monitorHDR") + ": " + formatOnOff(s.monitor)
	case s.kind == "MISMATCH" && !stale:
		text = L("mismatch")
	case s.kind == "ERROR":
		text = L("ddcError")
	}
	appendMenu(menu, 0, mfGrayed, text)
	appendMenu(menu, 0, mfGrayed, L("windowsHDR")+": "+formatOnOff(s.win))
	appendMenu(menu, 0, mfSeparator, "")
	appendMenu(menu, menuDashboard, mfString, L("openPanel"))
	if en {
		appendMenu(menu, menuToggle, mfString, L("pauseSync"))
	} else {
		appendMenu(menu, menuToggle, mfString, L("resumeSync"))
	}
	appendMenu(menu, menuSettings, mfString, L("settings"))
	appendMenu(menu, menuLog, mfString, L("openLog"))
	appendMenu(menu, menuDiagnostics, mfString, L("diagnostics"))
	appendMenu(menu, 0, mfSeparator, "")
	flags := uintptr(mfString)
	if hasAutoStart(prog.exePath) {
		flags |= mfChecked
	}
	appendMenu(menu, menuStartup, flags, L("autostart"))
	appendMenu(menu, 0, mfSeparator, "")
	appendMenu(menu, menuAbout, mfString, L("about"))
	appendMenu(menu, menuExit, mfString, L("quit"))
	var pos point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pos)))
	pSetForeground.Call(g.hwnd)
	id, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd|tpmNoNotify, uintptr(pos.x), uintptr(pos.y), 0, g.hwnd, 0)
	g.executeMenu(int(id))
}
func appendMenu(menu uintptr, id int, flags uintptr, text string) {
	pAppendMenu.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(wstr(text))))
}
func (g *guiApp) executeMenu(id int) {
	switch id {
	case menuDashboard:
		g.showDashboard()
	case menuToggle:
		prog.toggle()
	case menuSettings:
		g.showSettings()
	case menuLog:
		if _, e := os.Stat(prog.logPath); os.IsNotExist(e) {
			_ = os.WriteFile(prog.logPath, []byte(""), 0600)
		}
		if e := exec.Command("notepad.exe", prog.logPath).Start(); e != nil {
			messageBox(L("openLog"), e.Error(), mbOK|mbIconWarning)
		}
	case menuDiagnostics:
		g.diagnostics()
	case menuStartup:
		if e := setAutoStart(prog.exePath, !hasAutoStart(prog.exePath)); e != nil {
			messageBox(L("autostart"), e.Error(), mbOK|mbIconWarning)
		}
	case menuAbout:
		messageBox(L("about"), L("aboutMessage"), mbOK|mbIconInfo)
	case menuExit:
		pDestroyWindow.Call(g.hwnd)
	}
}
func (g *guiApp) diagnostics() {
	s, en, cfg := prog.snapshot()
	info := fmt.Sprintf("iiyama HDR Tray %s\n\n%s: %t\n%s: %s\n%s: %s\n%s: %s\n\nWindows poll: %d ms\nDDC poll: %d s\nResume sync: %t\n\n%s: %s\nLog: %s", version, L("sync"), en, L("state"), s.kind, L("windowsHDR"), formatOnOff(s.win), L("monitorHDR"), formatOnOff(s.monitor), cfg.winPoll, cfg.monitorPoll/1000, cfg.afterResume, L("details"), s.details, prog.logPath)
	messageBox(L("diagnostics"), info, mbOK|mbIconInfo)
}
func getControlText(hwnd uintptr) string {
	buf := make([]uint16, 256)
	pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}
func mainWndProc(hwnd, msg, w, l uintptr) (result uintptr) {
	defer func() {
		if r := recover(); r != nil {
			if prog != nil {
				prog.log(fmt.Sprintf("BLAD GUI: %v", r))
			}
			result = 0
		}
	}()
	if gui != nil && gui.taskbarCreated != 0 && msg == uintptr(gui.taskbarCreated) {
		gui.addIcon()
		return 0
	}
	switch msg {
	case wmTray:
		switch l & 0xffff {
		case wmRButtonUp:
			if gui != nil {
				gui.menu()
			}
		case wmLButtonDblClk:
			if gui != nil {
				gui.showDashboard()
			}
		}
		return 0
	case wmDisplayChange, wmSettingChange:
		if prog != nil {
			prog.displayChanged()
		}
		return 0
	case wmPowerBroadcast:
		if prog != nil {
			switch w {
			case pbtSuspend:
				prog.power(true)
			case pbtResumeAutomatic, pbtResumeSuspend:
				prog.power(false)
			}
		}
		return 1
	case wmTimer:
		if gui != nil {
			gui.updateIcon(false)
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if gui != nil {
			removeIcon(hwnd)
			pKillTimer.Call(hwnd, 1)
		}
		if prog != nil {
			prog.stopWorker()
		}
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, w, l)
	return r
}
func runTray(p *program) error {
	gui = &guiApp{instance: moduleHandle(), icons: map[string]uintptr{}}
	if e := registerWindowClass("IiyamaHDRTrayHiddenV15", syscall.NewCallback(mainWndProc)); e != nil {
		return e
	}

	if e := registerWindowClass("IiyamaHDRTrayDashboardV18", syscall.NewCallback(dashWindowProc)); e != nil {
		return e
	}
	gui.hwnd = createWindow("IiyamaHDRTrayHiddenV15", "iiyama HDR Tray", 0, 0, 0, 0, 0, 0, 0)
	if gui.hwnd == 0 {
		return fmt.Errorf("Błąd tworzenia okna komunikatów Windows")
	}
	defer func() {
		for _, i := range gui.icons {
			destroyIcon(i)
		}
	}()
	icons := map[string][]byte{"on": iconOnData, "off": iconOffData, "warn": iconWarnData, "pause": iconPauseData, "start": iconStartData}
	for key, data := range icons {
		icon, e := newIcon(data)
		if e != nil {
			return e
		}
		gui.icons[key] = icon
	}
	msg, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(wstr("TaskbarCreated"))))
	gui.taskbarCreated = uint32(msg)
	gui.addIcon()
	if r, _, _ := pSetTimer.Call(gui.hwnd, 1, 200, 0); r == 0 {
		return fmt.Errorf("Nie można uruchomić timera ikony")
	}
	if p.enabled {
		go p.worker()
	} else {
		close(p.done)
	}
	defer func() {
		p.stopWorker()
		select {
		case <-p.done:
		case <-time.After(1500 * time.Millisecond):
		}
	}()
	var m winMsg
	for {
		n, _, e := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(n) == -1 {
			return fmt.Errorf("GetMessage: %v", e)
		}
		if n == 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}
