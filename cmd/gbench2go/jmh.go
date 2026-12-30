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
	"encoding/json"
	"fmt"
	"io"
	"math"
	"runtime"
	"slices"
	"strings"
)

type jmhEntry struct {
	Benchmark     string            `json:"benchmark"`
	Mode          string            `json:"mode"`
	Threads       int               `json:"threads"`
	Forks         int               `json:"forks"`
	Params        map[string]string `json:"params"`
	PrimaryMetric jmhMetric         `json:"primaryMetric"`
}

type jmhMetric struct {
	Score     float64     `json:"score"`
	ScoreUnit string      `json:"scoreUnit"`
	RawData   [][]float64 `json:"rawData"`
}

type jmhMapping struct {
	goPrefix   string
	paramOrder []string
	// paramRenames maps JMH @Param names to Go sub-benchmark key names.
	// An empty target value emits the bare parameter value (e.g. "/4").
	paramRenames map[string]string
}

// jmhNameMap maps Java S2 JMH "<OuterClass>.<InnerClass>.<method>" or
// "<OuterClass>.<method>" keys onto the corresponding Go benchmark names in
// github.com/golang/geo.
var jmhNameMap = map[string]jmhMapping{
	// S2CellIdBenchmark (EvenlySpacedLeafCellIdsState benchmarks level=30 leaf cells)
	"S2CellIdBenchmark.toPointRaw":    {goPrefix: "BenchmarkCellIDToPointRaw/level=30"},
	"S2CellIdBenchmark.toPoint":       {goPrefix: "BenchmarkCellIDToPoint/level=30"},
	"S2CellIdBenchmark.fromPoint":     {goPrefix: "BenchmarkCellIDFromPoint"},
	"S2CellIdBenchmark.fromFaceIJ":    {goPrefix: "BenchmarkCellIDFromFaceIJ"},
	"S2CellIdBenchmark.level":         {goPrefix: "BenchmarkCellIDLevel", paramOrder: []string{"level"}},
	"S2CellIdBenchmark.childPosition": {goPrefix: "BenchmarkCellIDChildPosition", paramOrder: []string{"level"}},
	"S2CellIdBenchmark.toToken":       {goPrefix: "BenchmarkCellIDToToken", paramOrder: []string{"level"}},
	"S2CellIdBenchmark.fromToken":     {goPrefix: "BenchmarkCellIDFromToken", paramOrder: []string{"level"}},

	// S2CellBenchmark
	"S2CellBenchmark.construct":                          {goPrefix: "BenchmarkCellFromCellID"},
	"S2CellBenchmark.subdivideRandom":                    {goPrefix: "BenchmarkCellChildren"},
	"S2CellBenchmark.getDistanceToPoint":                 {goPrefix: "BenchmarkCellDistanceToPoint"},
	"S2CellBenchmark.GetDistanceState.getDistanceToEdge": {goPrefix: "BenchmarkCellDistanceToEdge"},
	"S2CellBenchmark.GetDistanceState.getDistanceToCell": {goPrefix: "BenchmarkCellDistanceToCell"},

	// S2CapBenchmark
	"S2CapBenchmark.mayIntersectWholeFaceEmptyCap":   {goPrefix: "BenchmarkCapIntersectsCell/kind=empty"},
	"S2CapBenchmark.mayIntersectWholeFaceFullCap":    {goPrefix: "BenchmarkCapIntersectsCell/kind=full"},
	"S2CapBenchmark.mayIntersectWholeFaceBulgingCap": {goPrefix: "BenchmarkCapIntersectsCell/kind=bulging"},

	// S2LatLngBenchmark
	"S2LatLngBenchmark.toPointMany": {goPrefix: "BenchmarkPointFromLatLng"},
	"S2LatLngBenchmark.getDistance": {goPrefix: "BenchmarkLatLngGetDistance"},

	// S2EdgeUtilBenchmark
	"S2EdgeUtilBenchmark.edgeOrVertexCrossing": {goPrefix: "BenchmarkEdgeOrVertexCrossing"},
	"S2EdgeUtilBenchmark.robustCrossing":       {goPrefix: "BenchmarkCrossingSign"},

	// S2LoopBenchmark
	"S2LoopBenchmark.containsPoint": {
		goPrefix:     "BenchmarkLoopContainsPoint",
		paramOrder:   []string{"numVertices"},
		paramRenames: map[string]string{"numVertices": "vertices"},
	},
	// NOTE: Only compare against Go Loop.Validate() once self-intersection
	// checking is enabled (fix-loop-polygon-validate).
	"S2LoopBenchmark.isValid": {
		goPrefix:     "BenchmarkLoopValidate",
		paramOrder:   []string{"numVertices"},
		paramRenames: map[string]string{"numVertices": "vertices"},
	},
}

