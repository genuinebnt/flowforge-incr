fn filled(bounds: &[u64], values: &[u64]) -> Timings {
    let t = Timings::new(bounds);
    for &v in values {
        t.record(v);
    }
    t
}

fn exact(sorted: &[u64], q: f64) -> u64 {
    sorted[((q * sorted.len() as f64).ceil() as usize).max(1) - 1]
}

fn check_quantile(t: &Timings, sorted: &[u64], q: f64) {
    let want = exact(sorted, q);
    let got = t.quantile(q);
    let top = want.saturating_add(want / 8).min(sorted[sorted.len() - 1]);
    check!(format!("quantile({q}) of {} values: exact {want}, got {got:?}", sorted.len()), got.is_some_and(|g| g >= want && g <= top), true);
}
