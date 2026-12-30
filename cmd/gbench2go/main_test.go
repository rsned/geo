// Copyright 2026 Google Inc. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertGoogleBenchmarkJSON(t *testing.T) {
	const sampleJSON = `{
  "context": {
    "date": "2026-12-30T00:00:00+00:00",
    "host_name": "testbox",
    "num_cpus": 64,
    "mhz_per_cpu": 2450,
    "cpu_info": "AMD EPYC 7B13"
  },
  "benchmarks": [
    {
      "name": "BM_ToToken/10/repeats:2",
      "run_name": "BM_ToToken/10/repeats:2",
      "run_type": "iteration",
      "iterations": 5000000,
      "real_time": 12.8,
      "cpu_time": 12.5,
      "time_unit": "ns"
    },
    {
      "name": "BM_ToToken/10/repeats:2",
      "run_name": "BM_ToToken/10/repeats:2",
      "run_type": "iteration",
      "iterations": 5000000,
      "real_time": 13.0,
      "cpu_time": 12.7,
      "time_unit": "ns"
    },
    {
      "name": "BM_ToToken/10/repeats:2_mean",
      "run_name": "BM_ToToken/10/repeats:2",
      "run_type": "aggregate",
      "aggregate_name": "mean",
      "iterations": 2,
      "real_time": 12.9,
      "cpu_time": 12.6,
      "time_unit": "ns"
    },
    {
      "name": "BM_S2EncodePointsCompressed/1024/20/manual_time",
      "run_name": "BM_S2EncodePointsCompressed/1024/20/manual_time",
      "run_type": "iteration",
      "iterations": 20000,
      "real_time": 42.5,
      "cpu_time": 40.0,
      "time_unit": "us",
      "bytes_per_second": 250000000,
      "items_per_second": 25600000
    },
    {
      "name": "BM_MayIntersectBulging",
      "run_name": "BM_MayIntersectBulging",
      "run_type": "iteration",
      "iterations": 1000,
      "real_time": 0.15,
      "cpu_time": 0.125,
      "time_unit": "ms"
    },
    {
      "name": "BM_CustomSlowCase/threads:4",
      "run_name": "BM_CustomSlowCase/threads:4",
      "run_type": "iteration",
      "iterations": 10,
      "real_time": 1.5,
      "cpu_time": 1.2,
      "time_unit": "s"
    },
    {
      "name": "BM_BrokenCase",
      "run_name": "BM_BrokenCase",
      "run_type": "iteration",
      "iterations": 0,
      "cpu_time": 0,
      "time_unit": "ns",
      "error_occurred": true,
      "error_message": "skipped"
    }
  ]
}`

	cfg := config{
		mapNames: true,
		pkg:      "github.com/golang/geo/s2",
		goos:     "linux",
		goarch:   "amd64",
	}
	var out bytes.Buffer
	if err := convert(strings.NewReader(sampleJSON), &out, cfg); err != nil {
		t.Fatalf("convert failed: %v", err)
	}

	want := strings.Join([]string{
		"goos: linux",
		"goarch: amd64",
		"pkg: github.com/golang/geo/s2",
		"cpu: AMD EPYC 7B13",
		"BenchmarkCellIDToToken/level=10-64\t5000000\t12.50 ns/op",
		"BenchmarkCellIDToToken/level=10-64\t5000000\t12.70 ns/op",
		"BenchmarkEncodePointsCompressed/points=1024/level=20-64\t20000\t40000.0 ns/op\t250.0 MB/s\t25600000.0 items/sec",
		"BenchmarkCapIntersectsCell/kind=bulging-64\t1000\t125000.0 ns/op",
		"BenchmarkCustomSlowCase-64\t10\t1200000000.0 ns/op",
		"",
	}, "\n")

	if got := out.String(); got != want {
		t.Errorf("convert output mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestConvertFlagsRealTimeAndAggregatesAndNoMap(t *testing.T) {
	const sampleJSON = `{
  "context": { "num_cpus": 8, "mhz_per_cpu": 3000 },
  "benchmarks": [
    {
      "name": "BM_ToToken/20/repeats:5_median",
      "run_name": "BM_ToToken/20/repeats:5",
      "run_type": "aggregate",
      "aggregate_name": "median",
      "iterations": 0,
      "real_time": 9.5,
      "cpu_time": 8.0,
      "time_unit": "ns"
    },
    {
      "name": "BM_ToToken/20/repeats:5_cv",
      "run_name": "BM_ToToken/20/repeats:5",
      "run_type": "aggregate",
      "aggregate_name": "cv",
      "iterations": 5,
      "real_time": 0.02,
      "cpu_time": 0.01,
      "time_unit": "ns"
    }
  ]
}`
	cfg := config{
		mapNames:          false,
		useRealTime:       true,
		includeAggregates: true,
		procs:             4,
	}
	var out bytes.Buffer
	if err := convert(strings.NewReader(sampleJSON), &out, cfg); err != nil {
		t.Fatalf("convert failed: %v", err)
	}
	want := "cpu: 8 CPUs @ 3000 MHz\nBenchmarkToToken/20_median-4\t1\t9.5 ns/op\n"
	if got := out.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}

	// Verify mapped names also preserve aggregate suffixes when /repeats:N is present.
	cfg.mapNames = true
	cfg.cpu = "Custom CPU"
	out.Reset()
	if err := convert(strings.NewReader(sampleJSON), &out, cfg); err != nil {
		t.Fatalf("convert mapped failed: %v", err)
	}
	wantMapped := "cpu: Custom CPU\nBenchmarkCellIDToToken/level=20_median-4\t1\t9.5 ns/op\n"
	if got := out.String(); got != wantMapped {
		t.Errorf("mapped got:\n%s\nwant:\n%s", got, wantMapped)
	}
}

