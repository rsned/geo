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

package s2

import (
	"math"

	"github.com/golang/geo/r3"
)

// isFinite reports whether every value in vals is neither NaN nor infinite.
func isFinite(vals ...float64) bool {
	for _, v := range vals {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// fuzzPoint maps arbitrary float64 triples into valid unit-length Points,
// rejecting NaN, Inf, zero, and subnormal or overflowing vectors.
func fuzzPoint(x, y, z float64) (Point, bool) {
	if !isFinite(x, y, z) {
		return Point{}, false
	}
	v := r3.Vector{X: x, Y: y, Z: z}
	n2 := v.Norm2()
	if !(n2 >= 1e-100 && n2 <= 1e100) {
		return Point{}, false
	}
	p := Point{v.Normalize()}
	if !p.IsUnit() {
		return Point{}, false
	}
	return p, true
}

// fuzzLatLng maps finite degree inputs into a valid LatLng.
func fuzzLatLng(latDeg, lngDeg float64) (LatLng, bool) {
	if !isFinite(latDeg, lngDeg) {
		return LatLng{}, false
	}
	lat := math.Remainder(latDeg, 180)
	lng := math.Remainder(lngDeg, 360)
	ll := LatLngFromDegrees(lat, lng)
	if !ll.IsValid() {
		return LatLng{}, false
	}
	return ll, true
}
