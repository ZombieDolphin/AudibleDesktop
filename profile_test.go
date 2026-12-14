// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import (
	"path/filepath"
	"testing"
)

func TestProfileRootDefault(t *testing.T) {
	local := filepath.Join(t.TempDir(), "AppData", "Local")
	got, err := profileRoot(local, "")
	want := filepath.Join(local, "AudibleDesktop")
	if err != nil || got != want {
		t.Fatalf("profileRoot = %q, %v; want %q", got, err, want)
	}
}

func TestProfileRootOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom profile")
	got, err := profileRoot("", "  "+custom+"  ")
	if err != nil || got != custom {
		t.Fatalf("profileRoot = %q, %v; want %q", got, err, custom)
	}
}

func TestProfileRootInvalid(t *testing.T) {
	for _, tc := range []struct{ local, override string }{
		{"", ""}, {"relative", ""}, {t.TempDir(), "relative"},
	} {
		if got, err := profileRoot(tc.local, tc.override); err == nil || got != "" {
			t.Fatalf("expected invalid path to fail, got %q, %v", got, err)
		}
	}
}
