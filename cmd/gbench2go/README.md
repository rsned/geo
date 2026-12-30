# gbench2go

`gbench2go` converts **C++ Google Benchmark JSON** (both open-source
`google/benchmark` and Google3 internal `*_ns` formats) and **Java JMH JSON**
(`-rf json -rff ...`) into Go `testing.B` format so C++, Java, and Go S2
Geometry benchmark results can be compared side-by-side with
`golang.org/x/perf/cmd/benchstat`.

## End-to-End Linux Walkthrough (C++ vs Go vs Java)

```bash
# 0. Install benchstat (requires Go 1.21+):
go install golang.org/x/perf/cmd/benchstat@latest

# 1. Build C++ s2geometry benchmarks in Release mode:
git clone https://github.com/google/s2geometry.git
cd s2geometry
cmake -S . -B build -DCMAKE_BUILD_TYPE=Release -DBUILD_TESTS=ON
cmake --build build -j"$(nproc)" --target s2cell_id_test s2cell_test s2loop_test s2edge_crosser_test

# 2. Run C++ benchmarks and write clean JSON via --benchmark_out
#    (--gtest_filter=-* skips unit tests; --benchmark_out avoids stdout noise):
./build/s2cell_id_test --gtest_filter=-* --benchmark_filter=BM_ \
  --benchmark_repetitions=5 --benchmark_out=/tmp/cpp_cellid.json --benchmark_out_format=json
./build/s2cell_test --gtest_filter=-* --benchmark_filter=BM_ \
  --benchmark_repetitions=5 --benchmark_out=/tmp/cpp_cell.json --benchmark_out_format=json
./build/s2loop_test --gtest_filter=-* --benchmark_filter=BM_ \
  --benchmark_repetitions=5 --benchmark_out=/tmp/cpp_loop.json --benchmark_out_format=json
./build/s2edge_crosser_test --gtest_filter=-* --benchmark_filter=BM_ \
  --benchmark_repetitions=5 --benchmark_out=/tmp/cpp_crosser.json --benchmark_out_format=json

# 3. (Optional) Build & run Java S2 JMH benchmarks on the same machine:
git clone https://github.com/google/s2-geometry-library-java.git
cd s2-geometry-library-java
mvn -DskipTests package
java -jar benchmarks/target/benchmarks.jar 'S2CellId|S2Cell|S2Loop|S2EdgeUtil' \
  -rf json -rff /tmp/java.json

# 4. Run Go S2 benchmarks on the same machine:
cd ../geo
go test -run=^$ -bench=. -benchmem -count=5 ./s2/... > /tmp/go.bench

# 5. Convert C++ and Java JSON to Go testing.B format, matching Go's cpu: header
#    (input format is auto-detected from '{' for Google Benchmark vs '[' for JMH):
CPU_LINE=$(awk '/^cpu: / {sub(/^cpu: /, ""); print; exit}' /tmp/go.bench)
go run ./cmd/gbench2go -cpu="${CPU_LINE}" \
  /tmp/cpp_cellid.json /tmp/cpp_cell.json /tmp/cpp_loop.json /tmp/cpp_crosser.json > /tmp/cpp.bench
go run ./cmd/gbench2go -cpu="${CPU_LINE}" /tmp/java.json > /tmp/java.bench

# 6. Compare C++ (baseline) vs Go (or 3-way C++ vs Java vs Go) with benchstat:
benchstat /tmp/cpp.bench /tmp/go.bench
benchstat /tmp/cpp.bench /tmp/java.bench /tmp/go.bench
# (If comparing across packages such as ./s1 and ./s2, pass: -ignore pkg,cpu)
```

## Flags

- `-format=auto|gbench|jmh` selects the input JSON parser (`auto` detects `{` vs `[`).
- `-map=false` keeps raw benchmark names without S2 name translation.
- `-real-time` emits wall-clock `real_time` instead of `cpu_time` (Google Benchmark only).
- `-include-aggregates` emits Google Benchmark `mean`/`median`/`stddev` summary rows (skipping dimensionless `cv`).
- `-pkg`, `-procs`, `-goos`, `-goarch`, and `-cpu` override the `benchstat` metadata headers.
