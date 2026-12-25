#![windows_subsystem = "windows"]
mod display;
mod ui;
use std::{fs, io::Write, path::PathBuf, sync::Mutex, time::Duration};
use ui::*;
#[derive(Default, Clone, Copy)]
struct State {
    pl: bool,
    auto: bool,
    enabled: bool,
    resume: bool,
    sleep: bool,
    lit: bool,
    registered: bool,
    generation: u64,
    force: bool,
    inspect: bool,
    slow: bool,
    win: Option<bool>,
    panel: Option<bool>,
    error: bool,
    busy: bool,
    hover: i32,
}
static STATE: std::sync::LazyLock<Mutex<State>> = std::sync::LazyLock::new(Default::default);
fn get() -> State {
    *STATE.lock().unwrap()
}
fn change(f: impl FnOnce(&mut State)) {
    f(&mut STATE.lock().unwrap())
}
impl State {
    fn awake(self) -> bool {
        self.registered && self.lit && !self.sleep
    }
    fn ready(self) -> bool {
        self.enabled && self.awake()
    }
    fn label(self) -> &'static str {
        let t = if !self.registered {
            ("Power events unavailable", "Brak zdarzeń zasilania")
        } else if !self.enabled {
            ("Paused", "Wstrzymano")
        } else if !self.awake() {
            ("Standby", "Uśpienie")
        } else if self.busy {
            ("Checking", "Sprawdzanie")
        } else if self.error {
            ("No response", "Brak odpowiedzi")
        } else if self.win.is_none() {
            ("Waiting", "Oczekiwanie")
        } else if self.panel.is_none() {
            ("Unknown", "Nieznany")
        } else if self.panel != self.win {
            ("Mismatch", "Różne tryby")
        } else {
            ("In sync", "Zgodne")
        };
        self.tr(t.0, t.1)
    }
    fn tr<'a>(self, en: &'a str, pl: &'a str) -> &'a str {
        if self.pl {
            pl
        } else {
            en
        }
    }
}
fn dir() -> PathBuf {
    PathBuf::from(std::env::var_os("LOCALAPPDATA").unwrap()).join("IiyamaHDRTray")
}
fn log(msg: &str) {
    if cfg!(test) {
        return;
    }
    let p = dir().join("rust.log");
    if p.metadata().is_ok_and(|m| m.len() > 512000) {
        let _ = fs::rename(&p, p.with_extension("old"));
    }
    if let Ok(mut f) = fs::OpenOptions::new().create(true).append(true).open(p) {
        let _ = writeln!(
            f,
            "{} {msg}",
            std::time::SystemTime::now()
                .duration_since(std::time::UNIX_EPOCH)
                .unwrap_or_default()
                .as_secs()
        );
    }
}
fn save() {
    let s = get();
    let _ = fs::write(
        dir().join("rust.ini"),
        format!(
            "language={}\nsync_after_resume={}\nslow={}\nenabled={}",
            s.tr("en", "pl"),
            s.resume as u8,
            s.slow as u8,
            s.enabled as u8
        ),
    );
}
fn worker(h: usize) {
    let mut last = None;
    let mut gen = u64::MAX;
    let mut candidate = None;
    let mut attempts = 0;
    let mut pending = false;
    loop {
        let s = get();
        if !s.ready() {
            std::thread::sleep(Duration::from_secs(1));
            continue;
        }
        if gen != s.generation {
            gen = s.generation;
            candidate = None;
            attempts = 0;
            pending = s.force;
            std::thread::sleep(Duration::from_millis(2200));
            continue;
        }
        let ready = || {
            let x = get();
            x.ready() && x.generation == gen
        };
        let current = display::screen();
        if !ready() {
            continue;
        }
        if current != candidate {
            candidate = current;
            std::thread::sleep(Duration::from_millis(450));
            continue;
        }
        if let Some(ref screen) = candidate {
            if last != Some(screen.hdr) || s.inspect || s.win.is_none() {
                let write = pending || last.is_some_and(|v| v != screen.hdr);
                change(|x| {
                    x.busy = true;
                    x.win = Some(screen.hdr);
                    x.inspect = false;
                    x.force = false;
                });
                refresh(h);
                let mut attempted = false;
                let result = display::sync(screen, write, &mut attempted, ready);
                if !ready() {
                    continue;
                }
                // After a write attempt retry reads only. An uncertain transfer must not cause repeated writes.
                pending = write && !attempted && result.is_none() && attempts < 2;
                last = Some(screen.hdr);
                change(|x| {
                    x.busy = false;
                    x.panel = result;
                    x.error = result.is_none();
                });
                log(&format!(
                    "Windows={} monitor={result:?} sync requested={write}",
                    screen.hdr
                ));
                refresh(h);
                if result.is_none() && attempts < 2 {
                    attempts += 1;
                    change(|x| x.inspect = true);
                    std::thread::sleep(Duration::from_secs(2));
                    continue;
                }
                attempts = 0;
            }
        } else if s.win.is_some() || !s.error {
            change(|x| {
                x.win = None;
                x.panel = None;
                x.error = true;
                x.busy = false;
            });
            log("No unique supported Windows path");
            refresh(h);
        }
        std::thread::sleep(Duration::from_millis(if s.slow { 2500 } else { 850 }));
    }
}
fn main() {
    let _ = fs::create_dir_all(dir());
    let cfg = fs::read_to_string(dir().join("rust.ini"))
        .or_else(|_| fs::read_to_string(dir().join("settings.ini")))
        .unwrap_or_default();
    let auto = startup(None);
    change(|s| {
        s.pl = cfg.contains("language=pl");
        s.resume = !cfg.contains("sync_after_resume=0");
        s.auto = auto;
        s.slow = cfg.contains("slow=1");
        s.enabled = dir().join("accepted-v2").exists() && !cfg.contains("enabled=0");
        s.force = true;
    });
    unsafe { run() }
}
#[test]
fn power_gate() {
    for bits in 0..16 {
        let s = State {
            enabled: bits & 1 != 0,
            registered: bits & 2 != 0,
            lit: bits & 4 != 0,
            sleep: bits & 8 != 0,
            ..Default::default()
        };
        assert_eq!(s.ready(), bits == 7)
    }
}
