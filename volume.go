// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

// All volume controls share the same persisted application volume.
// Geometry uses client-area coordinates, independent of the web page zoom.
type volumeGeometry struct {
	MuteLeft, MuteRight, TrackLeft, TrackRight, ValueLeft, ValueRight, Top, Bottom int32
}

func miniVolumeLayout(side, width, y int32) volumeGeometry {
	x := miniLayout(side, width).TransportLeft
	return volumeGeometry{x + 3, x + 33, x + 42, x + 188, x + 194, x + 235, y + 47, y + 75}
}
func fullVolumeLayout(side, width, y int32) volumeGeometry {
	x := side + (width-side-320)/2
	return volumeGeometry{x, x + 36, x + 48, x + 264, x + 272, x + 320, y + 7, y + 41}
}

func volumeAt(x, left, right int32) int {
	if right <= left || x <= left {
		return 0
	}
	if x >= right {
		return 100
	}
	return int(((x-left)*100 + (right-left)/2) / (right - left))
}
