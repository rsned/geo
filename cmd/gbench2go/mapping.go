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
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// exactNameMap maps exact C++ S2 Google Benchmark names (after stripping
// Google Benchmark runtime modifiers like /repeats:N or /manual_time) to the
// corresponding Go benchmark name in github.com/golang/geo.
var exactNameMap = map[string]string{
	// s1/angle
	"BM_E6ToRadians": "BenchmarkAngleE6ToRadians",
	"BM_RadiansToE6": "BenchmarkAngleRadiansToE6",

	// s2/stuv
	"BM_STtoIJ": "BenchmarkSTtoIJ",

	// s2/cap
	"BM_MayIntersectWholeFaceEmptyCap": "BenchmarkCapIntersectsCell/kind=empty",
	"BM_MayIntersectWholeFaceFullCap":  "BenchmarkCapIntersectsCell/kind=full",
	"BM_MayIntersectBulging":           "BenchmarkCapIntersectsCell/kind=bulging",

	// s2/cellid (C++ BM_ToPointRaw / BM_ToPoint benchmark leaf cells, level=30)
	"BM_ToPointRaw": "BenchmarkCellIDToPointRaw/level=30",
	"BM_ToPoint":    "BenchmarkCellIDToPoint/level=30",
	"BM_FromPoint":  "BenchmarkCellIDFromPoint",
	"BM_FromFaceIJ": "BenchmarkCellIDFromFaceIJ",

	// s2/cell
	// Note: C++ BM_Subdivide and BM_Constructor recursively expand an entire
	// face tree to level 11 (~1.4M cells/op), so they are intentionally not
	// mapped onto Go's single-cell BenchmarkCellChildren / BenchmarkCellFromCellID.
	"BM_DistanceToPoint":    "BenchmarkCellDistanceToPoint",
	"BM_GetDistanceToPoint": "BenchmarkCellDistanceToPoint",
	"BM_DistanceToEdge":     "BenchmarkCellDistanceToEdge",
	"BM_GetDistanceToEdge":  "BenchmarkCellDistanceToEdge",
	"BM_DistanceToCell":     "BenchmarkCellDistanceToCell",
	"BM_GetDistanceToCell":  "BenchmarkCellDistanceToCell",

	// s2/cellunion
	"BM_InitFromBeginEnd":            "BenchmarkCellUnionFromRange",
	"BM_S2CellUnionIntersectsMethod": "BenchmarkCellUnionIntersects",

	// s2/latlng
	"BM_LatLngToPoint": "BenchmarkPointFromLatLng",
	"BM_GetDistance":   "BenchmarkLatLngGetDistance",

	// s2/edge_crosser
	"BM_EdgeOrVertexCrossing":    "BenchmarkEdgeOrVertexCrossing",
	"BM_CrossingSign":            "BenchmarkCrossingSign",
	"BM_RobustCrosserEdgesCross": "BenchmarkEdgeCrosserChainCrossingSign",

	// s2/edge_crossings
	"BM_GetIntersection": "BenchmarkIntersection",
}

type paramMapping struct {
	cppPrefix string
	goPrefix  string
	paramKeys []string
}

// paramMappings translate parameterized C++ S2 benchmarks such as
// BM_ToToken/10 -> BenchmarkCellIDToToken/level=10.
var paramMappings = []paramMapping{
	{"BM_ToToken", "BenchmarkCellIDToToken", []string{"level"}},
	{"BM_FromToken", "BenchmarkCellIDFromToken", []string{"level"}},
	{"BM_level", "BenchmarkCellIDLevel", []string{"level"}},
	{"BM_Level", "BenchmarkCellIDLevel", []string{"level"}},
	{"BM_child_position", "BenchmarkCellIDChildPosition", []string{"level"}},
	{"BM_ChildPosition", "BenchmarkCellIDChildPosition", []string{"level"}},
	{"BM_DistanceToCellSameFace", "BenchmarkCellDistanceToCellSameFace", []string{"level"}},
	{"BM_GetDistanceToCellSameFace", "BenchmarkCellDistanceToCellSameFace", []string{"level"}},
	{"BM_AddPoints", "BenchmarkRectBounderAddPoints", []string{"vertices"}},
	{"BM_AddLatLngAsPoints", "BenchmarkRectBounderAddLatLngAsPoints", []string{"vertices"}},
	{"BM_S2EncodePointsCompressed", "BenchmarkEncodePointsCompressed", []string{"points", "level"}},
	{"BM_S2DecodePointsCompressed", "BenchmarkDecodePointsCompressed", []string{"points", "level"}},
	{"BM_AddInt32Sequence", "BenchmarkSequenceLexiconAdd", []string{"seqs"}},
	{"BM_FindInt32Sequence", "BenchmarkSequenceLexiconLookup", []string{"seqs"}},
	{"BM_FindIntersectingCapCoverings", "BenchmarkCellIndexFindIntersectingCapCoverings", []string{"unions"}},
	{"BM_ContainsPoint", "BenchmarkLoopContainsPoint", []string{"vertices"}},
	{"BM_LoopContainsPoint", "BenchmarkLoopContainsPoint", []string{"vertices"}},
	{"BM_GetArea", "BenchmarkLoopArea", []string{"vertices"}},
	{"BM_LoopArea", "BenchmarkLoopArea", []string{"vertices"}},
	// NOTE: On master before fix-loop-polygon-validate lands, Go's Loop.Validate()
	// and Polygon.Validate() skip self-intersection checks that C++/Java IsValid
	// perform. Only compare Validate benchmarks once full validation is enabled.
	{"BM_IsValid", "BenchmarkLoopValidate", []string{"vertices"}},
	{"BM_LoopValidate", "BenchmarkLoopValidate", []string{"vertices"}},
	{"BM_ConstructAndContains", "BenchmarkLoopConstructAndContains", []string{"vertices"}},
	{"BM_DecodeAndContains", "BenchmarkLoopDecodeAndContains", []string{"vertices"}},
	{"BM_PolygonContainsPoint", "BenchmarkPolygonContainsPoint", []string{"vertices"}},
	{"BM_PolygonValidate", "BenchmarkPolygonValidate", []string{"vertices"}},
	{"BM_PolygonShapeGetEdge", "BenchmarkPolygonShapeEdge", []string{"loops", "vertices"}},
	{"BM_GetExactVertexAlignmentCost", "BenchmarkPolylineExactAlignmentCost", []string{"vertices"}},
	{"BM_GetExactVertexAlignment", "BenchmarkPolylineExactAlignment", []string{"vertices"}},
	{"BM_Construction", "BenchmarkShapeIndexBuild/gen=fractal", []string{"edges"}},
}