func TestFormatCPUHeader(t *testing.T) {
	if got := formatCPUHeader("Override", gbenchContext{CPUInfo: "Ignored"}); got != "Override" {
		t.Errorf("override = %q, want Override", got)
	}
	if got := formatCPUHeader("", gbenchContext{HostName: "myhost"}); got != "myhost" {
		t.Errorf("hostname fallback = %q, want myhost", got)
	}
	if got := formatCPUHeader("", gbenchContext{}); got != "" {
		t.Errorf("empty = %q, want empty", got)
	}
}

func TestFormatBenchmarkNameMappings(t *testing.T) {
	tests := []struct {
		raw      string
		mapNames bool
		want     string
	}{
		{"BM_E6ToRadians", true, "BenchmarkAngleE6ToRadians"},
		{"BM_STtoIJ/repeats:5", true, "BenchmarkSTtoIJ"},
		{"BM_EdgeOrVertexCrossing", true, "BenchmarkEdgeOrVertexCrossing"},
		{"BM_CrossingSign", true, "BenchmarkCrossingSign"},
		{"BM_RobustCrosserEdgesCross", true, "BenchmarkEdgeCrosserChainCrossingSign"},
		{"BM_LoopContainsPoint/4", true, "BenchmarkLoopContainsPoint/vertices=4"},
		{"BM_ContainsPoint/4k", true, "BenchmarkLoopContainsPoint/vertices=4096"},
		{"BM_GetArea/256", true, "BenchmarkLoopArea/vertices=256"},
		{"BM_IsValid/2k", true, "BenchmarkLoopValidate/vertices=2048"},
		{"BM_level/10", true, "BenchmarkCellIDLevel/level=10"},
		{"BM_child_position/30", true, "BenchmarkCellIDChildPosition/level=30"},
		{"BM_GetDistanceToPoint", true, "BenchmarkCellDistanceToPoint"},
		{"BM_GetDistanceToEdge", true, "BenchmarkCellDistanceToEdge"},
		{"BM_GetDistanceToCell", true, "BenchmarkCellDistanceToCell"},
		{"BM_GetDistanceToCellSameFace", true, "BenchmarkCellDistanceToCellSameFace"},
		{"BM_DistanceToCellSameFace/20", true, "BenchmarkCellDistanceToCellSameFace/level=20"},
		{"BM_PolygonShapeGetEdge/64/256", true, "BenchmarkPolygonShapeEdge/loops=64/vertices=256"},
		{"BM_ToToken/level=30", true, "BenchmarkCellIDToToken/level=30"},
		{"BM_ToPoint", true, "BenchmarkCellIDToPoint/level=30"},
		{"BM_FromPoint/1k", true, "BenchmarkCellIDFromPoint/1024"},
		{"BM_Construction/1k", true, "BenchmarkShapeIndexBuild/gen=fractal/edges=1024"},
		{"BM_FindIntersectingCapCoverings/100", true, "BenchmarkCellIndexFindIntersectingCapCoverings/unions=100"},
		{"BM_ToToken/10", false, "BenchmarkToToken/10"},
		{"BenchmarkAlreadyGo/foo\u00a0bar", true, "BenchmarkAlreadyGo/foo_bar"},
		{"CustomName", true, "BenchmarkCustomName"},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			if got := formatBenchmarkName(tc.raw, tc.mapNames); got != tc.want {
				t.Errorf("formatBenchmarkName(%q, %v) = %q, want %q", tc.raw, tc.mapNames, got, tc.want)
			}
		})
	}
}

