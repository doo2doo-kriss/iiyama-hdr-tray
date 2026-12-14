//go:build windows

package main

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	dxva2    = syscall.NewLazyDLL("dxva2.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	pRegisterClassEx             = user32.NewProc("RegisterClassExW")
	pCreateWindowEx              = user32.NewProc("CreateWindowExW")
	pDefWindowProc               = user32.NewProc("DefWindowProcW")
	pDestroyWindow               = user32.NewProc("DestroyWindow")
	pGetMessage                  = user32.NewProc("GetMessageW")
	pTranslateMessage            = user32.NewProc("TranslateMessage")
	pDispatchMessage             = user32.NewProc("DispatchMessageW")
	pPostQuitMessage             = user32.NewProc("PostQuitMessage")
	pMessageBox                  = user32.NewProc("MessageBoxW")
	pSetTimer                    = user32.NewProc("SetTimer")
	pKillTimer                   = user32.NewProc("KillTimer")
	pSetForeground               = user32.NewProc("SetForegroundWindow")
	pGetCursorPos                = user32.NewProc("GetCursorPos")
	pCreatePopupMenu             = user32.NewProc("CreatePopupMenu")
	pAppendMenu                  = user32.NewProc("AppendMenuW")
	pTrackPopupMenu              = user32.NewProc("TrackPopupMenu")
	pDestroyMenu                 = user32.NewProc("DestroyMenu")
	pSendMessage                 = user32.NewProc("SendMessageW")
	pGetWindowText               = user32.NewProc("GetWindowTextW")
	pSetWindowText               = user32.NewProc("SetWindowTextW")
	pShowWindow                  = user32.NewProc("ShowWindow")
	pRegisterWindowMessage       = user32.NewProc("RegisterWindowMessageW")
	pLoadCursor                  = user32.NewProc("LoadCursorW")
	pGetStockObject              = gdi32.NewProc("GetStockObject")
	pNotifyIcon                  = shell32.NewProc("Shell_NotifyIconW")
	pCreateIconFromResource      = user32.NewProc("CreateIconFromResourceEx")
	pDestroyIcon                 = user32.NewProc("DestroyIcon")
	pGetModuleHandle             = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex                 = kernel32.NewProc("CreateMutexW")
	pCloseHandle                 = kernel32.NewProc("CloseHandle")
	pMoveFileEx                  = kernel32.NewProc("MoveFileExW")
	pGetDisplayConfigBufferSizes = user32.NewProc("GetDisplayConfigBufferSizes")
	pQueryDisplayConfig          = user32.NewProc("QueryDisplayConfig")
	pDisplayConfigGetDeviceInfo  = user32.NewProc("DisplayConfigGetDeviceInfo")
	pEnumDisplayMonitors         = user32.NewProc("EnumDisplayMonitors")
	pGetMonitorInfo              = user32.NewProc("GetMonitorInfoW")
	pEnumDisplayDevices          = user32.NewProc("EnumDisplayDevicesW")
	pGetNumberOfPhysicalMonitors = dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR")
	pGetPhysicalMonitors         = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR")
	pDestroyPhysicalMonitor      = dxva2.NewProc("DestroyPhysicalMonitor")
	pGetCapabilitiesStringLength = dxva2.NewProc("GetCapabilitiesStringLength")
	pCapabilitiesRequestAndReply = dxva2.NewProc("CapabilitiesRequestAndCapabilitiesReply")
	pGetVCP                      = dxva2.NewProc("GetVCPFeatureAndVCPFeatureReply")
	pSetVCP                      = dxva2.NewProc("SetVCPFeature")
	pRegCreateKeyEx              = advapi32.NewProc("RegCreateKeyExW")
	pRegOpenKeyEx                = advapi32.NewProc("RegOpenKeyExW")
	pRegSetValueEx               = advapi32.NewProc("RegSetValueExW")
	pRegQueryValueEx             = advapi32.NewProc("RegQueryValueExW")
	pRegDeleteValue              = advapi32.NewProc("RegDeleteValueW")
	pRegDeleteKey                = advapi32.NewProc("RegDeleteKeyW")
	pRegCloseKey                 = advapi32.NewProc("RegCloseKey")
	pSHBrowseForFolder           = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDList         = shell32.NewProc("SHGetPathFromIDListW")
	pCoTaskMemFree               = ole32.NewProc("CoTaskMemFree")
	pCoInitializeEx              = ole32.NewProc("CoInitializeEx")
	pCoUninitialize              = ole32.NewProc("CoUninitialize")
)

