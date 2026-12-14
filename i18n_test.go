// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

import "testing"

func TestLanguages(t *testing.T) {
	if language != "en" || len(languages) != 6 {
		t.Fatal("English must be the default, with six languages")
	}
	seen := map[string]bool{}
	for _, l := range languages {
		if seen[l.code] || !validLanguage(l.code) || l.name == "" {
			t.Fatalf("invalid language: %v", l)
		}
		seen[l.code] = true
		for key, row := range translations {
			for _, v := range row {
				if v == "" {
					t.Errorf("empty translation: %s", key)
				}
			}
			if translate(l.code, key) == "" {
				t.Errorf("empty display: %s / %s", l.code, key)
			}
			if l.code == "en" && translate(l.code, key) != key {
				t.Errorf("English mismatch: %s", key)
			}
		}
	}
	if validLanguage("xx") || translate("xx", "Home") != "Home" {
		t.Fatal("unknown language fallback failed")
	}
	if translate("fr", "Library") != "Bibliothèque" || translate("es", "Library") != "Biblioteca" || translate("ko", "Library") != "라이브러리" || translate("ja", "Library") != "ライブラリ" || translate("zh", "Library") != "书库" {
		t.Fatal("unexpected library translation")
	}
}

func TestStorefront(t *testing.T) {
	for _, l := range languages {
		home, library := storefront(l.code)
		want := "https://www.audible.ca/en_CA/"
		if l.code == "fr" {
			want = "https://www.audible.ca/fr_CA/"
		}
		if home != want || library != want+"library/titles" {
			t.Errorf("bad storefront: %s", l.code)
		}
	}
}
