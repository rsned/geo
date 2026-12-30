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

// Command gbench2go converts Google Benchmark JSON (C++ S2) or JMH JSON
// (Java S2) into Go testing.B benchmark output format so C++, Java, and Go
// results can be compared side-by-side with benchstat.
//
// Usage:
//
//	go run ./cmd/gbench2go [flags] [file.json ...]
//
// If no file arguments (or "-") are provided, gbench2go reads JSON from stdin.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"strings"
)

type config struct {
	format            string
	mapNames          bool
	useRealTime       bool
	includeAggregates bool
	pkg               string
	procs             int
	goos              string
	goarch            string
	cpu               string
}

type gbenchReport struct {
	Context    gbenchContext `json:"context"`
	Benchmarks []gbenchEntry `json:"benchmarks"`
}

type gbenchContext struct {
	Date       string  `json:"date"`
	HostName   string  `json:"host_name"`
	Hostname   string  `json:"hostname"`
	NumCPUs    int     `json:"num_cpus"`
	MHzPerCPU  float64 `json:"mhz_per_cpu"`
	CPUInfo    string  `json:"cpu_info"`
	Executable string  `json:"executable"`
}

type gbenchEntry struct {
	Name           string   `json:"name"`
	RunName        string   `json:"run_name"`
	RunType        string   `json:"run_type"`
	AggregateName  string   `json:"aggregate_name"`
	Iterations     int64    `json:"iterations"`
	RealTime       *float64 `json:"real_time"`
	CPUTime        *float64 `json:"cpu_time"`
	RealTimeNS     *float64 `json:"real_time_ns"`
	CPUTimeNS      *float64 `json:"cpu_time_ns"`
	TimeUnit       string   `json:"time_unit"`
	BytesPerSecond float64  `json:"bytes_per_second"`
	ItemsPerSecond float64  `json:"items_per_second"`
	ErrorOccurred  bool     `json:"error_occurred"`
	ErrorMessage   string   `json:"error_message"`
}

func main() {
	var cfg config
	flag.StringVar(&cfg.format, "format", "auto", "input JSON format: auto, gbench (C++ Google Benchmark), or jmh (Java JMH)")
	flag.BoolVar(&cfg.mapNames, "map", true, "map C++ S2 BM_* and Java JMH benchmark names to Go Benchmark* names")
	flag.BoolVar(&cfg.useRealTime, "real-time", false, "emit real_time instead of cpu_time (gbench only)")
	flag.BoolVar(&cfg.includeAggregates, "include-aggregates", false, "include Google Benchmark aggregate summary rows (mean/median/stddev)")
	flag.StringVar(&cfg.pkg, "pkg", "github.com/golang/geo/s2", "pkg: metadata header emitted for benchstat")
	flag.IntVar(&cfg.procs, "procs", 0, "override -<N> GOMAXPROCS suffix (0 uses context.num_cpus for gbench, or runtime.GOMAXPROCS for jmh)")
	flag.StringVar(&cfg.goos, "goos", runtime.GOOS, "goos: metadata header (empty omits header)")
	flag.StringVar(&cfg.goarch, "goarch", runtime.GOARCH, "goarch: metadata header (empty omits header)")
	flag.StringVar(&cfg.cpu, "cpu", "", "cpu: metadata header override")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		args = []string{"-"}
	}

	bw := bufio.NewWriter(os.Stdout)
	if err := runFiles(args, os.Stdin, bw, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "gbench2go: %v\n", err)
		os.Exit(1)
	}
	if err := bw.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "gbench2go: flush output: %v\n", err)
		os.Exit(1)
	}
}