const (
	wmClose            = 0x0010
	wmDestroy          = 0x0002
	wmCommand          = 0x0111
	wmTimer            = 0x0113
	wmDisplayChange    = 0x007e
	wmSettingChange    = 0x001a
	wmPowerBroadcast   = 0x0218
	wmUser             = 0x0400
	wmTray             = wmUser + 15
	wmRButtonUp        = 0x0205
	wmLButtonDblClk    = 0x0203
	wmSetFont          = 0x0030
	bmSetCheck         = 0x00F1
	bmGetCheck         = 0x00F0
	pbtSuspend         = 0x4
	pbtResumeAutomatic = 0x12
	pbtResumeSuspend   = 0x7
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsCaption          = 0x00C00000
	wsSysmenu          = 0x00080000
	wsMinimizebox      = 0x00020000
	wsOverlapped       = 0x00000000
	wsExClientEdge     = 0x00000200
	esNumber           = 0x2000
	bsAutoCheckbox     = 0x3
	swShow             = 5
	cwUseDefault       = 0x80000000
	mfString           = 0
	mfSeparator        = 0x800
	mfGrayed           = 1
	mfChecked          = 8
	tpmRightButton     = 2
	tpmReturnCmd       = 0x100
	tpmNoNotify        = 0x80
	nimAdd             = 0
	nimModify          = 1
	nimDelete          = 2
	nimSetVersion      = 4
	nifMessage         = 1
	nifIcon            = 2
	nifTip             = 4
	mbOK               = 0
	mbOKCancel         = 1
	mbYesNo            = 4
	mbYesNoCancel      = 3
	mbIconWarning      = 0x30
	mbIconInfo         = 0x40
	mbIconError        = 0x10
	idYes              = 6
	idNo               = 7
	idCancel           = 2
	idOK               = 1
	errorAlreadyExists = 183
	hkeyCurrentUser    = 0xffffffff80000001
	keyQueryValue      = 0x1
	keySetValue        = 0x2
	regSZ              = 1
	regDWORD           = 4
)

func wstr(s string) *uint16       { p, _ := syscall.UTF16PtrFromString(s); return p }
func wstrSlice(s string) []uint16 { return syscall.StringToUTF16(s) }
func callBool(p *syscall.LazyProc, args ...uintptr) error {
	r, _, e := p.Call(args...)
	if r == 0 {
		return fmt.Errorf("%s: %v", p.Name, e)
	}
	return nil
}
func messageBox(title, message string, flags uintptr) int {
	r, _, _ := pMessageBox.Call(0, uintptr(unsafe.Pointer(wstr(message))), uintptr(unsafe.Pointer(wstr(title))), flags)
	return int(r)
}
func moduleHandle() uintptr { r, _, _ := pGetModuleHandle.Call(0); return r }
func closeHandle(h uintptr) {
	if h != 0 {
		pCloseHandle.Call(h)
	}
}

type point struct{ x, y int32 }
type winMsg struct {
	hwnd           uintptr
	message        uint32
	_              uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	private        uint32
}
type wndClass struct {
	size, style                        uint32
	wndproc                            uintptr
	clsExtra, winExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSmall                          uintptr
}
type notifyIconData struct {
	size                       uint32
	hwnd                       uintptr
	id, flags, callbackMessage uint32
	icon                       uintptr
	tip                        [128]uint16
	state, stateMask           uint32
	info                       [256]uint16
	timeout                    uint32
	infoTitle                  [64]uint16
	infoFlags                  uint32
	guid                       [16]byte
	balloonIcon                uintptr
}