func TestConvertErrors(t *testing.T) {
	t.Run("invalid JSON", func(t *testing.T) {
		var out bytes.Buffer
		if err := convert(strings.NewReader("{bad"), &out, config{}); err == nil {
			t.Errorf("expected error on invalid JSON, got nil")
		}
	})
	t.Run("trailing JSON", func(t *testing.T) {
		const raw = `{"benchmarks":[]} {"extra":true}`
		var out bytes.Buffer
		if err := convert(strings.NewReader(raw), &out, config{}); err == nil {
			t.Errorf("expected error on trailing JSON, got nil")
		}
	})
	t.Run("negative duration", func(t *testing.T) {
		const raw = `{"benchmarks":[{"name":"BM_X","iterations":1,"cpu_time":-1,"time_unit":"ns"}]}`
		var out bytes.Buffer
		if err := convert(strings.NewReader(raw), &out, config{}); err == nil {
			t.Errorf("expected error on negative duration, got nil")
		}
	})
	t.Run("unsupported time_unit", func(t *testing.T) {
		const raw = `{"benchmarks":[{"name":"BM_X","iterations":1,"cpu_time":1,"time_unit":"ps"}]}`
		var out bytes.Buffer
		if err := convert(strings.NewReader(raw), &out, config{}); err == nil {
			t.Errorf("expected error on unsupported time_unit, got nil")
		}
	})
	t.Run("missing timing field", func(t *testing.T) {
		const raw = `{"benchmarks":[{"name":"BM_X","iterations":1,"real_time_ns":10}]}`
		var out bytes.Buffer
		if err := convert(strings.NewReader(raw), &out, config{}); err == nil {
			t.Errorf("expected error when cpu_time/cpu_time_ns is omitted, got nil")
		}
	})
}

func TestRunFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cpp.json")
	const payload = `{"context":{"num_cpus":4},"benchmarks":[{"name":"BM_STtoIJ","iterations":100,"cpu_time":5.5,"time_unit":"ns"}]}`
	if err := os.WriteFile(path, []byte(payload), 0o600); err != nil {
		t.Fatalf("write temp json: %v", err)
	}

	var out bytes.Buffer
	cfg := config{mapNames: true}
	if err := runFiles([]string{"-", path}, strings.NewReader(payload), &out, cfg); err != nil {
		t.Fatalf("runFiles failed: %v", err)
	}
	if got := strings.Count(out.String(), "BenchmarkSTtoIJ-4\t100\t5.5 ns/op\n"); got != 2 {
		t.Errorf("expected 2 benchmark lines (stdin + file), got %d:\n%s", got, out.String())
	}

	// Verify a subsequent file without CPU context clears the previous cpu: header.
	withCPU := filepath.Join(dir, "with_cpu.json")
	if err := os.WriteFile(withCPU, []byte(`{"context":{"num_cpus":4,"cpu_info":"TestCPU"},"benchmarks":[{"name":"BM_STtoIJ","iterations":10,"cpu_time":5.5,"time_unit":"ns"}]}`), 0o600); err != nil {
		t.Fatalf("write with_cpu.json: %v", err)
	}
	out.Reset()
	if err := runFiles([]string{withCPU, path}, nil, &out, cfg); err != nil {
		t.Fatalf("runFiles cpu-clear failed: %v", err)
	}
	if !strings.Contains(out.String(), "cpu: TestCPU\n") || !strings.Contains(out.String(), "cpu:\n") {
		t.Errorf("expected cpu: header to be set then cleared across files, got:\n%s", out.String())
	}

	if err := runFiles([]string{filepath.Join(dir, "missing.json")}, nil, &out, cfg); err == nil {
		t.Errorf("expected error for missing file, got nil")
	}
}