func runFiles(paths []string, stdin io.Reader, w io.Writer, cfg config) error {
	var emittedCPU bool
	for _, p := range paths {
		if p == "-" {
			if err := convertWithState(stdin, w, cfg, &emittedCPU); err != nil {
				return fmt.Errorf("stdin: %w", err)
			}
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		convErr := convertWithState(f, w, cfg, &emittedCPU)
		closeErr := f.Close()
		if convErr != nil {
			return fmt.Errorf("%s: %w", p, convErr)
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func convert(r io.Reader, w io.Writer, cfg config) error {
	var emittedCPU bool
	return convertWithState(r, w, cfg, &emittedCPU)
}

func convertWithState(r io.Reader, w io.Writer, cfg config, emittedCPU *bool) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("empty JSON input")
	}

	format := cfg.format
	if format == "" || format == "auto" {
		switch trimmed[0] {
		case '[':
			format = "jmh"
		case '{':
			format = "gbench"
		default:
			return fmt.Errorf("unrecognized JSON root token %q (expected '{' for gbench or '[' for jmh)", trimmed[0])
		}
	}

	switch format {
	case "gbench":
		return convertGBench(trimmed, w, cfg, emittedCPU)
	case "jmh":
		return convertJMH(trimmed, w, cfg, emittedCPU)
	default:
		return fmt.Errorf("unsupported format %q (want auto, gbench, or jmh)", format)
	}
}

func emitHeaders(w io.Writer, cfg config, cpuHeader string, emittedCPU *bool) error {
	if cfg.goos != "" {
		if _, err := fmt.Fprintf(w, "goos: %s\n", cfg.goos); err != nil {
			return err
		}
	}
	if cfg.goarch != "" {
		if _, err := fmt.Fprintf(w, "goarch: %s\n", cfg.goarch); err != nil {
			return err
		}
	}
	if cfg.pkg != "" {
		if _, err := fmt.Fprintf(w, "pkg: %s\n", cfg.pkg); err != nil {
			return err
		}
	}
	if cpuHeader != "" {
		if _, err := fmt.Fprintf(w, "cpu: %s\n", cpuHeader); err != nil {
			return err
		}
		*emittedCPU = true
	} else if *emittedCPU {
		if _, err := io.WriteString(w, "cpu:\n"); err != nil {
			return err
		}
		*emittedCPU = false
	}
	return nil
}

func convertGBench(data []byte, w io.Writer, cfg config, emittedCPU *bool) error {
	var report gbenchReport
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&report); err != nil {
		return fmt.Errorf("decode Google Benchmark JSON: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return fmt.Errorf("decode Google Benchmark JSON: unexpected trailing data")
	}

	if err := emitHeaders(w, cfg, formatCPUHeader(cfg.cpu, report.Context), emittedCPU); err != nil {
		return err
	}

	procs := cfg.procs
	if procs <= 0 {
		procs = report.Context.NumCPUs
	}
	if procs <= 0 {
		procs = 1
	}

	for _, entry := range report.Benchmarks {
		if entry.ErrorOccurred {
			continue
		}
		if isAggregate(entry) && (!cfg.includeAggregates || entry.AggregateName == "cv") {
			continue
		}

		rawName := entry.RunName
		if rawName == "" {
			rawName = entry.Name
		}
		if cfg.includeAggregates && entry.AggregateName != "" {
			rawName = strings.TrimSuffix(rawName, "_"+entry.AggregateName)
		}
		goName := formatBenchmarkName(rawName, cfg.mapNames)
		if cfg.includeAggregates && entry.AggregateName != "" {
			goName += "_" + sanitizeBenchName(entry.AggregateName)
		}

		var nsPerOp float64
		var err error
		if cfg.useRealTime {
			switch {
			case entry.RealTimeNS != nil:
				nsPerOp = *entry.RealTimeNS
			case entry.RealTime != nil:
				nsPerOp, err = toNanoseconds(*entry.RealTime, entry.TimeUnit)
			default:
				err = fmt.Errorf("missing real_time / real_time_ns field")
			}
		} else {
			switch {
			case entry.CPUTimeNS != nil:
				nsPerOp = *entry.CPUTimeNS
			case entry.CPUTime != nil:
				nsPerOp, err = toNanoseconds(*entry.CPUTime, entry.TimeUnit)
			default:
				err = fmt.Errorf("missing cpu_time / cpu_time_ns field")
			}
		}
		if err != nil {
			return fmt.Errorf("benchmark %q: %w", entry.Name, err)
		}
		if math.IsNaN(nsPerOp) || math.IsInf(nsPerOp, 0) || nsPerOp < 0 {
			return fmt.Errorf("benchmark %q: invalid time %v", entry.Name, nsPerOp)
		}

		iters := entry.Iterations
		if iters <= 0 {
			iters = 1
		}

		var line strings.Builder
		fmt.Fprintf(&line, "%s-%d\t%d\t%s ns/op", goName, procs, iters, formatFloat(nsPerOp))
		if entry.BytesPerSecond > 0 && !math.IsInf(entry.BytesPerSecond, 0) {
			fmt.Fprintf(&line, "\t%s MB/s", formatFloat(entry.BytesPerSecond/1e6))
		}
		if entry.ItemsPerSecond > 0 && !math.IsInf(entry.ItemsPerSecond, 0) {
			fmt.Fprintf(&line, "\t%s items/sec", formatFloat(entry.ItemsPerSecond))
		}
		line.WriteByte('\n')

		if _, err := io.WriteString(w, line.String()); err != nil {
			return err
		}
	}
	return nil
}

func isAggregate(e gbenchEntry) bool {
	return e.RunType == "aggregate" || e.AggregateName != ""
}

func formatCPUHeader(override string, ctx gbenchContext) string {
	if override != "" {
		return override
	}
	if ctx.CPUInfo != "" {
		return strings.TrimSpace(ctx.CPUInfo)
	}
	if ctx.NumCPUs > 0 && ctx.MHzPerCPU > 0 {
		return fmt.Sprintf("%d CPUs @ %.0f MHz", ctx.NumCPUs, ctx.MHzPerCPU)
	}
	if ctx.HostName != "" {
		return ctx.HostName
	}
	if ctx.Hostname != "" {
		return ctx.Hostname
	}
	return ""
}

func toNanoseconds(val float64, unit string) (float64, error) {
	switch unit {
	case "", "ns":
		return val, nil
	case "us":
		return val * 1e3, nil
	case "ms":
		return val * 1e6, nil
	case "s":
		return val * 1e9, nil
	default:
		return 0, fmt.Errorf("unsupported time_unit %q", unit)
	}
}

func formatFloat(v float64) string {
	switch {
	case v >= 100:
		return fmt.Sprintf("%.1f", v)
	case v >= 10:
		return fmt.Sprintf("%.2f", v)
	default:
		return fmt.Sprintf("%.4g", v)
	}
}
