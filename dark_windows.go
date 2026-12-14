//go:build windows

package main

import (
	"fmt"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

// Native GDI interface: no embedded browser, web renderer, network or extra process.
// Only the two top-level windows are painted; the background HDR engine is unchanged.
var (
	pCreateFont             = gdi32.NewProc("CreateFontW")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pDrawText               = user32.NewProc("DrawTextW")
	pFillRect               = user32.NewProc("FillRect")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pDwmSetWindowAttribute  = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	pSetCursor              = user32.NewProc("SetCursor")
)

const (
	wmPaint      = 0x000F
	wmEraseBkgnd = 0x0014
	wmLButtonUp  = 0x0202
	wmMouseMove  = 0x0200
	wmSetCursor  = 0x0020
	dtSingle     = 0x20
	dtCenter     = 0x1
	dtVCenter    = 0x4
	srccopy      = 0x00CC0020
)

type uiRect struct{ left, top, right, bottom int32 }
type paintStruct struct {
	hdc                uintptr
	erase              int32
	rect               uiRect
	restore, incUpdate int32
	reserved           [32]byte
}
type darkPalette struct{ bg, card, cardSoft, border, text, subtle, accent, green, blue, amber, red uint32 }

var ui = darkPalette{
	bg: rgb(11, 15, 23), card: rgb(22, 29, 42), cardSoft: rgb(28, 38, 53), border: rgb(48, 61, 79),
	text: rgb(241, 246, 252), subtle: rgb(148, 162, 183), accent: rgb(82, 222, 193),
	green: rgb(79, 217, 154), blue: rgb(105, 161, 255), amber: rgb(255, 191, 98), red: rgb(255, 123, 123),
}

func rgb(r, g, b byte) uint32 { return uint32(r) | uint32(g)<<8 | uint32(b)<<16 }

var uiFonts map[int]uintptr

func makeFont(height, weight int) uintptr {
	r, _, _ := pCreateFont.Call(uintptr(uint32(int32(-height))), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wstr("Segoe UI"))))
	return r
}
func uiFont(sz, weight int) uintptr {
	if uiFonts == nil {
		uiFonts = make(map[int]uintptr)
	}
	key := sz*1000 + weight
	if f, ok := uiFonts[key]; ok {
		return f
	}
	f := makeFont(sz, weight)
	uiFonts[key] = f
	return f
}
func darkTitle(hwnd uintptr) {
	yes := int32(1)
	pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&yes)), unsafe.Sizeof(yes))
}
func fill(dc uintptr, r uiRect, c uint32) {
	b, _, _ := pCreateSolidBrush.Call(uintptr(c))
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
	pDeleteObject.Call(b)
}
func rounded(dc uintptr, r uiRect, radius int, c, border uint32) {
	brush, _, _ := pCreateSolidBrush.Call(uintptr(c))
	pen, _, _ := pCreatePen.Call(0, 1, uintptr(border))
	oldBrush, _, _ := pSelectObject.Call(dc, brush)
	oldPen, _, _ := pSelectObject.Call(dc, pen)
	pRoundRect.Call(dc, uintptr(r.left), uintptr(r.top), uintptr(r.right), uintptr(r.bottom), uintptr(radius), uintptr(radius))
	pSelectObject.Call(dc, oldBrush)
	pSelectObject.Call(dc, oldPen)
	pDeleteObject.Call(brush)
	pDeleteObject.Call(pen)
}
func txt(dc uintptr, text string, r uiRect, sz, weight int, color uint32, center bool) {
	t := syscall.StringToUTF16(text)
	if len(t) < 2 {
		return
	}
	f := uiFont(sz, weight)
	old, _, _ := pSelectObject.Call(dc, f)
	pSetTextColor.Call(dc, uintptr(color))
	pSetBkMode.Call(dc, 1)
	flags := uintptr(dtSingle | dtVCenter)
	if center {
		flags |= dtCenter
	}
	pDrawText.Call(dc, uintptr(unsafe.Pointer(&t[0])), uintptr(len(t)-1), uintptr(unsafe.Pointer(&r)), flags)
	pSelectObject.Call(dc, old)
}
func rect(x, y, w, h int) uiRect { return uiRect{int32(x), int32(y), int32(x + w), int32(y + h)} }
func hit(r uiRect, x, y int) bool {
	return int32(x) >= r.left && int32(x) < r.right && int32(y) >= r.top && int32(y) < r.bottom
}
func mousePoint(l uintptr) (int, int) {
	return int(int16(uint16(l & 0xffff))), int(int16(uint16((l >> 16) & 0xffff)))
}
func redraw(hwnd uintptr) {
	if hwnd != 0 {
		pInvalidateRect.Call(hwnd, 0, 0)
	}
}
func drawFrame(hwnd uintptr, draw func(uintptr, int, int)) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var cr uiRect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	w, h := int(cr.right), int(cr.bottom)
	if w < 1 || h < 1 {
		return
	}
	dc, _, _ := pCreateCompatibleDC.Call(hdc)
	if dc == 0 {
		draw(hdc, w, h)
		return
	}
	defer pDeleteDC.Call(dc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	if bmp == 0 {
		draw(hdc, w, h)
		return
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	draw(dc, w, h)
	pBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), dc, 0, 0, srccopy)
	pSelectObject.Call(dc, old)
	pDeleteObject.Call(bmp)
}
func button(dc uintptr, id, hover int, r uiRect, label string, primary bool) {
	bg, border, fg := ui.cardSoft, ui.border, ui.text
	if primary {
		bg = rgb(31, 119, 108)
		border = rgb(51, 164, 143)
	}
	if hover == id {
		if primary {
			bg = rgb(42, 148, 132)
		} else {
			bg = rgb(42, 56, 74)
		}
	}
	rounded(dc, r, 14, bg, border)
	txt(dc, label, r, 14, 600, fg, true)
}
func drawHead(dc uintptr, w int, tab int) {
	fill(dc, rect(0, 0, w, 800), ui.bg)
	rounded(dc, rect(26, 21, 48, 48), 16, rgb(25, 94, 92), rgb(45, 133, 126))
	txt(dc, "H", rect(26, 21, 48, 48), 27, 700, ui.accent, true)
	txt(dc, "iiyama HDR Tray", rect(88, 19, w-245, 39), 25, 700, ui.text, false)
	txt(dc, L("subtitle"), rect(89, 58, w-215, 23), 13, 400, ui.subtle, false)
	rounded(dc, rect(w-117, 29, 91, 29), 13, ui.cardSoft, ui.border)
	txt(dc, "v1.8", rect(w-117, 29, 91, 29), 12, 700, ui.accent, true)
	// The two pages are always inside the SAME native top-level window.
	tabs := []struct {
		x     int
		title string
	}{{26, L("statusTab")}, {174, L("settingsTab")}}
	for i, t := range tabs {
		col, edge, fg := ui.bg, ui.border, ui.subtle
		if i == tab {
			col, edge, fg = ui.cardSoft, ui.accent, ui.text
		}
		rounded(dc, rect(t.x, 101, 135, 40), 14, col, edge)
		txt(dc, t.title, rect(t.x, 101, 135, 40), 15, 600, fg, true)
	}
}
func dashState(s status, en bool, stale bool) (string, string, uint32) {
	switch {
	case !en:
		return L("paused"), L("syncPaused"), ui.subtle
	case s.kind == "OK" && !stale && s.win == s.monitor && s.monitor == 1:
		return L("hdrEnabled"), L("inSync"), ui.green
	case s.kind == "OK" && !stale && s.win == s.monitor && s.monitor == 0:
		return L("hdrDisabled"), L("inSync"), ui.blue
	case s.kind == "MISMATCH" && !stale:
		return L("mismatch"), L("manualMismatch"), ui.amber
	case s.kind == "ERROR" || stale:
		return L("noConnection"), L("retrying"), ui.amber
	default:
		return L("checkingMonitor"), L("waitingState"), ui.subtle
	}
}
func (g *guiApp) showDashboard() { g.openPanel(0) }
func (g *guiApp) showSettings()  { g.openPanel(1) }
func (g *guiApp) openPanel(tab int) {
	if g.dashboardWnd != 0 {
		g.switchTab(tab)
		pShowWindow.Call(g.dashboardWnd, swShow)
		pSetForeground.Call(g.dashboardWnd)
		return
	}
	g.activeTab = tab
	if tab == 1 {
		g.resetDraft()
	}
	hwnd := createWindow("IiyamaHDRTrayDashboardV18", "iiyama HDR Tray", wsCaption|wsSysmenu|wsVisible|wsMinimizebox, 230, 110, 762, 711, 0, 0)
	if hwnd == 0 {
		messageBox("iiyama HDR Tray", L("noConnection"), mbOK|mbIconWarning)
		return
	}
	g.dashboardWnd = hwnd
	g.dashboardSignature = ""
	darkTitle(hwnd)
	pSetTimer.Call(hwnd, 3, 400, 0)
	redraw(hwnd)
	pSetForeground.Call(hwnd)
}
func (g *guiApp) resetDraft() {
	_, _, cfg := prog.snapshot()
	g.settingsDraft = cfg
	g.settingsLang = cfg.lang
	g.settingsAuto = hasAutoStart(prog.exePath)
}
func (g *guiApp) switchTab(tab int) {
	if tab == 1 && g.activeTab != 1 {
		g.resetDraft()
	}
	g.activeTab = tab
	g.dashboardHover = 0
	g.settingsHover = 0
	redraw(g.dashboardWnd)
}
func (g *guiApp) drawDashboard(dc uintptr, w, h int) {
	drawHead(dc, w, 0)
	s, en, cfg := prog.snapshot()
	stale := time.Since(s.at) > time.Duration(max(25_000, cfg.monitorPoll*2+5_000))*time.Millisecond
	name, detail, color := dashState(s, en, stale)
	rounded(dc, rect(26, 165, w-52, 139), 20, ui.card, ui.border)
	txt(dc, L("syncState"), rect(48, 182, w-170, 19), 11, 700, ui.subtle, false)
	txt(dc, name, rect(48, 211, w-170, 44), 29, 700, color, false)
	txt(dc, detail, rect(48, 266, w-165, 22), 13, 400, ui.subtle, false)
	rounded(dc, rect(w-102, 204, 49, 49), 24, color, color)
	indicator := "✓"
	if s.kind == "MISMATCH" || s.kind == "ERROR" || stale {
		indicator = "!"
	}
	txt(dc, indicator, rect(w-102, 204, 49, 49), 21, 700, ui.bg, true)
	gap := 18
	cardW := (w - 52 - gap) / 2
	rounded(dc, rect(26, 320, cardW, 148), 20, ui.card, ui.border)
	rounded(dc, rect(26+cardW+gap, 320, cardW, 148), 20, ui.card, ui.border)
	txt(dc, L("windowsHDR"), rect(48, 337, cardW-40, 25), 12, 700, ui.subtle, false)
	txt(dc, L("monitorHDR"), rect(48+cardW+gap, 337, cardW-40, 25), 12, 700, ui.subtle, false)
	winText, winColor := L("unknown"), ui.amber
	if s.win == 1 {
		winText, winColor = L("on"), ui.green
	} else if s.win == 0 {
		winText, winColor = L("off"), ui.blue
	}
	monText, monColor := L("unknown"), ui.amber
	if s.monitor == 1 {
		monText, monColor = L("on"), ui.green
	} else if s.monitor == 0 {
		monText, monColor = L("off"), ui.blue
	}
	if stale || s.kind == "ERROR" {
		monText, monColor = L("noRead"), ui.amber
	}
	txt(dc, winText, rect(48, 374, cardW-40, 44), 22, 700, winColor, false)
	txt(dc, monText, rect(48+cardW+gap, 374, cardW-40, 44), 22, 700, monColor, false)
	txt(dc, L("systemStatus"), rect(48, 437, cardW-40, 18), 11, 400, ui.subtle, false)
	txt(dc, L("monitorStatus"), rect(48+cardW+gap, 437, cardW-40, 18), 11, 400, ui.subtle, false)
	first := L("pauseSync")
	if !en {
		first = L("resumeSync")
	}
	bw := (w - 52 - 28) / 3
	button(dc, 1, g.dashboardHover, rect(26, 495, bw, 51), first, true)
	button(dc, 2, g.dashboardHover, rect(26+bw+14, 495, bw, 51), L("viewLog"), false)
	button(dc, 3, g.dashboardHover, rect(26+2*(bw+14), 495, bw, 51), L("diagnostics"), false)
	txt(dc, "G-Master GOB2701QSC-B1  •  DDC/CI", rect(27, 574, w-54, 26), 12, 400, ui.subtle, false)
}
func switchDraw(dc uintptr, r uiRect, on bool) {
	c := rgb(73, 81, 98)
	if on {
		c = rgb(39, 155, 128)
	}
	rounded(dc, r, 29, c, c)
	x := int(r.left) + 5
	if on {
		x = int(r.right) - 26
	}
	rounded(dc, rect(x, int(r.top)+5, 20, 20), 19, ui.text, ui.text)
}
func (g *guiApp) drawSettings(dc uintptr, w, h int) {
	drawHead(dc, w, 1)
	lang := g.settingsLang
	tl := func(key string) string { return textLang(lang, key) }
	rounded(dc, rect(26, 161, w-52, 84), 18, ui.card, ui.border)
	txt(dc, tl("winPolling"), rect(48, 170, 430, 27), 16, 600, ui.text, false)
	txt(dc, tl("winPollingHelp"), rect(48, 204, 410, 20), 12, 400, ui.subtle, false)
	txt(dc, strconv.Itoa(g.settingsDraft.winPoll)+" ms", rect(w-199, 183, 112, 32), 17, 700, ui.accent, true)
	button(dc, 1, g.settingsHover, rect(w-78, 174, 35, 34), "+", false)
	button(dc, 2, g.settingsHover, rect(w-242, 174, 35, 34), "−", false)
	rounded(dc, rect(26, 255, w-52, 84), 18, ui.card, ui.border)
	txt(dc, tl("ddcPolling"), rect(48, 264, 430, 27), 16, 600, ui.text, false)
	txt(dc, tl("ddcPollingHelp"), rect(48, 298, 410, 20), 12, 400, ui.subtle, false)
	txt(dc, strconv.Itoa(g.settingsDraft.monitorPoll/1000)+" s", rect(w-199, 277, 112, 32), 17, 700, ui.accent, true)
	button(dc, 3, g.settingsHover, rect(w-78, 268, 35, 34), "+", false)
	button(dc, 4, g.settingsHover, rect(w-242, 268, 35, 34), "−", false)
	rounded(dc, rect(26, 349, w-52, 58), 17, ui.card, ui.border)
	txt(dc, tl("resumeWake"), rect(48, 360, w-200, 36), 16, 600, ui.text, false)
	switchDraw(dc, rect(w-103, 363, 56, 30), g.settingsDraft.afterResume)
	rounded(dc, rect(26, 417, w-52, 58), 17, ui.card, ui.border)
	txt(dc, tl("autostart"), rect(48, 428, w-200, 36), 16, 600, ui.text, false)
	switchDraw(dc, rect(w-103, 431, 56, 30), g.settingsAuto)
	rounded(dc, rect(26, 485, w-52, 58), 17, ui.card, ui.border)
	txt(dc, tl("language"), rect(48, 496, w-280, 36), 16, 600, ui.text, false)
	curLang := "Polski"
	if lang == "en" {
		curLang = "English"
	}
	button(dc, 7, g.settingsHover, rect(w-206, 496, 157, 36), curLang, false)
	button(dc, 9, g.settingsHover, rect(w-282, 573, 112, 43), tl("cancel"), false)
	button(dc, 8, g.settingsHover, rect(w-153, 573, 127, 43), tl("save"), true)
}
func panelHit(x, y, w int, tab int) int {
	if hit(rect(26, 101, 135, 40), x, y) {
		return 101
	}
	if hit(rect(174, 101, 135, 40), x, y) {
		return 102
	}
	if tab == 0 {
		bw := (w - 52 - 28) / 3
		if hit(rect(26, 495, bw, 51), x, y) {
			return 1
		}
		if hit(rect(26+bw+14, 495, bw, 51), x, y) {
			return 2
		}
		if hit(rect(26+2*(bw+14), 495, bw, 51), x, y) {
			return 3
		}
		return 0
	}
	hits := []struct {
		id int
		r  uiRect
	}{
		{1, rect(w-78, 174, 35, 34)}, {2, rect(w-242, 174, 35, 34)},
		{3, rect(w-78, 268, 35, 34)}, {4, rect(w-242, 268, 35, 34)},
		{5, rect(26, 349, w-52, 58)}, {6, rect(26, 417, w-52, 58)},
		{7, rect(26, 485, w-52, 58)}, {8, rect(w-153, 573, 127, 43)},
		{9, rect(w-282, 573, 112, 43)},
	}
	for _, v := range hits {
		if hit(v.r, x, y) {
			return v.id
		}
	}
	return 0
}
func (g *guiApp) applySettings() {
	cfg := g.settingsDraft
	cfg.lang = g.settingsLang
	if err := saveSettings(prog.dataDir, cfg); err != nil {
		messageBox(L("settingsSaved"), err.Error(), mbOK|mbIconError)
		return
	}
	if err := setAutoStart(prog.exePath, g.settingsAuto); err != nil {
		messageBox(L("autostart"), L("autostartError")+"\n"+err.Error(), mbOK|mbIconWarning)
	}
	prog.mu.Lock()
	prog.config = cfg
	prog.displayEvent = true
	prog.mu.Unlock()
	prog.signal()
	prog.log(fmt.Sprintf("SETTINGS: language=%s, Windows=%dms, DDC=%ds, wake=%t", cfg.lang, cfg.winPoll, cfg.monitorPoll/1000, cfg.afterResume))
	g.switchTab(0)
}
func (g *guiApp) handlePanelClick(hitID int) {
	if hitID == 101 {
		g.switchTab(0)
		return
	}
	if hitID == 102 {
		g.switchTab(1)
		return
	}
	if g.activeTab == 0 {
		switch hitID {
		case 1:
			prog.toggle()
		case 2:
			g.executeMenu(menuLog)
		case 3:
			g.diagnostics()
		}
		redraw(g.dashboardWnd)
		return
	}
	switch hitID {
	case 1:
		if g.settingsDraft.winPoll < 3000 {
			g.settingsDraft.winPoll += 50
		}
	case 2:
		if g.settingsDraft.winPoll > 500 {
			g.settingsDraft.winPoll -= 50
		}
	case 3:
		if g.settingsDraft.monitorPoll < 60000 {
			g.settingsDraft.monitorPoll += 1000
		}
	case 4:
		if g.settingsDraft.monitorPoll > 10000 {
			g.settingsDraft.monitorPoll -= 1000
		}
	case 5:
		g.settingsDraft.afterResume = !g.settingsDraft.afterResume
	case 6:
		g.settingsAuto = !g.settingsAuto
	case 7:
		if g.settingsLang == "en" {
			g.settingsLang = "pl"
		} else {
			g.settingsLang = "en"
		}
	case 8:
		g.applySettings()
	case 9:
		g.switchTab(0)
	}
	redraw(g.dashboardWnd)
}
func (g *guiApp) dashboardChanged() bool {
	s, en, cfg := prog.snapshot()
	stale := time.Since(s.at) > time.Duration(max(25_000, cfg.monitorPoll*2+5_000))*time.Millisecond
	signature := fmt.Sprintf("%s|%d|%d|%t|%t|%s", s.kind, s.win, s.monitor, en, stale, s.at.Format(time.RFC3339Nano))
	if signature == g.dashboardSignature {
		return false
	}
	g.dashboardSignature = signature
	return true
}
func dashWindowProc(hwnd, msg, w, l uintptr) uintptr {
	switch msg {
	case wmPaint:
		drawFrame(hwnd, func(dc uintptr, width, height int) {
			if gui != nil {
				if gui.activeTab == 0 {
					gui.drawDashboard(dc, width, height)
				} else {
					gui.drawSettings(dc, width, height)
				}
			}
		})
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseMove:
		if gui != nil {
			x, y := mousePoint(l)
			var cr uiRect
			pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
			n := panelHit(x, y, int(cr.right), gui.activeTab)
			if gui.activeTab == 0 {
				if gui.dashboardHover != n {
					gui.dashboardHover = n
					redraw(hwnd)
				}
			} else {
				if gui.settingsHover != n {
					gui.settingsHover = n
					redraw(hwnd)
				}
			}
		}
		return 0
	case wmLButtonUp:
		if gui != nil {
			x, y := mousePoint(l)
			var cr uiRect
			pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
			gui.handlePanelClick(panelHit(x, y, int(cr.right), gui.activeTab))
		}
		return 0
	case wmTimer:
		if gui != nil && gui.activeTab == 0 && gui.dashboardChanged() {
			redraw(hwnd)
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pKillTimer.Call(hwnd, 3)
		if gui != nil {
			gui.dashboardWnd = 0
			gui.activeTab = 0
			gui.dashboardHover = 0
			gui.settingsHover = 0
			gui.dashboardSignature = ""
		}
		return 0
	}
	v, _, _ := pDefWindowProc.Call(hwnd, msg, w, l)
	return v
}
