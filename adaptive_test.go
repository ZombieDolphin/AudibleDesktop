// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import "testing"

func TestAdaptive(t *testing.T) {
	for _, c := range []struct{ w, side int32 }{{760, 116}, {999, 116}, {1000, 184}, {1179, 184}, {1180, 208}, {1920, 208}} {
		if s := adaptiveSidebar(c.w); s != c.side {
			t.Errorf("sidebar %d: %d", c.w, s)
		}
	}
	for _, w := range []int32{608, 820, 1000, 1280, 1800} {
		z := fitZoom(w, 700, false)
		if z < .5 || z > 1 || (w >= 640 && float64(w)/z < 1280 && w < 1280) {
			t.Errorf("zoom %d: %f", w, z)
		}
	}
	if fitZoom(1000, 500, true) >= fitZoom(1000, 700, true) {
		t.Error("player height not accommodated")
	}
	if fitZoom(0, 0, false) != 1 {
		t.Error("minimized")
	}
}