func copyTip(dst []uint16, s string) { v := wstrSlice(s); copy(dst, v) }
func notify(hwnd, icon uintptr, tooltip string, method uintptr) bool {
	n := notifyIconData{size: uint32(unsafe.Sizeof(notifyIconData{})), hwnd: hwnd, id: 1,
		flags: nifMessage | nifIcon | nifTip, callbackMessage: wmTray, icon: icon}
	copyTip(n.tip[:], tooltip)
	r, _, _ := pNotifyIcon.Call(method, uintptr(unsafe.Pointer(&n)))
	if r != 0 && method == nimAdd {
		n.timeout = 3 // NOTIFYICON_VERSION=3: old WM_RBUTTONUP semantics.
		pNotifyIcon.Call(nimSetVersion, uintptr(unsafe.Pointer(&n)))
	}
	return r != 0
}
func removeIcon(hwnd uintptr) {
	n := notifyIconData{size: uint32(unsafe.Sizeof(notifyIconData{})), hwnd: hwnd, id: 1}
	pNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&n)))
}
func newIcon(raw []byte) (uintptr, error) {
	if len(raw) < 40 {
		return 0, fmt.Errorf("Nieprawidlowy zasob ikony")
	}
	r, _, e := pCreateIconFromResource.Call(uintptr(unsafe.Pointer(&raw[0])), uintptr(len(raw)), 1, 0x00030000, 32, 32, 0)
	runtime.KeepAlive(raw)
	if r == 0 {
		return 0, fmt.Errorf("CreateIconFromResourceEx: %v", e)
	}
	return r, nil
}
func destroyIcon(icon uintptr) {
	if icon != 0 {
		pDestroyIcon.Call(icon)
	}
}

func regCreate(sub string) (uintptr, error) {
	var key uintptr
	var disposition uint32
	r, _, _ := pRegCreateKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(wstr(sub))), 0, 0, 0, keySetValue|keyQueryValue, 0, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&disposition)))
	if r != 0 {
		return 0, fmt.Errorf("Rejestr: kod %d", r)
	}
	return key, nil
}
func regOpen(sub string) (uintptr, error) {
	var key uintptr
	r, _, _ := pRegOpenKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(wstr(sub))), 0, keyQueryValue|keySetValue, uintptr(unsafe.Pointer(&key)))
	if r != 0 {
		return 0, fmt.Errorf("Rejestr: kod %d", r)
	}
	return key, nil
}
func regSetString(key uintptr, name, val string) error {
	data := wstrSlice(val)
	r, _, _ := pRegSetValueEx.Call(key, uintptr(unsafe.Pointer(wstr(name))), 0, regSZ, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	runtime.KeepAlive(data)
	if r != 0 {
		return fmt.Errorf("Zapis do rejestru: %d", r)
	}
	return nil
}
func regSetDWORD(key uintptr, name string, val uint32) error {
	r, _, _ := pRegSetValueEx.Call(key, uintptr(unsafe.Pointer(wstr(name))), 0, regDWORD, uintptr(unsafe.Pointer(&val)), 4)
	if r != 0 {
		return fmt.Errorf("Zapis rejestru: %d", r)
	}
	return nil
}
func regGetString(key uintptr, name string) (string, error) {
	var typ, size uint32
	r, _, _ := pRegQueryValueEx.Call(key, uintptr(unsafe.Pointer(wstr(name))), 0, uintptr(unsafe.Pointer(&typ)), 0, uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", fmt.Errorf("Nie znaleziono wartosci: %d", r)
	}
	if typ != regSZ || size < 2 || size > 32768 {
		return "", fmt.Errorf("Bledny typ wartosci rejestru")
	}
	buf := make([]uint16, (size+1)/2)
	r, _, _ = pRegQueryValueEx.Call(key, uintptr(unsafe.Pointer(wstr(name))), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", fmt.Errorf("Blad odczytu rejestru: %d", r)
	}
	return syscall.UTF16ToString(buf), nil
}
func regDeleteValue(key uintptr, name string) error {
	r, _, _ := pRegDeleteValue.Call(key, uintptr(unsafe.Pointer(wstr(name))))
	if r != 0 && r != 2 {
		return fmt.Errorf("Blad usuniecia wartosci rejestru: %d", r)
	}
	return nil
}
func regClose(key uintptr) {
	if key != 0 {
		pRegCloseKey.Call(key)
	}
}
func regDeleteKey(sub string) error {
	r, _, _ := pRegDeleteKey.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(wstr(sub))))
	if r != 0 && r != 2 {
		return fmt.Errorf("Usuniecie klucza: %d", r)
	}
	return nil
}

