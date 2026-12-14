// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import (
	"errors"
	"path/filepath"
	"strings"
)

// profileRoot is independent of the executable and the working directory.
// Never infer a user's profile location from an existing development folder.
func profileRoot(localAppData, override string) (string, error) {
	if custom := strings.TrimSpace(override); custom != "" {
		if !filepath.IsAbs(custom) {
			return "", errors.New("AUDIBLE_DESKTOP_HOME must be an absolute Windows path.")
		}
		return filepath.Clean(custom), nil
	}
	if !filepath.IsAbs(localAppData) {
		return "", errors.New("LOCALAPPDATA must be an absolute Windows path.")
	}
	return filepath.Join(localAppData, "AudibleDesktop"), nil
}