func TestConvertGoogle3NSFormat(t *testing.T) {
	const raw = `{
  "context": { "hostname": "devbox", "num_cpus": 64 },
  "benchmarks": [
    { "name": "BM_ToPointRaw", "iterations": 8000000, "cpu_time_ns": 17.37, "real_time_ns": 17.50 }
  ]
}`
	var out bytes.Buffer
	if err := convert(strings.NewReader(raw), &out, config{mapNames: true}); err != nil {
		t.Fatalf("convert failed: %v", err)
	}
	want := "cpu: devbox\nBenchmarkCellIDToPointRaw/level=30-64\t8000000\t17.37 ns/op\n"
	if got := out.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestConvertJMHJSON(t *testing.T) {
	const sampleJMH = `[
  {
    "benchmark": "com.google.common.geometry.benchmarks.S2CellIdBenchmark$RandomCellIdsAtLevelState.toToken",
    "mode": "avgt",
    "threads": 1,
    "forks": 1,
    "params": { "level": "10" },
    "primaryMetric": {
      "score": 14.5,
      "scoreUnit": "ns/op",
      "rawData": [[14.2, 14.5, 14.8]]
    }
  },
  {
    "benchmark": "com.google.common.geometry.benchmarks.S2LoopBenchmark.LoopWithSampledPointsState.containsPoint",
    "mode": "avgt",
    "params": { "numVertices": "64" },
    "primaryMetric": {
      "score": 0.25,
      "scoreUnit": "us/op",
      "rawData": [[0.24, 0.26]]
    }
  },
  {
    "benchmark": "com.google.common.geometry.benchmarks.S2CellIdBenchmark.EvenlySpacedLeafCellIdsState.toPointRaw",
    "mode": "thrpt",
    "primaryMetric": {
      "score": 50000000.0,
      "scoreUnit": "ops/s"
    }
  },
  {
    "benchmark": "com.google.common.geometry.benchmarks.S2CellBenchmark.GetDistanceState.getDistanceToEdge",
    "mode": "avgt",
    "primaryMetric": {
      "score": 420.0,
      "scoreUnit": "ns/op"
    }
  },
  {
    "benchmark": "com.google.common.geometry.benchmarks.S2CellBenchmark.LeafCellIdsState.getDistanceToEdge",
    "mode": "avgt",
    "primaryMetric": {
      "score": 95.0,
      "scoreUnit": "ns/op"
    }
  },
  {
    "benchmark": "com.google.common.geometry.benchmarks.S2CellIdBenchmark$RandomCellIdsAtLevelState.parent",
    "mode": "avgt",
    "params": { "level": "30" },
    "primaryMetric": {
      "score": 3.5,
      "scoreUnit": "ns/op"
    }
  }
]`

	cfg := config{
		mapNames: true,
		pkg:      "github.com/golang/geo/s2",
		goos:     "linux",
		goarch:   "amd64",
		cpu:      "AMD EPYC 7B13",
		procs:    64,
	}
	var out bytes.Buffer
	if err := convert(strings.NewReader(sampleJMH), &out, cfg); err != nil {
		t.Fatalf("convert JMH failed: %v", err)
	}

	want := strings.Join([]string{
		"goos: linux",
		"goarch: amd64",
		"pkg: github.com/golang/geo/s2",
		"cpu: AMD EPYC 7B13",
		"BenchmarkCellIDToToken/level=10-64\t1\t14.20 ns/op",
		"BenchmarkCellIDToToken/level=10-64\t1\t14.50 ns/op",
		"BenchmarkCellIDToToken/level=10-64\t1\t14.80 ns/op",
		"BenchmarkLoopContainsPoint/vertices=64-64\t1\t240.0 ns/op",
		"BenchmarkLoopContainsPoint/vertices=64-64\t1\t260.0 ns/op",
		"BenchmarkCellIDToPointRaw/level=30-64\t1\t20.00 ns/op",
		"BenchmarkCellDistanceToEdge-64\t1\t420.0 ns/op",
		"BenchmarkS2Cell_LeafCellIdsState_getDistanceToEdge-64\t1\t95.00 ns/op",
		"BenchmarkS2CellId_RandomCellIdsAtLevelState_parent/level=30-64\t1\t3.5 ns/op",
		"",
	}, "\n")
	if got := out.String(); got != want {
		t.Errorf("JMH output mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Verify JMH error cases.
	for _, tc := range []struct {
		name string
		raw  string
		cfg  config
	}{
		{"unsupported unit", `[{"benchmark":"X.m","primaryMetric":{"score":1,"scoreUnit":"bananas"}}]`, config{format: "jmh"}},
		{"zero throughput", `[{"benchmark":"X.m","primaryMetric":{"score":0,"scoreUnit":"ops/s"}}]`, config{format: "jmh"}},
		{"trailing JSON", `[] []`, config{format: "jmh"}},
		{"bad format", `{}`, config{format: "xml"}},
		{"empty input", `   `, config{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := convert(strings.NewReader(tc.raw), &buf, tc.cfg); err == nil {
				t.Errorf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