const installInfoKey = `Software\IiyamaHDRTray`
const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\IiyamaHDRTray`
const runName = "IiyamaHDRTray"

func setAutoStart(exe string, enable bool) error {
	k, e := regCreate(runKey)
	if e != nil {
		return e
	}
	defer regClose(k)
	if !enable {
		return regDeleteValue(k, runName)
	}
	return regSetString(k, runName, `"`+exe+`"`)
}
func hasAutoStart(exe string) bool {
	k, e := regOpen(runKey)
	if e != nil {
		return false
	}
	defer regClose(k)
	v, e := regGetString(k, runName)
	return e == nil && strings.EqualFold(v, `"`+exe+`"`)
}
func registerUninstaller(exe string) error {
	k, e := regCreate(uninstallKey)
	if e != nil {
		return e
	}
	defer regClose(k)
	vals := map[string]string{"DisplayName": "iiyama HDR Tray (nieoficjalny)", "DisplayVersion": version, "Publisher": "Nieoficjalny, lokalny projekt", "UninstallString": `"` + exe + `" --uninstall`, "InstallLocation": filepath.Dir(exe)}
	for name, val := range vals {
		if e = regSetString(k, name, val); e != nil {
			return e
		}
	}
	_ = regSetDWORD(k, "NoModify", 1)
	_ = regSetDWORD(k, "NoRepair", 1)
	return nil
}

func saveInstalledPath(exe string) error {
	k, e := regCreate(installInfoKey)
	if e != nil {
		return e
	}
	defer regClose(k)
	return regSetString(k, "InstallPath", exe)
}

type browseInfo struct {
	hwnd, root, displayName, title uintptr
	flags                          uint32
	_                              uint32
	callback, param                uintptr
	image                          int32
	_pad                           uint32
}

func browseFolder(owner uintptr) string {
	var label [260]uint16
	title := wstr("Wybierz lokalny katalog na dysku (możesz utworzyć nowy folder)")
	bi := browseInfo{hwnd: owner, displayName: uintptr(unsafe.Pointer(&label[0])), title: uintptr(unsafe.Pointer(title)), flags: 0x1 | 0x40 | 0x10}
	pidl, _, _ := pSHBrowseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	var buf [32768]uint16
	r, _, _ := pSHGetPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}

// Win32 DISPLAYCONFIG_PATH_INFO / DISPLAYCONFIG_DEVICE_INFO structs (64-bit).
type luid struct {
	low  uint32
	high int32
}
type pathSource struct {
	adapter               luid
	id, modeIndex, status uint32
}
type rational struct{ n, d uint32 }
type pathTarget struct {
	adapter                                      luid
	id, modeIndex, technology, rotation, scaling uint32
	refresh                                      rational
	scanline, available, status                  uint32
}
type displayPath struct {
	source pathSource
	target pathTarget
	flags  uint32
}
type infoHeader struct {
	typ, size uint32
	adapter   luid
	id        uint32
}
type colorInfo2 struct {
	header                           infoHeader
	flags, encoding, bpc, activeMode uint32
}
type colorInfo1 struct {
	header               infoHeader
	flags, encoding, bpc uint32
}
type targetName struct {
	header                infoHeader
	flags, technology     uint32
	manufacturer, product uint16
	connector             uint32
	friendly              [64]uint16
	path                  [128]uint16
}

func readWindowsHDR() (int, error) {
	const activePaths = 2
	for tries := 0; tries < 3; tries++ {
		var np, nm uint32
		r, _, _ := pGetDisplayConfigBufferSizes.Call(activePaths, uintptr(unsafe.Pointer(&np)), uintptr(unsafe.Pointer(&nm)))
		if r != 0 {
			return -1, fmt.Errorf("GetDisplayConfigBufferSizes: %d", r)
		}
		if np == 0 || np > 32 || nm > 128 {
			return -1, fmt.Errorf("Nieprawidlowa liczba ekranow: %d", np)
		}
		paths := make([]displayPath, np)
		modes := make([]byte, int(nm)*64+64)
		r, _, _ = pQueryDisplayConfig.Call(activePaths, uintptr(unsafe.Pointer(&np)), uintptr(unsafe.Pointer(&paths[0])), uintptr(unsafe.Pointer(&nm)), uintptr(unsafe.Pointer(&modes[0])), 0)
		runtime.KeepAlive(paths)
		runtime.KeepAlive(modes)
		if r == 122 {
			continue
		}
		if r != 0 {
			return -1, fmt.Errorf("QueryDisplayConfig: %d", r)
		}
		supported, named, onNamed, onlyEnabled := 0, 0, false, false
		for i := 0; i < int(np); i++ {
			target := paths[i].target
			tn := targetName{header: infoHeader{typ: 2, size: uint32(unsafe.Sizeof(targetName{})), adapter: target.adapter, id: target.id}}
			friendly := ""
			if code, _, _ := pDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&tn))); code == 0 {
				friendly = syscall.UTF16ToString(tn.friendly[:])
			}
			ok, on := false, false
			ci2 := colorInfo2{header: infoHeader{typ: 15, size: uint32(unsafe.Sizeof(colorInfo2{})), adapter: target.adapter, id: target.id}}
			if r, _, _ := pDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&ci2))); r == 0 {
				ok = ci2.flags&0x10 != 0
				on = ci2.activeMode == 2
			} else {
				ci1 := colorInfo1{header: infoHeader{typ: 9, size: uint32(unsafe.Sizeof(colorInfo1{})), adapter: target.adapter, id: target.id}}
				if c, _, _ := pDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&ci1))); c == 0 {
					ok = ci1.flags&1 != 0
					on = ci1.flags&2 != 0
				}
			}
			if ok {
				supported++
				onlyEnabled = on
				if strings.Contains(strings.ToUpper(friendly), "GOB2701") {
					named++
					onNamed = on
				}
			}
		}
		if named == 1 {
			if onNamed {
				return 1, nil
			}
			return 0, nil
		}
		if named > 1 {
			return -1, fmt.Errorf("Kilka monitorow GOB2701 w konfiguracji Windows")
		}
		if supported == 1 {
			if onlyEnabled {
				return 1, nil
			}
			return 0, nil
		}
		return -1, fmt.Errorf("Windows: niejednoznaczny ekran HDR (liczba: %d)", supported)
	}
	return -1, fmt.Errorf("Windows: zmiana konfiguracji ekranow podczas odczytu")
}

type physicalMonitor struct {
	handle      uintptr
	description [128]uint16
}

// A PnP description is used only as a secondary, explicit model match.
// This is never inferred from live FreeSync refresh values or from a generic
// "PnP Monitor" label. If neither static VCP 0x7C nor the exact model name
// matches, no write is allowed.
type winRect struct{ left, top, right, bottom int32 }
type monitorInfoEx struct {
	size    uint32
	monitor winRect
	work    winRect
	flags   uint32
	device  [32]uint16
}
type displayDevice struct {
	size         uint32
	deviceName   [32]uint16
	deviceString [128]uint16
	stateFlags   uint32
	deviceID     [128]uint16
	deviceKey    [128]uint16
}

func exactMonitorNameFromWindows(hmon uintptr) bool {
	mi := monitorInfoEx{size: uint32(unsafe.Sizeof(monitorInfoEx{}))}
	r, _, _ := pGetMonitorInfo.Call(hmon, uintptr(unsafe.Pointer(&mi)))
	if r == 0 {
		return false
	}
	dispName := syscall.UTF16ToString(mi.device[:])
	for i := uintptr(0); i < 16; i++ {
		dd := displayDevice{size: uint32(unsafe.Sizeof(displayDevice{}))}
		ok, _, _ := pEnumDisplayDevices.Call(uintptr(unsafe.Pointer(wstr(dispName))), i, uintptr(unsafe.Pointer(&dd)), 0)
		if ok == 0 {
			break
		}
		// Do not match generic PnP names or 'RTK' alone: many models share them.
		visible := strings.ToUpper(syscall.UTF16ToString(dd.deviceString[:]))
		if strings.Contains(visible, "GOB2701QSC") {
			return true
		}
	}
	return false
}

func onIiyama(action func(uintptr) (int, error)) (int, error) {
	var logicals []uintptr
	callback := syscall.NewCallback(func(h, dc, rect, param uintptr) uintptr { logicals = append(logicals, h); return 1 })
	if e := callBool(pEnumDisplayMonitors, 0, 0, callback, 0); e != nil {
		return -1, fmt.Errorf("EnumDisplayMonitors: %w", e)
	}
	handles := make([]uintptr, 0, 8)
	defer func() {
		for _, h := range handles {
			pDestroyPhysicalMonitor.Call(h)
		}
	}()
	candidates := make([]uintptr, 0, 2)
	for _, logical := range logicals {
		var n uint32
		if r, _, _ := pGetNumberOfPhysicalMonitors.Call(logical, uintptr(unsafe.Pointer(&n))); r == 0 || n == 0 || n > 16 {
			continue
		}
		ms := make([]physicalMonitor, n)
		if r, _, _ := pGetPhysicalMonitors.Call(logical, uintptr(n), uintptr(unsafe.Pointer(&ms[0]))); r == 0 {
			continue
		}
		// This is a fixed Windows/PnP device name, not a FreeSync frequency.
		modelFromPnP := exactMonitorNameFromWindows(logical)
		for _, mon := range ms {
			if mon.handle == 0 {
				continue
			}
			handles = append(handles, mon.handle)
			var length uint32
			if r, _, _ := pGetCapabilitiesStringLength.Call(mon.handle, uintptr(unsafe.Pointer(&length))); r == 0 || length < 10 || length > 4096 {
				continue
			}
			caps := make([]byte, length)
			if r, _, _ := pCapabilitiesRequestAndReply.Call(mon.handle, uintptr(unsafe.Pointer(&caps[0])), uintptr(length)); r == 0 {
				continue
			}
			if !strings.Contains(strings.ToLower(string(caps)), "model(rtk)") {
				continue
			}
			_, current, _, ok := readVCP(mon.handle, 0x7C)
			if (!ok || current != 280) && !modelFromPnP {
				continue
			}
			candidates = append(candidates, mon.handle)
		}
	}
	if len(candidates) != 1 {
		return -1, fmt.Errorf("Wykryto %d potwierdzonych monitorow RTK (VCP 0x7C lub PnP GOB2701); wymagany dokladnie jeden. Bez zapisu", len(candidates))
	}
	return action(candidates[0])
}
func readVCP(h uintptr, code byte) (typ int32, current, maximum uint32, ok bool) {
	r, _, _ := pGetVCP.Call(h, uintptr(code), uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&current)), uintptr(unsafe.Pointer(&maximum)))
	return typ, current, maximum, r != 0
}
func readMonitorHDR() (int, error) {
	return onIiyama(func(h uintptr) (int, error) {
		_, v, _, ok := readVCP(h, 0xE9)
		if !ok {
			return -1, fmt.Errorf("Brak odpowiedzi DDC/CI 0xE9")
		}
		if v > 1 {
			return -1, fmt.Errorf("Nieoczekiwany odczyt 0xE9=%d; bez zapisu", v)
		}
		return int(v), nil
	})
}
func setMonitorHDR(expected, target int) error {
	if (expected != 0 && expected != 1) || (target != 0 && target != 1) {
		return fmt.Errorf("Zablokowany zapis HDR spoza 0/1")
	}
	_, e := onIiyama(func(h uintptr) (int, error) {
		_, v, _, ok := readVCP(h, 0xE9)
		if !ok {
			return -1, fmt.Errorf("Brak odczytu 0xE9 tuz przed zapisem")
		}
		if v != uint32(expected) {
			return -1, fmt.Errorf("Stan 0xE9 zmienil sie z %d na %d: przerwano", expected, v)
		}
		if expected == target {
			return target, nil
		}
		r, _, lastErr := pSetVCP.Call(h, 0xE9, uintptr(target))
		if r == 0 {
			return -1, fmt.Errorf("SetVCPFeature(0xE9): %v", lastErr)
		}
		return target, nil
	})
	return e
}

func putU16(p []byte, x uint16) { binary.LittleEndian.PutUint16(p, x) }

// Replace EXE/settings atomically without deleting the working version first.
func moveFileReplace(src, dst string) error {
	r, _, err := pMoveFileEx.Call(uintptr(unsafe.Pointer(wstr(src))), uintptr(unsafe.Pointer(wstr(dst))), 0x1|0x8)
	if r == 0 {
		return fmt.Errorf("MoveFileExW: %v", err)
	}
	return nil
}

// Delayed deletion is best-effort; Win32 may require elevated rights for it.
func scheduleDeleteOnReboot(path string) error {
	r, _, err := pMoveFileEx.Call(uintptr(unsafe.Pointer(wstr(path))), 0, 0x4)
	if r == 0 {
		return fmt.Errorf("MoveFileExW: %v", err)
	}
	return nil
}