// formatBenchmarkName cleans Google Benchmark modifiers and optionally maps
// C++ S2 benchmark names onto Go's Benchmark* naming convention.
func formatBenchmarkName(raw string, mapNames bool) string {
	cleaned := stripModifiers(raw)
	if mapNames {
		if mapped, ok := mapCppToGoName(cleaned); ok {
			return sanitizeBenchName(mapped)
		}
	}
	return sanitizeBenchName(defaultGoName(cleaned))
}

func stripModifiers(name string) string {
	parts := strings.Split(name, "/")
	kept := parts[:0]
	for _, p := range parts {
		if isGoogleBenchModifier(p) {
			continue
		}
		kept = append(kept, p)
	}
	return strings.Join(kept, "/")
}

func isGoogleBenchModifier(part string) bool {
	switch part {
	case "manual_time", "process_time", "real_time":
		return true
	}
	for _, prefix := range []string{"repeats:", "iterations:", "min_time:", "min_warmup_time:", "threads:"} {
		if strings.HasPrefix(part, prefix) {
			return true
		}
	}
	return false
}

func mapCppToGoName(cleaned string) (string, bool) {
	if goName, ok := exactNameMap[cleaned]; ok {
		return goName, true
	}

	parts := strings.Split(cleaned, "/")
	head := parts[0]
	args := parts[1:]

	// If head itself is in exactNameMap with extra args, map prefix and expand args.
	if goHead, ok := exactNameMap[head]; ok && len(args) > 0 {
		expanded := make([]string, len(args))
		for i, arg := range args {
			expanded[i] = expandBinarySuffix(arg)
		}
		return goHead + "/" + strings.Join(expanded, "/"), true
	}

	for _, pm := range paramMappings {
		if head != pm.cppPrefix {
			continue
		}
		if len(args) == 0 {
			return pm.goPrefix, true
		}
		out := make([]string, 0, 1+len(args))
		out = append(out, pm.goPrefix)
		for i, arg := range args {
			arg = expandBinarySuffix(arg)
			if i < len(pm.paramKeys) && !strings.Contains(arg, "=") {
				out = append(out, fmt.Sprintf("%s=%s", pm.paramKeys[i], arg))
			} else {
				out = append(out, arg)
			}
		}
		return strings.Join(out, "/"), true
	}

	return "", false
}

// expandBinarySuffix expands Google Benchmark's binary-power parameter
// shorthands (e.g. "1k" -> "1024", "4k" -> "4096", "1M" -> "1048576") so
// parameterized C++ names match Go's exact integer sub-benchmark names.
func expandBinarySuffix(arg string) string {
	if len(arg) < 2 {
		return arg
	}
	var mult uint64
	switch arg[len(arg)-1] {
	case 'k':
		mult = 1 << 10
	case 'M':
		mult = 1 << 20
	case 'G':
		mult = 1 << 30
	default:
		return arg
	}
	n, err := strconv.ParseUint(arg[:len(arg)-1], 10, 64)
	if err != nil || n > ^uint64(0)/mult {
		return arg
	}
	return strconv.FormatUint(n*mult, 10)
}

func defaultGoName(name string) string {
	if rest, ok := strings.CutPrefix(name, "BM_"); ok {
		return "Benchmark" + rest
	}
	if strings.HasPrefix(name, "Benchmark") {
		return name
	}
	return "Benchmark" + name
}

func sanitizeBenchName(name string) string {
	// Go benchmark names cannot contain whitespace; replace with underscores.
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return '_'
		}
		return r
	}, name)
}
