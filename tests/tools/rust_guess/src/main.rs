// Golden vectors from mime_guess 2.0.5. Usage: rust_guess queries.txt out.tsv
// queries: lines "E<TAB>ext" or "T<TAB>mime".
use std::fs;

fn main() {
    let a: Vec<String> = std::env::args().collect();
    let text = fs::read_to_string(&a[1]).unwrap();
    let mut out = String::new();
    for line in text.lines() {
        let (kind, q) = line.split_once('\t').unwrap();
        if kind == "E" {
            let r = mime_guess::from_ext(q);
            let v: Vec<String> = r.iter().map(|m| m.essence_str().to_string()).collect();
            out.push_str(&format!("E\t{}\t{}\n", q, v.join(" ")));
        } else {
            let (t, s) = q.split_once('/').unwrap();
            let r = mime_guess::get_extensions(t, s);
            let v: Vec<&str> = r.map(|e| e.to_vec()).unwrap_or_default();
            out.push_str(&format!("T\t{}\t{}\n", q, v.join(" ")));
        }
    }
    fs::write(&a[2], out).unwrap();
}
