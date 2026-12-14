// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import "math"

// Dimensions are client-area logical pixels. Keep controls readable while
// giving the actual site as much space as possible on smaller screens.
func adaptiveSidebar(w int32) int32 {
	if w < 1000 {
		return 116
	}
	if w < 1180 {
		return 184
	}
	return 208
}

func fitZoom(w, h int32, player bool) float64 {
	if w <= 0 || h <= 0 {
		return 1
	}
	var z float64
	if player {
		z = math.Min(float64(w)/680, float64(h)/700)
	} else {
		z = float64(w) / 1280
	}
	// Round down slightly so the reference viewport never overflows by a pixel.
	return math.Max(0.50, math.Min(1.0, math.Floor(z*100)/100))
}