func convertJMH(data []byte, w io.Writer, cfg config, emittedCPU *bool) error {
	var entries []jmhEntry
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&entries); err != nil {
		return fmt.Errorf("decode JMH JSON: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return fmt.Errorf("decode JMH JSON: unexpected trailing data")
	}

	if err := emitHeaders(w, cfg, strings.TrimSpace(cfg.cpu), emittedCPU); err != nil {
		return err
	}

	procs := cfg.procs
	if procs <= 0 {
		procs = runtime.GOMAXPROCS(0)
	}
	if procs <= 0 {
		procs = 1
	}

	for _, entry := range entries {
		goName := formatJMHBenchmarkName(entry.Benchmark, entry.Params, cfg.mapNames)
		samples := flattenJMHRawData(entry.PrimaryMetric)
		for _, val := range samples {
			nsPerOp, err := jmhToNanoseconds(val, entry.PrimaryMetric.ScoreUnit)
			if err != nil {
				return fmt.Errorf("benchmark %q: %w", entry.Benchmark, err)
			}
			if math.IsNaN(nsPerOp) || math.IsInf(nsPerOp, 0) || nsPerOp < 0 {
				return fmt.Errorf("benchmark %q: invalid time %v", entry.Benchmark, nsPerOp)
			}
			if _, err := fmt.Fprintf(w, "%s-%d\t1\t%s ns/op\n", goName, procs, formatFloat(nsPerOp)); err != nil {
				return err
			}
		}
	}
	return nil
}

func flattenJMHRawData(m jmhMetric) []float64 {
	var out []float64
	for _, fork := range m.RawData {
		out = append(out, fork...)
	}
	if len(out) == 0 {
		out = []float64{m.Score}
	}
	return out
}

func jmhToNanoseconds(val float64, unit string) (float64, error) {
	switch strings.TrimSpace(unit) {
	case "ns/op":
		return val, nil
	case "us/op", "µs/op":
		return val * 1e3, nil
	case "ms/op":
		return val * 1e6, nil
	case "s/op":
		return val * 1e9, nil
	case "ops/ns":
		if val <= 0 {
			return 0, fmt.Errorf("non-positive throughput %v %s", val, unit)
		}
		return 1 / val, nil
	case "ops/us", "ops/µs":
		if val <= 0 {
			return 0, fmt.Errorf("non-positive throughput %v %s", val, unit)
		}
		return 1e3 / val, nil
	case "ops/ms":
		if val <= 0 {
			return 0, fmt.Errorf("non-positive throughput %v %s", val, unit)
		}
		return 1e6 / val, nil
	case "ops/s":
		if val <= 0 {
			return 0, fmt.Errorf("non-positive throughput %v %s", val, unit)
		}
		return 1e9 / val, nil
	default:
		return 0, fmt.Errorf("unsupported JMH scoreUnit %q", unit)
	}
}

// splitJMHName extracts the outer benchmark class, optional inner state class,
// and method name from a JMH fully qualified benchmark identifier such as:
//
//	com.google.common.geometry.benchmarks.S2CellIdBenchmark$RandomCellIdsAtLevelState.toToken
//	com.google.common.geometry.benchmarks.S2CellIdBenchmark.RandomCellIdsAtLevelState.toToken
func splitJMHName(fqn string) (outerClass, innerClass, method string) {
	parts := strings.Split(fqn, ".")
	if len(parts) == 0 {
		return "", "", ""
	}
	method = parts[len(parts)-1]
	// Find the first component starting with an uppercase letter (the outer class).
	for i, p := range parts[:len(parts)-1] {
		if len(p) > 0 && p[0] >= 'A' && p[0] <= 'Z' {
			if idx := strings.IndexByte(p, '$'); idx >= 0 {
				return p[:idx], p[idx+1:], method
			}
			if i+1 < len(parts)-1 {
				return p, strings.Join(parts[i+1:len(parts)-1], "."), method
			}
			return p, "", method
		}
	}
	if len(parts) >= 2 {
		return parts[len(parts)-2], "", method
	}
	return "", "", method
}

func formatJMHBenchmarkName(fqn string, params map[string]string, mapNames bool) string {
	outerClass, innerClass, method := splitJMHName(fqn)
	if mapNames {
		if innerClass != "" {
			if m, ok := jmhNameMap[outerClass+"."+innerClass+"."+method]; ok {
				return sanitizeBenchName(appendJMHParams(m.goPrefix, params, m.paramOrder, m.paramRenames))
			}
		}
		if m, ok := jmhNameMap[outerClass+"."+method]; ok {
			return sanitizeBenchName(appendJMHParams(m.goPrefix, params, m.paramOrder, m.paramRenames))
		}
	}

	prefix := "Benchmark"
	if outerClass != "" {
		base := strings.TrimSuffix(outerClass, "Benchmark")
		if innerClass != "" {
			prefix += base + "_" + innerClass + "_" + method
		} else {
			prefix += base + "_" + method
		}
	} else {
		prefix += method
	}
	return sanitizeBenchName(appendJMHParams(prefix, params, nil, nil))
}

func appendJMHParams(prefix string, params map[string]string, order []string, renames map[string]string) string {
	if len(params) == 0 {
		return prefix
	}
	keys := make([]string, 0, len(params))
	seen := make(map[string]bool, len(order))
	for _, k := range order {
		if _, ok := params[k]; ok {
			keys = append(keys, k)
			seen[k] = true
		}
	}
	var rest []string
	for k := range params {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	slices.Sort(rest)
	keys = append(keys, rest...)

	var b strings.Builder
	b.WriteString(prefix)
	for _, k := range keys {
		b.WriteByte('/')
		if newKey, ok := renames[k]; ok {
			if newKey != "" {
				b.WriteString(newKey)
				b.WriteByte('=')
			}
		} else {
			b.WriteString(k)
			b.WriteByte('=')
		}
		b.WriteString(params[k])
	}
	return b.String()
}
