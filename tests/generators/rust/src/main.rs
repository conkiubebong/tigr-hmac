// Cross-checks tests/vectors/mac_kdf.txt (made by the Go generator) with the
// RustCrypto crates hmac, hkdf and pbkdf2. Usage: cargo run --release -- ../../vectors/mac_kdf.txt
use hmac::{Hmac, Mac};
use sha2::{Sha224, Sha256, Sha384, Sha512};

macro_rules! per_alg {
    ($alg:expr, $body:ident) => {
        match $alg {
            "sha224" => $body!(Sha224),
            "sha256" => $body!(Sha256),
            "sha384" => $body!(Sha384),
            "sha512" => $body!(Sha512),
            _ => panic!("alg"),
        }
    };
}

fn main() {
    let path = std::env::args().nth(1).expect("vector file");
    let text = std::fs::read_to_string(path).unwrap();
    let (mut a, mut b, mut c) = (0, 0, 0);
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        match f[0] {
            "hmac" => {
                let key = hex::decode(f[2]).unwrap();
                let msg = hex::decode(f[3]).unwrap();
                macro_rules! go { ($h:ty) => {{ let mut m = <Hmac<$h> as Mac>::new_from_slice(&key).unwrap(); m.update(&msg); hex::encode(m.finalize().into_bytes()) }}; }
                let got = per_alg!(f[1], go);
                assert_eq!(got, f[4]);
                a += 1;
            }
            "hkdf" => {
                let salt = hex::decode(f[2]).unwrap();
                let ikm = hex::decode(f[3]).unwrap();
                let info = hex::decode(f[4]).unwrap();
                let len: usize = f[5].parse().unwrap();
                macro_rules! go { ($h:ty) => {{
                    let hk = hkdf::Hkdf::<$h>::new(if salt.is_empty() { None } else { Some(&salt[..]) }, &ikm);
                    let mut okm = vec![0u8; len];
                    hk.expand(&info, &mut okm).unwrap();
                    hex::encode(okm)
                }}; }
                let got = per_alg!(f[1], go);
                assert_eq!(got, f[6]);
                b += 1;
            }
            "pbkdf2" => {
                let pw = hex::decode(f[2]).unwrap();
                let salt = hex::decode(f[3]).unwrap();
                let iters: u32 = f[4].parse().unwrap();
                let len: usize = f[5].parse().unwrap();
                macro_rules! go { ($h:ty) => {{
                    let mut dk = vec![0u8; len];
                    pbkdf2::pbkdf2_hmac::<$h>(&pw, &salt, iters, &mut dk);
                    hex::encode(dk)
                }}; }
                let got = per_alg!(f[1], go);
                assert_eq!(got, f[6]);
                c += 1;
            }
            _ => panic!("kind"),
        }
    }
    println!("rust agrees: {} hmac, {} hkdf, {} pbkdf2 vectors", a, b, c);
}
