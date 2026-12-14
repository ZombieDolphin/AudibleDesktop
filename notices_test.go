// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import (
	"strings"
	"testing"
)

func TestEmbeddedNotices(t *testing.T) {
	if !strings.Contains(projectLicense, "Copyright (c) 2026 "+projectAuthor) || !strings.Contains(projectLicense, "MIT License") {
		t.Fatal("missing project license or attribution")
	}
	if !strings.Contains(goLicense, "The Go Authors") || !strings.Contains(goPatents, "Additional IP Rights Grant") {
		t.Fatal("missing Go notices")
	}
}
