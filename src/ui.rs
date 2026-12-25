use super::*;
type H = usize;
type W = *const u16;
fn w(t: &str) -> Vec<u16> {
    t.encode_utf16().chain([0]).collect()
}
#[link(name = "kernel32")]
extern "system" {
    fn GetModuleHandleW(p: W) -> H;
    fn CreateMutexW(a: H, b: i32, c: W) -> H;
    fn GetLastError() -> u32;
}
#[link(name = "shell32")]
extern "system" {
    fn Shell_NotifyIconW(a: u32, p: *mut u64) -> i32;
}
#[link(name = "dwmapi")]
extern "system" {
    fn DwmSetWindowAttribute(h: H, a: u32, p: &u32, n: u32) -> i32;
}
#[link(name = "user32")]
extern "system" {
    fn RegisterClassW(p: *const H) -> u16;
    fn CreateWindowExW(
        e: u32,
        c: W,
        t: W,
        s: u32,
        x: i32,
        y: i32,
        a: i32,
        b: i32,
        parent: H,
        m: H,
        i: H,
        p: H,
    ) -> H;
    fn DefWindowProcW(h: H, m: u32, a: H, b: H) -> H;
    fn RegisterPowerSettingNotification(h: H, g: *const u8, f: u32) -> H;
    fn RegisterWindowMessageW(t: W) -> u32;
    fn LoadIconW(i: H, n: W) -> H;
    fn LoadCursorW(i: H, n: W) -> H;
    fn GetMessageW(p: *mut H, h: H, a: u32, b: u32) -> i32;
    fn DispatchMessageW(p: *const H) -> H;
    fn TranslateMessage(p: *const H) -> i32;
    fn ShowWindow(h: H, c: i32) -> i32;
    fn SetForegroundWindow(h: H) -> i32;
    fn MessageBoxW(h: H, t: W, c: W, f: u32) -> i32;
    fn BeginPaint(h: H, p: *mut H) -> H;
    fn EndPaint(h: H, p: *const H) -> i32;
    fn PostMessageW(h: H, m: u32, a: H, b: H) -> i32;
    fn InvalidateRect(h: H, r: H, b: i32) -> i32;
    fn CreatePopupMenu() -> H;
    fn AppendMenuW(h: H, f: u32, id: H, t: W) -> i32;
    fn GetCursorPos(p: *mut i32) -> i32;
    fn TrackPopupMenu(h: H, f: u32, x: i32, y: i32, z: i32, o: H, r: H) -> i32;
    fn DestroyMenu(h: H) -> i32;
    fn PostQuitMessage(c: i32);
    fn DrawIconEx(d: H, x: i32, y: i32, i: H, a: i32, b: i32, f: u32, br: H, k: u32) -> i32;
    fn AdjustWindowRect(r: *mut i32, s: u32, m: i32) -> i32;
}
#[link(name = "gdi32")]
extern "system" {
    fn CreateSolidBrush(c: u32) -> H;
    fn SelectObject(d: H, o: H) -> H;
    fn DeleteObject(o: H) -> i32;
    fn GetStockObject(i: i32) -> H;
    fn RoundRect(d: H, x: i32, y: i32, r: i32, b: i32, a: i32, c: i32) -> i32;
    fn CreateCompatibleDC(d: H) -> H;
    fn DeleteDC(d: H) -> i32;
    fn CreateCompatibleBitmap(d: H, a: i32, b: i32) -> H;
    fn BitBlt(d: H, x: i32, y: i32, a: i32, b: i32, s: H, u: i32, v: i32, op: u32) -> i32;
    fn SetBkMode(d: H, i: i32) -> i32;
    fn SetTextColor(d: H, c: u32) -> u32;
    fn CreateFontW(
        h: i32,
        b: i32,
        c: i32,
        d: i32,
        e: i32,
        f: u32,
        g: u32,
        i: u32,
        j: u32,
        k: u32,
        l: u32,
        m: u32,
        n: u32,
        t: W,
    ) -> H;
    fn TextOutW(d: H, x: i32, y: i32, t: W, n: i32) -> i32;
}
#[link(name = "advapi32")]
extern "system" {
    fn RegGetValueW(h: H, k: W, v: W, f: u32, t: H, p: *mut u16, n: *mut u32) -> i32;
    fn RegSetKeyValueW(h: H, k: W, v: W, t: u32, p: W, n: u32) -> i32;
    fn RegDeleteKeyValueW(h: H, k: W, v: W) -> i32;
}
pub fn startup(set: Option<bool>) -> bool {
    unsafe {
        let root = 0xffffffff80000001;
        let k = w(r"Software\Microsoft\Windows\CurrentVersion\Run");
        let v = w("IiyamaHDRTray");
        let path = w(&format!(
            "\"{}\"",
            std::env::current_exe().unwrap().display()
        ));
        if let Some(on) = set {
            if on {
                RegSetKeyValueW(
                    root,
                    k.as_ptr(),
                    v.as_ptr(),
                    1,
                    path.as_ptr(),
                    (path.len() * 2) as u32,
                );
            } else {
                RegDeleteKeyValueW(root, k.as_ptr(), v.as_ptr());
            }
        }
        let mut data = [0; 1024];
        RegGetValueW(
            root,
            k.as_ptr(),
            v.as_ptr(),
            2,
            0,
            data.as_mut_ptr(),
            &mut 2048,
        ) == 0
            && data.starts_with(&path)
    }
}
const TITLE: &str = "iiyama HDR Tray";
const POWER: [u8; 16] = [
    0x0e, 0xc2, 0x84, 0x2b, 0x23, 0xad, 0xdf, 0x4d, 0x93, 0xdb, 5, 0xff, 0xbd, 0x7e, 0xfc, 0xa5,
];
unsafe fn icon(n: H) -> H {
    LoadIconW(GetModuleHandleW(std::ptr::null()), n as W)
}
unsafe fn tray(h: H, op: u32) {
    let s = get();
    let mut d = [0u64; 122];
    d[0] = 976;
    d[1] = h as u64;
    d[2] = 1 | (7 << 32);
    d[3] = 0x8010;
    d[4] = icon(if !s.ready() {
        102
    } else if s.error || s.panel != s.win {
        103
    } else if s.win == Some(true) {
        101
    } else {
        104
    }) as u64;
    let tip = w(&format!("{} • {} • {}", TITLE, s.label(), mode(s.win)));
    std::ptr::copy_nonoverlapping(
        tip.as_ptr(),
        d.as_mut_ptr().add(5).cast(),
        tip.len().min(127),
    );
    Shell_NotifyIconW(op, d.as_mut_ptr());
}
pub fn refresh(h: H) {
    unsafe {
        PostMessageW(h, 0x8011, 0, 0);
    }
}
unsafe fn show(h: H) {
    ShowWindow(h, 9);
    SetForegroundWindow(h);
}
unsafe fn action(h: H, id: i32) {
    let s = get();
    match id {
        1 => show(h),
        2 => {
            if !s.enabled && !dir().join("accepted-v2").exists() {
                if MessageBoxW(h,w(s.tr("Only for a verified GOB2701QSC-B1. Allow experimental, undocumented DDC/CI 0xE9 writes to sync HDR?","Tylko dla sprawdzonego GOB2701QSC-B1. Zezwolić na eksperymentalny zapis HDR nieudokumentowanym poleceniem DDC/CI 0xE9?")).as_ptr(),w(TITLE).as_ptr(),0x134)!=6{return}
                if fs::write(dir().join("accepted-v2"), "0xE9").is_err() {
                    return;
                }
            }
            change(|x| {
                x.enabled = !x.enabled;
                x.force = x.enabled;
                x.busy = false;
                x.inspect = true;
                x.generation += 1;
            });
        }
        3 => {
            if s.ready() {
                change(|x| x.inspect = true)
            }
        }
        4 => {
            let a = startup(Some(!s.auto));
            change(|x| x.auto = a)
        }
        5 => change(|x| x.resume = !x.resume),
        6 => change(|x| x.slow = !x.slow),
        7 => change(|x| x.pl = !x.pl),
        8 => {
            let _ = std::process::Command::new("notepad.exe")
                .arg(dir().join("rust.log"))
                .spawn();
        }
        9 => {
            tray(h, 2);
            PostQuitMessage(0);
            return;
        }
        _ => return,
    }
    save();
    refresh(h)
}
static TASK: std::sync::atomic::AtomicU32 = std::sync::atomic::AtomicU32::new(0);
unsafe extern "system" fn proc(h: H, m: u32, a: H, b: H) -> H {
    match m {
        0x218 => {
            let before = get().awake();
            match a {
                4 => change(|s| s.sleep = true),
                7 | 18 => change(|s| s.sleep = false),
                0x8013 if b != 0 => {
                    let p = b as *const u8;
                    if std::slice::from_raw_parts(p, 16) == POWER && *p.add(16) == 4 {
                        change(|s| s.lit = *p.add(20) == 1)
                    }
                }
                _ => {}
            }
            if get().awake() != before {
                change(|s| {
                    s.generation += 1;
                    s.busy = false;
                    s.inspect = true;
                    s.force = s.resume;
                    s.panel = None;
                });
                log(if before {
                    "Power: blocked"
                } else {
                    "Power: active"
                });
                refresh(h)
            }
            return 1;
        }
        0x8010 => match b {
            0x999 if cfg!(test) => {
                tray(h, 2);
                PostQuitMessage(0);
            }
            0x202 | 0x203 => show(h),
            0x205 => {
                let s = get();
                let menu = CreatePopupMenu();
                for (i, label) in [
                    (1, s.tr("Dashboard", "Panel")),
                    (2, pause(s)),
                    (3, s.tr("Check", "Sprawdź")),
                    (8, s.tr("Open log", "Otwórz log")),
                    (9, s.tr("Exit", "Zakończ")),
                ] {
                    AppendMenuW(menu, 0, i, w(label).as_ptr());
                }
                let mut pt = [0; 2];
                GetCursorPos(pt.as_mut_ptr());
                SetForegroundWindow(h);
                let i = TrackPopupMenu(menu, 258, pt[0], pt[1], 0, h, 0);
                DestroyMenu(menu);
                action(h, i);
            }
            _ => {}
        },
        0x8011 => {
            tray(h, 1);
            InvalidateRect(h, 0, 0);
        }
        0x200 | 0x202 => {
            let id = hit((b & 65535) as i32, ((b >> 16) & 65535) as i32);
            if m == 0x202 {
                action(h, id)
            } else if get().hover != id {
                change(|s| s.hover = id);
                InvalidateRect(h, 0, 0);
            }
        }
        0x10 => {
            ShowWindow(h, 0);
        }
        0x11 => return 1,
        0xf => {
            let mut p = [0; 16];
            let dc = BeginPaint(h, p.as_mut_ptr());
            let d = CreateCompatibleDC(dc);
            let bmp = CreateCompatibleBitmap(dc, 820, 510);
            let old = SelectObject(d, bmp);
            draw(d, get());
            BitBlt(dc, 0, 0, 820, 510, d, 0, 0, 0xcc0020);
            SelectObject(d, old);
            DeleteObject(bmp);
            DeleteDC(d);
            EndPaint(h, p.as_ptr());
        }
        _ if m != 0 && m == TASK.load(std::sync::atomic::Ordering::Relaxed) => tray(h, 0),
        _ => return DefWindowProcW(h, m, a, b),
    }
    0
}
pub unsafe fn run() {
    let title = w(TITLE);
    if !cfg!(test) {
        for n in [
            r"Local\IiyamaHDRTray_V1",
            r"Local\Iiyama_GOB2701_HDR_Sync_v2",
        ] {
            if CreateMutexW(0, 0, w(n).as_ptr()) == 0 || GetLastError() == 183 {
                MessageBoxW(0,w("Exit the running HDR Tray first.\nNajpierw zamknij działającą aplikację HDR Tray.").as_ptr(),title.as_ptr(),64);
                return;
            }
        }
    }
    let instance = GetModuleHandleW(std::ptr::null());
    let class = [
        0,
        proc as *const () as H,
        0,
        instance,
        icon(101),
        LoadCursorW(0, 32512 as W),
        0,
        0,
        title.as_ptr() as H,
    ];
    if RegisterClassW(class.as_ptr()) == 0 {
        return;
    }
    let style = 0xca0000;
    let mut r = [0, 0, 820, 510];
    AdjustWindowRect(r.as_mut_ptr(), style, 0);
    let h = CreateWindowExW(
        0,
        title.as_ptr(),
        title.as_ptr(),
        style,
        i32::MIN,
        0,
        r[2] - r[0],
        r[3] - r[1],
        0,
        0,
        instance,
        0,
    );
    if h == 0 {
        return;
    }
    DwmSetWindowAttribute(h, 20, &1, 4);
    TASK.store(
        RegisterWindowMessageW(w("TaskbarCreated").as_ptr()),
        std::sync::atomic::Ordering::Relaxed,
    );
    let ok = RegisterPowerSettingNotification(h, POWER.as_ptr(), 0) != 0;
    change(|s| s.registered = ok);
    tray(h, 0);
    if cfg!(test) {
        std::thread::spawn(move || {
            std::thread::sleep(std::time::Duration::from_secs(2));
            unsafe {
                PostMessageW(h, 0x8010, 0, 0x999);
            }
        });
    } else {
        log("Start 2.0.0");
        if !get().enabled || !ok {
            show(h)
        }
        std::thread::spawn(move || worker(h));
    }
    let mut msg = [0; 8];
    while GetMessageW(msg.as_mut_ptr(), 0, 0, 0) > 0 {
        TranslateMessage(msg.as_ptr());
        DispatchMessageW(msg.as_ptr());
    }
}
include!("dashboard.rs");
#[cfg(test)]
mod preview {
    include!("preview.rs");
}
