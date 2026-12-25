const WHITE: u32 = 0xf5f5f5;
const DIM: u32 = 0xaaa9a8;
const MINT: u32 = 0xd2f397;
fn mode(v: Option<bool>) -> &'static str {
    match v {
        Some(true) => "HDR",
        Some(false) => "SDR",
        None => "—",
    }
}
fn pause(s: State) -> &'static str {
    if s.enabled {
        s.tr("Pause sync", "Wstrzymaj")
    } else {
        s.tr("Enable sync", "Włącz synchronizację")
    }
}
unsafe fn card(d: H, x: i32, y: i32, a: i32, b: i32, r: i32, c: u32) {
    let br = CreateSolidBrush(c);
    let old = SelectObject(d, br);
    SelectObject(d, GetStockObject(8));
    RoundRect(d, x, y, x + a, y + b, r, r);
    SelectObject(d, old);
    DeleteObject(br);
}
unsafe fn txt(d: H, x: i32, y: i32, size: i32, c: u32, t: &str) {
    let font = CreateFontW(
        -size,
        0,
        0,
        0,
        if size >= 15 { 600 } else { 400 },
        0,
        0,
        0,
        1,
        0,
        0,
        5,
        0,
        w("Segoe UI").as_ptr(),
    );
    let old = SelectObject(d, font);
    SetTextColor(d, c);
    let v = w(t);
    TextOutW(d, x, y, v.as_ptr(), v.len() as i32 - 1);
    SelectObject(d, old);
    DeleteObject(font);
}
const BUTTONS: [(i32, i32, i32, i32); 8] = [
    (24, 244, 198, 44),
    (24, 298, 198, 44),
    (244, 244, 552, 54),
    (244, 302, 552, 54),
    (244, 360, 552, 54),
    (244, 418, 552, 54),
    (24, 352, 198, 44),
    (24, 418, 198, 44),
];
fn hit(x: i32, y: i32) -> i32 {
    BUTTONS
        .iter()
        .position(|&(a, b, u, v)| x >= a && x < a + u && y >= b && y < b + v)
        .map_or(0, |i| i as i32 + 2)
}
unsafe fn draw(d: H, s: State) {
    SetBkMode(d, 1);
    card(d, -1, -1, 822, 512, 0, 0x0d0c0c);
    DrawIconEx(d, 24, 20, icon(101), 32, 32, 0, 0, 3);
    txt(d, 68, 21, 21, WHITE, TITLE);
    txt(d, 592, 26, 14, DIM, "G-Master   /   Titan Falcon");
    for (i, (title, value, sub)) in [
        ("Windows", mode(s.win), "Win  +  Alt  +  B"),
        (
            "iiyama",
            mode(s.panel),
            s.tr("Last DDC/CI reading", "Ostatni odczyt DDC/CI"),
        ),
        (
            s.tr("Synchronization", "Synchronizacja"),
            s.label(),
            s.tr("Automatic HDR", "Automatyczny HDR"),
        ),
    ]
    .iter()
    .enumerate()
    {
        let x = 24 + 260 * i as i32;
        let c = if i == 2 && s.ready() && !s.error && s.win.is_some() && s.panel == s.win {
            MINT
        } else {
            WHITE
        };
        card(
            d,
            x,
            72,
            252,
            144,
            36,
            if i == 2 { 0x494543 } else { 0x302e2e },
        );
        card(
            d,
            x + 1,
            73,
            250,
            142,
            34,
            if i == 2 { 0x222321 } else { 0x191818 },
        );
        txt(d, x + 18, 88, 15, WHITE, title);
        txt(d, x + 18, 119, if i == 2 { 19 } else { 32 }, c, value);
        txt(d, x + 18, 180, 14, DIM, sub);
        if i != 2 {
            for j in 0..12 {
                let height = if *value == "HDR" {
                    6 + j * j / 4
                } else {
                    6 + j
                };
                card(
                    d,
                    x + 154 + j * 6,
                    159 - height,
                    4,
                    height,
                    4,
                    if *value == "—" {
                        0x363434
                    } else if *value == "HDR" {
                        MINT
                    } else {
                        0xc6b5aa
                    },
                );
            }
        }
    }
    card(d, 232, 232, 576, 242, 30, 0x141313);
    let labels = [
        pause(s),
        s.tr("Check monitor", "Sprawdź monitor"),
        s.tr("Launch with Windows", "Uruchamiaj z Windows"),
        s.tr("Sync after wake", "Synchronizuj po wybudzeniu"),
        s.tr(
            "Slower Windows checks  ·  2.5 s",
            "Rzadsze odczyty Windows  ·  2,5 s",
        ),
        s.tr("Language", "Język"),
        s.tr("Open log", "Otwórz dziennik"),
        s.tr("Exit app", "Zakończ program"),
    ];
    for (i, &(x, y, a, b)) in BUTTONS.iter().enumerate() {
        let active = i == 0;
        let hover = s.hover == i as i32 + 2;
        card(
            d,
            x,
            y,
            a,
            b,
            18,
            if hover {
                0x393735
            } else if active {
                0xedecea
            } else {
                0x212020
            },
        );
        txt(
            d,
            x + 16,
            y + b / 2 - 10,
            15,
            if active && !hover { 0x141414 } else { WHITE },
            labels[i],
        );
        if (2..5).contains(&i) {
            let on = [s.auto, s.resume, s.slow][i - 2];
            card(d, 734, y + 16, 42, 22, 22, if on { MINT } else { 0x535151 });
            card(
                d,
                if on { 757 } else { 737 },
                y + 19,
                16,
                16,
                16,
                if on { 0x202020 } else { WHITE },
            );
        }
        if i == 5 {
            txt(d, 706, y + 17, 15, MINT, s.tr("English", "Polski"))
        }
    }
    txt(d, 26, 480, 13, DIM, "v2.0.0   /   BETA");
    txt(d, 590, 480, 13, DIM, "GOB2701QSC-B1    ·    DDC/CI");
}
