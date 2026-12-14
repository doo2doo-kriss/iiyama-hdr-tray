//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const version = "1.8.1"
const tokenText = "GOB2701QSC-B1|RTK|280|E9|ON=1|OFF=0"

type settings struct {
	winPoll     int
	monitorPoll int
	afterResume bool
	lang        string
}
type status struct {
	kind         string
	win, monitor int
	at           time.Time
	details      string
}
type program struct {
	mu                        sync.RWMutex
	config                    settings
	current                   status
	enabled, suspended        bool
	resumed, displayEvent     bool
	resumeAt                  time.Time
	stopped                   bool
	wake                      chan struct{}
	stop                      chan struct{}
	done                      chan struct{}
	logMu                     sync.Mutex
	dataDir, logPath, exePath string
}

var prog *program

func installDir() string {
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		dir, _ = os.UserConfigDir()
	}
	return filepath.Join(dir, "IiyamaHDRTray")
}

// App data stays under LOCALAPPDATA even when EXE is installed on D: or another drive.
func checkToken(dir string) bool {
	f := filepath.Join(dir, "hdr_e9_potwierdzony.txt")
	b, e := os.ReadFile(f)
	if e == nil && strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff")) == tokenText {
		return true
	}
	answer := messageBox(L("vcpTitle"),
		L("vcpConsent"), mbYesNo|mbIconWarning)
	if answer != idYes {
		return false
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		messageBox(L("error"), e.Error(), mbOK|mbIconError)
		return false
	}
	if e = os.WriteFile(f, []byte(tokenText+"\r\n"), 0600); e != nil {
		messageBox(L("error"), e.Error(), mbOK|mbIconError)
		return false
	}
	return true
}
// English is the default even on Polish Windows. An existing setting
// in settings.ini still takes precedence via loadSettings().
func initialLanguage() string { return "en" }
func defaultSettings() settings {
	return settings{winPoll: 850, monitorPoll: 10000, afterResume: true, lang: initialLanguage()}
}
func loadSettings(dir string) settings {
	cfg := defaultSettings()
	f, e := os.Open(filepath.Join(dir, "settings.ini"))
	if e != nil {
		return cfg
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		p := strings.SplitN(line, "=", 2)
		if len(p) != 2 {
			continue
		}
		v, _ := strconv.Atoi(strings.TrimSpace(p[1]))
		switch p[0] {
		case "language":
			candidate := strings.ToLower(strings.TrimSpace(p[1]))
			if candidate == "pl" || candidate == "en" {
				cfg.lang = candidate
			}
		case "windows_poll_ms":
			if v >= 500 && v <= 3000 {
				cfg.winPoll = v
			}
		case "monitor_poll_seconds":
			if v >= 10 && v <= 60 {
				cfg.monitorPoll = v * 1000
			}
		case "sync_after_resume":
			cfg.afterResume = strings.TrimSpace(p[1]) != "0"
		}
	}
	return cfg
}
func saveSettings(dir string, cfg settings) error {
	data := fmt.Sprintf("# iiyama HDR Tray 1.8.1\r\nlanguage=%s\r\nwindows_poll_ms=%d\r\nmonitor_poll_seconds=%d\r\nsync_after_resume=%d\r\n", cfg.lang, cfg.winPoll, cfg.monitorPoll/1000, btoi(cfg.afterResume))
	tmp := filepath.Join(dir, "settings.ini.tmp")
	if e := os.WriteFile(tmp, []byte(data), 0600); e != nil {
		return e
	}
	return moveFileReplace(tmp, filepath.Join(dir, "settings.ini"))
}
func btoi(x bool) int {
	if x {
		return 1
	}
	return 0
}
func newProgram(exe string) *program {
	dir := installDir()
	_ = os.MkdirAll(dir, 0700)
	return &program{
		config: loadSettings(dir), current: status{kind: "START", win: -1, monitor: -1, at: time.Now(), details: "Starting"},
		enabled: true, wake: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{}),
		dataDir: dir, logPath: filepath.Join(dir, "hdr_sync.log"), exePath: exe,
	}
}
func (p *program) signal() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}
func (p *program) publish(kind string, win, monitor int, desc string) {
	p.mu.Lock()
	p.current = status{kind: kind, win: win, monitor: monitor, at: time.Now(), details: desc}
	p.mu.Unlock()
}
func (p *program) snapshot() (status, bool, settings) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.current, p.enabled, p.config
}
func (p *program) log(s string) {
	p.logMu.Lock()
	defer p.logMu.Unlock()
	if info, e := os.Stat(p.logPath); e == nil && info.Size() > 512*1024 {
		_ = os.Remove(filepath.Join(p.dataDir, "hdr_sync.previous2.log"))
		_ = os.Rename(filepath.Join(p.dataDir, "hdr_sync.previous.log"), filepath.Join(p.dataDir, "hdr_sync.previous2.log"))
		_ = os.Rename(p.logPath, filepath.Join(p.dataDir, "hdr_sync.previous.log"))
	}
	f, e := os.OpenFile(p.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\r\n", time.Now().Format("2006-01-02 15:04:05"), s)
}
func (p *program) wait(d time.Duration) bool {
	if d < 0 {
		d = 0
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-p.stop:
		return false
	case <-p.wake:
		return true
	case <-t.C:
		return true
	}
}

// Delay used for HDR stabilization: signals can wake the thread, but not shorten the delay.
func (p *program) waitFull(d time.Duration) bool {
	until := time.Now().Add(d)
	for time.Now().Before(until) {
		n := time.Until(until)
		if n > 200*time.Millisecond {
			n = 200 * time.Millisecond
		}
		if !p.wait(n) {
			return false
		}
		p.mu.RLock()
		active := p.enabled && !p.suspended
		p.mu.RUnlock()
		if !active {
			return true
		}
	}
	return true
}
func (p *program) flags() (enabled, suspended, resumed, event bool, resumeAt time.Time, cfg settings) {
	p.mu.Lock()
	defer p.mu.Unlock()
	enabled = p.enabled
	suspended = p.suspended
	resumed = p.resumed
	event = p.displayEvent
	resumeAt = p.resumeAt
	cfg = p.config
	if !time.Now().Before(p.resumeAt) {
		p.resumed = false
		p.displayEvent = false
	}
	return
}
func (p *program) toggle() {
	p.mu.Lock()
	p.enabled = !p.enabled
	on := p.enabled
	p.mu.Unlock()
	if on {
		p.publish("START", -1, -1, "Synchronization resumed")
	} else {
		p.publish("PAUSE", -1, -1, "Paused by user")
	}
	p.log(fmt.Sprintf("CONTROL: synchronization enabled=%v", on))
	p.signal()
}
func (p *program) power(suspend bool) {
	p.mu.Lock()
	p.suspended = suspend
	if !suspend {
		p.resumed = true
		p.displayEvent = true
		p.resumeAt = time.Now().Add(3 * time.Second)
	}
	p.mu.Unlock()
	p.signal()
	if suspend {
		p.log("POWER: suspended, no DDC/CI reads.")
	} else {
		p.log("POWER: resumed, 3s stabilization.")
	}
}
func (p *program) displayChanged() { p.mu.Lock(); p.displayEvent = true; p.mu.Unlock(); p.signal() }
func (p *program) stopWorker() {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	close(p.stop)
	p.mu.Unlock()
	p.signal()
}

func (p *program) worker() {
	defer func() {
		if r := recover(); r != nil {
			p.log(fmt.Sprintf("FATAL: worker panic: %v; no further writes", r))
			p.publish("ERROR", -1, -1, "Sync worker stopped after error; restart application")
		}
		close(p.done)
	}()
	p.log("START 1.8.1: native Win32, HDR sync / DDC/CI, manual monitor changes protected.")
	lastWindows := -1
	pending := false
	mismatchLogged := false
	lastWriteTarget := -1
	var lastWriteAttempt, lastMonitorCheck, blockWritesUntil, lastHeartbeat time.Time
	hadError := false
	errStreak := 0
	writeErrStreak := 0
	lastErr := ""
	lastErrLog := time.Time{}
	lastHeartbeat = time.Now()
	for {
		select {
		case <-p.stop:
			p.log("STOP: sync worker shutdown.")
			return
		default:
		}
		enabled, suspended, resumed, event, resumeAt, cfg := p.flags()
		if !enabled {
			lastWindows = -1
			pending = false
			lastMonitorCheck = time.Time{}
			mismatchLogged = false
			if !p.wait(300 * time.Millisecond) {
				return
			}
			continue
		}
		if suspended {
			if !p.wait(1200 * time.Millisecond) {
				return
			}
			continue
		}
		if until := time.Until(resumeAt); until > 0 {
			if until > 1200*time.Millisecond {
				until = 1200 * time.Millisecond
			}
			if !p.wait(until) {
				return
			}
			continue
		}
		if resumed {
			lastMonitorCheck = time.Time{}
			hadError = false
			errStreak = 0
			p.log("POWER: post-resume DDC/CI read")
		}
		win, e := readWindowsHDR()
		if e == nil {
			first := lastWindows < 0
			changed := first || win != lastWindows
			if changed {
				if !p.waitFull(450 * time.Millisecond) {
					return
				}
				p.mu.RLock()
				active := p.enabled && !p.suspended
				p.mu.RUnlock()
				if !active {
					continue
				}
				var stable int
				stable, e = readWindowsHDR()
				if e == nil && stable != win {
					lastWindows = -1
					pending = false
					lastMonitorCheck = time.Time{}
					if !p.wait(time.Duration(cfg.winPoll) * time.Millisecond) {
						return
					}
					continue
				}
				if e == nil {
					pending = !first || win == 1
					mismatchLogged = false
				}
			}
			if e == nil {
				if resumed && cfg.afterResume && win == 1 {
					pending = true
				}
				now := time.Now()
				retryAllowed := lastWriteTarget != win || now.Sub(lastWriteAttempt) >= 20*time.Second
				due := changed || event || hadError || now.Sub(lastMonitorCheck) >= time.Duration(cfg.monitorPoll)*time.Millisecond || (pending && retryAllowed)
				if due {
					var actual int
					actual, e = readMonitorHDR()
					if e == nil {
						lastMonitorCheck = time.Now()
						errStreak = 0
						if hadError {
							p.log("RECOVERED: monitor responds to DDC/CI again.")
							hadError = false
							lastErr = ""
						}
						if actual != win {
							if pending {
								var confirmed int
								confirmed, e = readWindowsHDR()
								if e == nil && confirmed != win {
									lastWindows = -1
									pending = false
									lastMonitorCheck = time.Time{}
									continue
								}
								p.mu.RLock()
								stillOn := p.enabled && !p.suspended
								p.mu.RUnlock()
								if e == nil && retryAllowed && !now.Before(blockWritesUntil) && stillOn {
									lastWriteTarget = win
									lastWriteAttempt = time.Now()
									p.log(fmt.Sprintf("WINDOWS HDR: write E9=%d, monitor read=%d", win, actual))
									e = setMonitorHDR(actual, win)
									if e == nil {
										if !p.waitFull(950 * time.Millisecond) {
											return
										}
										p.mu.RLock()
										stillOn = p.enabled && !p.suspended
										p.mu.RUnlock()
										if !stillOn {
											continue
										}
										var confirm int
										confirm, e = readMonitorHDR()
										if e == nil && confirm != win {
											e = fmt.Errorf("Po zapisie oczekiwano E9=%d, odczyt=%d", win, confirm)
										}
										if e == nil {
											actual = confirm
											pending = false
											writeErrStreak = 0
											p.log(fmt.Sprintf("SYNC OK: Windows=%d, monitor=%d", win, actual))
										}
									}
									if e != nil {
										writeErrStreak++
										if writeErrStreak >= 3 {
											blockWritesUntil = time.Now().Add(2 * time.Minute)
											writeErrStreak = 0
											p.log("WATCHDOG: write pause for 120s after 3 failures.")
										}
										e = fmt.Errorf("Błąd zapisu/potwierdzenia HDR: %w", e)
									}
								}
							} else {
								if !mismatchLogged {
									p.log(fmt.Sprintf("MANUAL MISMATCH: Windows=%d, monitor=%d; no DDC/CI write", win, actual))
								}
								mismatchLogged = true
							}
						} else {
							pending = false
							writeErrStreak = 0
							if changed || mismatchLogged {
								p.log(fmt.Sprintf("STATES MATCH: Windows=%d, monitor=%d", win, actual))
							}
							mismatchLogged = false
						}
						if e == nil {
							if actual == win {
								p.publish("OK", win, actual, "Confirmed DDC/CI read")
							} else if pending && time.Now().Before(blockWritesUntil) {
								p.publish("ERROR", win, actual, "Watchdog: monitor writes paused")
							} else if pending {
								p.publish("MISMATCH", win, actual, "Waiting for safe synchronization")
							} else {
								p.publish("MISMATCH", win, actual, "Manual OSD change: no automatic override")
							}
						}
					}
				}
				if e == nil {
					lastWindows = win
				}
				if time.Since(lastHeartbeat) > 15*time.Minute {
					p.log(fmt.Sprintf("HEARTBEAT: synchronization alive. Windows=%d", win))
					lastHeartbeat = time.Now()
				}
			}
		}
		if e != nil {
			hadError = true
			errStreak++
			lastMonitorCheck = time.Time{}
			p.publish("ERROR", lastWindows, -1, e.Error())
			if lastErr != e.Error() || time.Since(lastErrLog) > 3*time.Minute {
				p.log(fmt.Sprintf("WATCHDOG: failure %d: %s. No write, retry later.", errStreak, e.Error()))
				lastErr = e.Error()
				lastErrLog = time.Now()
			}
		}
		sleep := time.Duration(cfg.winPoll) * time.Millisecond
		if hadError {
			backoff := 2 * time.Second
			for j := 1; j < errStreak && j < 6; j++ {
				backoff *= 2
			}
			if backoff > 60*time.Second {
				backoff = 60 * time.Second
			}
			sleep = backoff
		}
		if !p.wait(sleep) {
			return
		}
	}
}

var syscallErrAlreadyExists = syscall.Errno(183)

func newMutex(name string) (uintptr, bool, error) {
	h, _, e := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(wstr(name))))
	if h == 0 {
		return 0, false, e
	}
	return h, e == syscallErrAlreadyExists, nil
}

