// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

package openccudata

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"testing"
)

// TestSnapshotCarriesCoreArchives pins the artifact set consumers rely
// on: the two extracts, the curated overlays, the profile archives and
// the device-semantics document.
func TestSnapshotCarriesCoreArchives(t *testing.T) {
	for _, name := range []string{
		"translation_extract.json.gz",
		"easymode_extract.json.gz",
		"device_semantics.json",
		"feature_catalog.json",
		"profiles/_receiver_type_aliases.json",
	} {
		if _, err := ReadFile(name); err != nil {
			t.Errorf("ReadFile(%q): %v", name, err)
		}
	}
	profiles, err := ReadDir("profiles")
	if err != nil || len(profiles) < 2 {
		t.Fatalf("ReadDir(profiles) = %v, err=%v — want several archives", profiles, err)
	}
	custom, err := ReadDir("translation_custom")
	if err != nil || len(custom) == 0 {
		t.Fatalf("ReadDir(translation_custom) = %v, err=%v — want curated overlays", custom, err)
	}
}

// TestTranslationExtractDecodes proves the gz archive is a valid
// gzip-compressed JSON document.
func TestTranslationExtractDecodes(t *testing.T) {
	raw, err := ReadFile("translation_extract.json.gz")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	blob, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(blob, &doc); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(doc) == 0 {
		t.Fatal("translation extract decoded empty")
	}
}

// TestDoorbellModelsCuratedSet pins the curated doorbell
// classification.
func TestDoorbellModelsCuratedSet(t *testing.T) {
	models := DoorbellModels()
	for _, want := range []string{"HM-Sen-DB-PCB", "HmIP-DBB", "HmIP-DSD-PCB"} {
		if _, ok := models[want]; !ok {
			t.Errorf("DoorbellModels missing %s", want)
		}
	}
	if _, ok := models["HmIP-PS"]; ok {
		t.Error("HmIP-PS must not classify as doorbell")
	}
}

// TestSnapshotVersionStamped guards the regenerate script's stamp.
func TestSnapshotVersionStamped(t *testing.T) {
	if SnapshotVersion == "" {
		t.Fatal("SnapshotVersion empty")
	}
}

// TestSnapshotCarriesDeviceImages pins the device image tree: a plain
// image, one under coupling/ (referenced by device_icons as
// "coupling/<name>.png") and an underscore-prefixed one, which the
// embed only keeps because of the all: prefix. Each must be a PNG.
func TestSnapshotCarriesDeviceImages(t *testing.T) {
	pngMagic := []byte("\x89PNG\r\n\x1a\n")
	for _, name := range []string{
		"device_images/250/PushButton-2ch-wm.png",
		"device_images/250/coupling/hm-coupling-dim.png",
		"device_images/250/coupling/_hm-coupling-onoff.png",
	} {
		raw, err := ReadFile(name)
		if err != nil {
			t.Errorf("ReadFile(%q): %v", name, err)
			continue
		}
		if !bytes.HasPrefix(raw, pngMagic) {
			t.Errorf("ReadFile(%q): not a PNG", name)
		}
	}
}

// TestFeatureCatalogDecodes pins the catalog contract consumers rely
// on: every feature carries one cell per variant/path combination,
// keys are unique and the enums hold the documented values.
func TestFeatureCatalogDecodes(t *testing.T) {
	cat, err := LoadFeatureCatalog()
	if err != nil {
		t.Fatalf("LoadFeatureCatalog: %v", err)
	}
	if len(cat.Features) == 0 || len(cat.Variants) == 0 {
		t.Fatalf("catalog decoded empty: %d features, %d variants", len(cat.Features), len(cat.Variants))
	}
	want := map[string]struct{}{}
	for vk, v := range cat.Variants {
		for _, p := range v.Paths {
			if _, ok := cat.Paths[p]; !ok {
				t.Errorf("variant %s: unknown path %q", vk, p)
			}
			want[vk+"/"+p] = struct{}{}
		}
	}
	statuses := map[string]bool{"supported": true, "unsupported": true, "conditional": true}
	deliveries := map[string]bool{"push": true, "poll": true, "hybrid": true, "on_demand": true}
	seen := map[string]bool{}
	for _, f := range cat.Features {
		if seen[f.Key] {
			t.Errorf("duplicate key %s", f.Key)
		}
		seen[f.Key] = true
		if !deliveries[f.Delivery] {
			t.Errorf("%s: delivery %q", f.Key, f.Delivery)
		}
		if f.Name["en"] == "" || f.Name["de"] == "" {
			t.Errorf("%s: name needs en and de", f.Key)
		}
		if len(f.Support) != len(want) {
			t.Errorf("%s: %d cells, want %d", f.Key, len(f.Support), len(want))
		}
		for ck, c := range f.Support {
			if _, ok := want[ck]; !ok {
				t.Errorf("%s: unknown cell %s", f.Key, ck)
			}
			if !statuses[c.Status] {
				t.Errorf("%s/%s: status %q", f.Key, ck, c.Status)
			}
			if (c.Status == "conditional") != (len(c.Requires) > 0) {
				t.Errorf("%s/%s: requires only and always on conditional cells", f.Key, ck)
			}
		}
	}
}
