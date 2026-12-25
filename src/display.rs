#[link(name = "user32")]
extern "system" {
    fn QueryDisplayConfig(
        flags: u32,
        n: *mut u32,
        p: *mut [u32; 18],
        m: *mut u32,
        modes: *mut [u64; 8],
        top: usize,
    ) -> i32;
    fn DisplayConfigGetDeviceInfo(p: *mut u32) -> i32;
    fn EnumDisplayMonitors(
        dc: usize,
        r: usize,
        f: unsafe extern "system" fn(usize, usize, usize, usize) -> i32,
        data: usize,
    ) -> i32;
    fn GetMonitorInfoW(h: usize, p: *mut u32) -> i32;
}
#[link(name = "dxva2")]
extern "system" {
    fn GetNumberOfPhysicalMonitorsFromHMONITOR(h: usize, n: *mut u32) -> i32;
    fn GetPhysicalMonitorsFromHMONITOR(h: usize, n: u32, p: *mut Monitor) -> i32;
    fn DestroyPhysicalMonitor(h: usize) -> i32;
    fn GetCapabilitiesStringLength(h: usize, n: *mut u32) -> i32;
    fn CapabilitiesRequestAndCapabilitiesReply(h: usize, p: *mut u8, n: u32) -> i32;
    fn GetVCPFeatureAndVCPFeatureReply(
        h: usize,
        c: u8,
        t: *mut u32,
        v: *mut u32,
        m: *mut u32,
    ) -> i32;
    fn SetVCPFeature(h: usize, c: u8, v: u32) -> i32;
}
fn name(d: &[u32]) -> String {
    let v: Vec<_> = d
        .iter()
        .flat_map(|&x| [x as u16, (x >> 16) as u16])
        .take_while(|&x| x != 0)
        .collect();
    String::from_utf16_lossy(&v)
}
fn info<const N: usize>(t: u32, id: &[u32]) -> Option<[u32; N]> {
    let mut d = [0; N];
    d[0] = t;
    d[1] = (N * 4) as u32;
    d[2..5].copy_from_slice(&id[..3]);
    (unsafe { DisplayConfigGetDeviceInfo(d.as_mut_ptr()) } == 0).then_some(d)
}
fn matches_model(path: &str, label: &str) -> bool {
    let id = path.split('#').nth(1).unwrap_or_default();
    matches!(id, "IVM7665" | "IVM7666")
        && (label.trim() == "PL2701QS" || label.contains("GOB2701QSC"))
}
#[derive(Debug, PartialEq, Clone)]
pub struct Screen {
    pub gdi: String,
    path: String,
    pub hdr: bool,
}
pub fn screen() -> Option<Screen> {
    // x64 DISPLAYCONFIG_PATH_INFO 72 bytes, MODE_INFO 64 bytes.
    let mut paths = [[0; 18]; 32];
    let mut modes = [[0; 8]; 128];
    let (mut n, mut m) = (32, 128);
    if unsafe { QueryDisplayConfig(2, &mut n, paths.as_mut_ptr(), &mut m, modes.as_mut_ptr(), 0) }
        != 0
    {
        return None;
    }
    let paths = &paths[..n as usize];
    let mut found = None;
    for p in paths {
        let target = &p[5..];
        let d = info::<105>(2, target)?;
        let label = name(&d[9..41]).to_uppercase();
        let path = name(&d[41..]).to_uppercase();
        #[cfg(test)]
        println!("{} {:?}", label, path.split('#').nth(1));
        if !matches_model(&path, &label) {
            continue;
        }
        if found.is_some() || paths.iter().filter(|x| x[..3] == p[..3]).count() != 1 {
            return None;
        }
        let hdr = if let Some(c) = info::<9>(15, target) {
            if c[5] & 16 == 0 {
                return None;
            }
            c[8] == 2
        } else {
            let c = info::<8>(9, target)?;
            if c[5] & 1 == 0 {
                return None;
            }
            c[5] & 2 != 0
        };
        found = Some(Screen {
            gdi: name(&info::<21>(1, p)?[5..]),
            path,
            hdr,
        })
    }
    found
}
struct Lookup(String, usize);
unsafe extern "system" fn lookup(h: usize, _: usize, _: usize, l: usize) -> i32 {
    let l = &mut *(l as *mut Lookup);
    let mut d = [0; 26];
    d[0] = 104;
    if GetMonitorInfoW(h, d.as_mut_ptr()) != 0 && name(&d[10..]) == l.0 {
        l.1 = h
    }
    1
}
#[repr(C)]
struct Monitor {
    handle: usize,
    description: [u16; 128],
}
const _: () = assert!(size_of::<Monitor>() == 264);
struct Physical(usize);
impl Drop for Physical {
    fn drop(&mut self) {
        unsafe {
            DestroyPhysicalMonitor(self.0);
        }
    }
}
impl Physical {
    fn read(&self) -> Option<bool> {
        let mut v = 2;
        if unsafe { GetVCPFeatureAndVCPFeatureReply(self.0, 0xe9, &mut 0, &mut v, &mut 0) } != 0
            && v <= 1
        {
            Some(v == 1)
        } else {
            None
        }
    }
}
pub fn sync(
    s: &Screen,
    write: bool,
    attempted: &mut bool,
    ready: impl Fn() -> bool,
) -> Option<bool> {
    unsafe {
        let mut l = Lookup(s.gdi.clone(), 0);
        let mut n = 0;
        let mut buf = Monitor {
            handle: 0,
            description: [0; 128],
        };
        if !ready()
            || EnumDisplayMonitors(0, 0, lookup, &mut l as *mut Lookup as usize) == 0
            || l.1 == 0
            || !ready()
            || GetNumberOfPhysicalMonitorsFromHMONITOR(l.1, &mut n) == 0
            || n != 1
            || !ready()
            || GetPhysicalMonitorsFromHMONITOR(l.1, 1, &mut buf) == 0
        {
            return None;
        }
        let h = Physical(buf.handle);
        let mut caps = [0; 4096];
        if !ready()
            || GetCapabilitiesStringLength(h.0, &mut n) == 0
            || !(10..=4096).contains(&n)
            || !ready()
            || CapabilitiesRequestAndCapabilitiesReply(h.0, caps.as_mut_ptr(), n) == 0
            || !caps
                .windows(10)
                .any(|w| w.eq_ignore_ascii_case(b"model(rtk)"))
            || !ready()
        {
            return None;
        }
        let before = h.read()?;
        if !write || before == s.hdr {
            return Some(before);
        }
        if !ready() || screen().as_ref() != Some(s) || !ready() || h.read()? != before || !ready() {
            return None;
        }
        *attempted = true;
        if SetVCPFeature(h.0, 0xe9, s.hdr as u32) == 0 {
            return None;
        }
        std::thread::sleep(std::time::Duration::from_millis(950));
        if !ready() {
            return None;
        }
        h.read()
    }
}
#[test]
fn identity() {
    assert!(matches_model("X#IVM7666#", "PL2701QS"));
    assert!(!matches_model("X#OTHER#", "PL2701QS"));
    assert!(!matches_model("X#IVM7665#", "UNKNOWN"))
}
#[test]
fn probe() {
    println!("{:?}", screen().map(|s| (s.gdi, s.hdr)))
}