func main() {
	runtime.LockOSThread()
	exe, e := os.Executable()
	if e != nil {
		messageBox("iiyama HDR Tray", e.Error(), mbOK|mbIconError)
		return
	}
	if len(os.Args) > 1 && strings.ToLower(os.Args[1]) != "--portable" {
		messageBox("iiyama HDR Tray", "Unknown option / Nieznana opcja: "+os.Args[1], mbOK|mbIconWarning)
		return
	}
	m1, already, e := newMutex(`Local\IiyamaHDRTray_V1`)
	if e != nil {
		messageBox(L("startupError"), e.Error(), mbOK|mbIconError)
		return
	}
	if already {
		closeHandle(m1)
		messageBox("iiyama HDR Tray", L("alreadyRunning"), mbOK|mbIconInfo)
		return
	}
	defer closeHandle(m1)
	m2, already, e := newMutex(`Local\Iiyama_GOB2701_HDR_Sync_v2`)
	if e != nil {
		messageBox(L("startupError"), e.Error(), mbOK|mbIconError)
		return
	}
	if already {
		closeHandle(m2)
		messageBox("iiyama HDR Tray", L("anotherSync"), mbOK|mbIconWarning)
		return
	}
	defer closeHandle(m2)
	prog = newProgram(exe)
	if !checkToken(prog.dataDir) {
		return
	}
	if e = runTray(prog); e != nil {
		messageBox(L("startupError"), e.Error(), mbOK|mbIconError)
	}
}
