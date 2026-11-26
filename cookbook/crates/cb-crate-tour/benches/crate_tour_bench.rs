use criterion::{Criterion, criterion_group, criterion_main};
fn bench(c: &mut Criterion) {
    c.bench_function("sum_1k", |b| b.iter(|| (0..1000u64).map(std::hint::black_box).sum::<u64>()));
}
criterion_group!(benches, bench);
criterion_main!(benches);
