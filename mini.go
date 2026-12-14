// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import (
	_ "embed"
	"strconv"
)

//go:embed mini_player.js
var miniPlayerJS string

// Keep playback buttons centered in the content area. Narrow windows use an
// icon-only restore button, leaving separate space for the title and controls.
type miniGeometry struct {
	Left, Right                                      int32
	TransportLeft, TransportRight                    int32
	RestoreLeft, RestoreRight, CloseLeft, CloseRight int32
	TitleRight                                       int32
	Compact                                          bool
}

func miniLayout(side, width int32) miniGeometry {
	const group int32 = 236
	g := miniGeometry{Left: side, Right: width, Compact: width-side < 1000}
	g.TransportLeft = side + (width-side-group)/2
	g.TransportRight = g.TransportLeft + group
	g.CloseRight = width - 18
	g.CloseLeft = g.CloseRight - 40
	g.RestoreRight = g.CloseLeft - 8
	rw := int32(204)
	if g.Compact {
		rw = 44
	}
	g.RestoreLeft = g.RestoreRight - rw
	// The normal minimum window leaves room on either side of the transport.
	// Clamp the group before the right-hand actions if system sizing is unusual.
	if g.TransportRight > g.RestoreLeft-8 {
		g.TransportRight = g.RestoreLeft - 8
		g.TransportLeft = g.TransportRight - group
	}
	g.TitleRight = g.TransportLeft - 12
	return g
}

// The script returns a small, typed status object. No credentials, audio data,
// network URLs or protected content are requested by this bridge.
type miniState struct {
	Previous bool `json:"previous"`
	Back     bool `json:"back"`
	Toggle   bool `json:"toggle"`
	Forward  bool `json:"forward"`
	Next     bool `json:"next"`
	Playing  bool `json:"playing"`
	Known    bool `json:"known"`
	Sent     bool `json:"sent"`
}

func (s miniState) enabled(action string) bool {
	switch action {
	case "miniPrevious":
		return s.Previous
	case "miniBack":
		return s.Back
	case "miniToggle":
		return s.Toggle
	case "miniForward":
		return s.Forward
	case "miniNext":
		return s.Next
	}
	return false
}
func miniScript(action string, repairIcon bool) string {
	return "(" + miniPlayerJS + ")(" + strconv.Quote(action) + "," + strconv.FormatBool(repairIcon) + ")"
}
