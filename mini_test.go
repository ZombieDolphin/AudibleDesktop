// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import (
	"strings"
	"testing"
)

func TestMiniLayout(t *testing.T) {
	for w := int32(760); w <= 3840; w++ {
		side := adaptiveSidebar(w)
		g := miniLayout(side, w)
		if g.TitleRight <= side+82 || g.TitleRight >= g.TransportLeft || g.TransportRight >= g.RestoreLeft || g.RestoreRight >= g.CloseLeft || g.CloseRight > w {
			t.Fatalf("overlap at %d: %+v", w, g)
		}
		if g.TransportLeft+g.TransportRight-(side+w) > 1 || g.TransportLeft+g.TransportRight-(side+w) < -1 {
			t.Fatalf("not centered at %d: %+v", w, g)
		}
	}
}
func TestMiniState(t *testing.T) {
	s := miniState{Toggle: true, Back: true}
	if !s.enabled("miniToggle") || !s.enabled("miniBack") || s.enabled("miniForward") || s.enabled("unknown") {
		t.Fatal("incorrect availability")
	}
	if !strings.HasSuffix(miniScript("miniToggle", true), `)("miniToggle",true)`) {
		t.Fatal("invalid script wrapper")
	}
}
