// SPDX-License-Identifier: MIT
package main

import "testing"

func TestVolumeLayout(t *testing.T) {
	for w := int32(760); w <= 3840; w++ {
		side := adaptiveSidebar(w)
		m := miniLayout(side, w)
		g := miniVolumeLayout(side, w, 600)
		f := fullVolumeLayout(side, w, 630)
		for _, a := range []volumeGeometry{g, f} {
			if a.MuteLeft < side || a.MuteRight >= a.TrackLeft || a.TrackLeft >= a.TrackRight || a.TrackRight >= a.ValueLeft || a.ValueRight > w || a.Top >= a.Bottom {
				t.Fatalf("bad volume layout at %d: %+v", w, a)
			}
		}
		if g.MuteLeft < m.TransportLeft || g.ValueRight > m.TransportRight || g.Top < 645 || g.Bottom > 678 {
			t.Fatalf("mini overlap at %d: %+v", w, g)
		}
	}
}
func TestVolumeAt(t *testing.T) {
	for _, c := range []struct {
		x    int32
		want int
	}{{-1, 0}, {10, 0}, {60, 50}, {110, 100}, {999, 100}} {
		if got := volumeAt(c.x, 10, 110); got != c.want {
			t.Fatalf("volumeAt(%d) = %d; want %d", c.x, got, c.want)
		}
	}
}
