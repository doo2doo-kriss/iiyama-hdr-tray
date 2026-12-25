use std::{fs, path::PathBuf, process::Command};
fn main() {
    println!("cargo:rerun-if-changed=build.rs");
    let mut rc = String::new();
    for (i, color) in [
        [151, 243, 210],
        [177, 185, 203],
        [255, 182, 112],
        [121, 137, 255],
    ]
    .into_iter()
    .enumerate()
    {
        let mut ico = vec![0, 0, 1, 0, 5, 0];
        let mut data = vec![];
        for n in [16i32, 32, 48, 64, 256] {
            let mut img = vec![];
            for v in [40, n, n * 2, 0x200001, 0, n * n * 4, 0, 0, 0, 0] {
                img.extend(v.to_le_bytes())
            }
            for y in (0..n).rev() {
                for x in 0..n {
                    let (mut a, mut b, mut g, mut r) = (0u32, 0u32, 0u32, 0u32);
                    for j in 0..16 {
                        let u = ((x * 4 + j % 4) as f32 + 0.5) * 16. / n as f32 - 32.;
                        let v = ((y * 4 + j / 4) as f32 + 0.5) * 16. / n as f32 - 32.;
                        let round = |w: f32, h: f32, k: f32| {
                            (u.abs() - w + k).max(0.).powi(2)
                                + ((v + 4.).abs() - h + k).max(0.).powi(2)
                                <= k * k
                        };
                        let ring = round(31., 23., 9.) && !round(26., 18., 4.);
                        let sun = u * u + (v + 4.).powi(2) < 169.;
                        let base = v >= 22. && v < 27. && u.abs() < 15.;
                        if ring || base || sun || round(26., 18., 4.) {
                            let c = if ring
                                || base
                                || sun && (u >= 0. || u * u + (v + 4.).powi(2) > 81.)
                            {
                                color
                            } else {
                                [16, 19, 25]
                            };
                            a += 1;
                            r += c[0];
                            g += c[1];
                            b += c[2];
                        }
                    }
                    let q = a.max(1);
                    img.extend([
                        (b / q) as u8,
                        (g / q) as u8,
                        (r / q) as u8,
                        (a * 255 / 16) as u8,
                    ]);
                }
            }
            img.resize(img.len() + ((n + 31) / 32 * 4 * n) as usize, 0);
            ico.extend([n as u8, n as u8, 0, 0, 1, 0, 32, 0]);
            ico.extend((img.len() as u32).to_le_bytes());
            ico.extend((86 + data.len() as u32).to_le_bytes());
            data.extend(img);
        }
        ico.extend(data);
        let file = if i == 0 {
            "app".to_owned()
        } else {
            i.to_string()
        };
        fs::write(format!("assets/{file}.ico"), ico).unwrap();
        rc += &format!("{} ICON \"assets/{file}.ico\"\n", 101 + i);
    }
    let out = PathBuf::from(std::env::var("OUT_DIR").unwrap());
    let res = out.join("app.res");
    let f = out.join("app.rc");
    fs::write(&f, rc).unwrap();
    let sdk = fs::read_dir(r"C:\Program Files (x86)\Windows Kits\10\bin")
        .unwrap()
        .flatten()
        .map(|e| e.path().join(r"x64\rc.exe"))
        .filter(|p| p.exists())
        .max()
        .unwrap();
    assert!(Command::new(sdk)
        .arg("/fo")
        .arg(&res)
        .arg(f)
        .status()
        .unwrap()
        .success());
    println!("cargo:rustc-link-arg={}", res.display());
}
