use super::*;
#[link(name = "gdi32")]
extern "system" {
    fn CreateDIBSection(d: H, p: *const i32, u: u32, b: *mut *mut u8, h: H, o: u32) -> H;
    fn GdiFlush() -> i32;
}
#[test]
#[ignore]
fn preview() {
    unsafe {
        let dc = CreateCompatibleDC(0);
        let mut data = std::ptr::null_mut();
        let bm = CreateDIBSection(
            dc,
            [40, 820, -510, 0x200001, 0, 0, 0, 0, 0, 0].as_ptr(),
            0,
            &mut data,
            0,
            0,
        );
        assert_ne!(bm, 0);
        let prev = SelectObject(dc, bm);
        draw(
            dc,
            State {
                pl: true,
                registered: true,
                enabled: true,
                lit: true,
                auto: true,
                resume: true,
                win: Some(true),
                panel: Some(true),
                ..Default::default()
            },
        );
        GdiFlush();
        fs::write(
            "target/preview.raw",
            std::slice::from_raw_parts(data, 820 * 510 * 4),
        )
        .unwrap();
        SelectObject(dc, prev);
        DeleteObject(bm);
        DeleteDC(dc);
    }
}
#[test]
fn events() {
    unsafe {
        let mut event = [0u8; 24];
        event[..16].copy_from_slice(&POWER);
        event[16] = 4;
        change(|s| {
            s.registered = true;
            s.enabled = true;
        });
        for (typ, val, expected) in [
            (0x8013, 1, true),
            (0x8013, 2, false),
            (0x8013, 0, false),
            (4, 0, false),
            (18, 0, false),
            (0x8013, 1, true),
        ] {
            event[20] = val;
            proc(0, 0x218, typ, event.as_ptr() as H);
            assert_eq!(get().ready(), expected);
        }
    }
}
#[test]
#[ignore]
fn native_session() {
    change(|s| *s = State::default());
    unsafe { run() };
    assert!(get().registered);
    println!("Session active: {}", get().awake());
}

#[test]
#[ignore]
fn hardware_read() {
    change(|s| *s = State::default());
    unsafe { run() }
    assert!(get().awake());
    let screen = display::screen().unwrap();
    let mut attempted = false;
    let value = display::sync(&screen, false, &mut attempted, || get().awake());
    println!("Windows HDR={} monitor HDR={:?}", screen.hdr, value);
    assert!(!attempted);
    assert!(value.is_some());
}
