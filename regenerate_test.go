// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

package openccudata

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// regenerateFixture lays out a copy of the regeneration script beside a
// minimal openccu-data checkout with version, and returns both roots.
func regenerateFixture(t *testing.T, version string) (repo, src string) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	repo, src = t.TempDir(), t.TempDir()
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	script, err := os.ReadFile("script/regenerate.sh")
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(repo, "script/regenerate.sh"), string(script))
	write(filepath.Join(repo, "openccudata.go"), "const SnapshotVersion = \"2026.1.0\"\n")
	write(filepath.Join(repo, "data/old.json"), "{}")
	write(filepath.Join(src, "openccu_data/const.py"), "VERSION: Final = \""+version+"\"\n")
	for _, f := range []string{
		"translation_extract.json.gz", "easymode_extract.json.gz", "device_semantics.json",
		"feature_catalog.json", "diagnosis_catalog.json", "redaction_rules.json",
		"diagnosis_fixtures/k/a.json", "profiles/A.json.gz", "profiles/_receiver_type_aliases.json",
		"translation_custom/de.json", "device_images/250/a.png",
	} {
		write(filepath.Join(src, "openccu_data/data", f), "{}")
	}
	return repo, src
}

func regenerate(t *testing.T, repo, src string) (string, error) {
	t.Helper()
	out, err := exec.Command("bash", filepath.Join(repo, "script/regenerate.sh"), src).CombinedOutput()
	return string(out), err
}

func TestRegenerateStampsAndCopies(t *testing.T) {
	repo, src := regenerateFixture(t, "2026.7.10")
	if out, err := regenerate(t, repo, src); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got, err := os.ReadFile(filepath.Join(repo, "openccudata.go"))
	if err != nil || string(got) != "const SnapshotVersion = \"2026.7.10\"\n" {
		t.Errorf("stamp = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(repo, "data/device_images/250/a.png")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(repo, "data/old.json")); err == nil {
		t.Error("the old snapshot was not removed")
	}
}

// A source that lacks a document leaves the committed snapshot alone.
func TestRegenerateFromAnIncompleteSource(t *testing.T) {
	for _, missing := range []string{"translation_extract.json.gz", "redaction_rules.json", "device_images"} {
		t.Run(missing, func(t *testing.T) {
			repo, src := regenerateFixture(t, "2026.7.0")
			if err := os.RemoveAll(filepath.Join(src, "openccu_data/data", missing)); err != nil {
				t.Fatal(err)
			}
			if out, err := regenerate(t, repo, src); err == nil {
				t.Errorf("accepted: %s", out)
			}
			if _, err := os.Stat(filepath.Join(repo, "data/old.json")); err != nil {
				t.Errorf("the committed snapshot was touched: %v", err)
			}
			if _, err := os.Stat(filepath.Join(repo, "data.new")); err == nil {
				t.Error("the incomplete snapshot was left behind")
			}
		})
	}
}

// TestRegenerateRefuses: a source that is no plain snapshot is refused
// before the committed one is touched.
func TestRegenerateRefuses(t *testing.T) {
	cases := []struct {
		name, version string
		link          string // replaced by a symbolic link
		want          string
	}{
		{"a version that is no release number", "2026.7.0/x", "", "not a release version"},
		{"a linked file", "2026.7.0", "device_semantics.json", "not a regular file"},
		{"a linked file in a copied directory", "2026.7.0", "diagnosis_fixtures/k/a.json", "not a regular file"},
		{"a linked directory", "2026.7.0", "device_images", "not a regular file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, src := regenerateFixture(t, c.version)
			if c.link != "" {
				p := filepath.Join(src, "openccu_data/data", c.link)
				if err := os.RemoveAll(p); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(t.TempDir(), p); err != nil {
					t.Fatal(err)
				}
			}
			out, err := regenerate(t, repo, src)
			if err == nil || !strings.Contains(out, c.want) {
				t.Errorf("err = %v, output %q, want a refusal with %q", err, out, c.want)
			}
			if _, err := os.Stat(filepath.Join(repo, "data/old.json")); err != nil {
				t.Errorf("the committed snapshot was touched: %v", err)
			}
		})
	}
}
