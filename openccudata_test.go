// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

package openccudata

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"strings"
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
		"diagnosis_catalog.json",
		"redaction_rules.json",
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
	models["not a model"] = struct{}{}
	if _, shared := DoorbellModels()["not a model"]; shared {
		t.Error("a caller's change reaches the next caller")
	}
	delete(models, "not a model")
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

func TestDiagnosisCatalogDecodes(t *testing.T) {
	cat, err := LoadDiagnosisCatalog()
	if err != nil {
		t.Fatalf("LoadDiagnosisCatalog: %v", err)
	}
	if len(cat.Codes) == 0 {
		t.Fatal("catalogue decoded empty")
	}
	if cat.Fallback.Summary["en"] == "" || cat.Fallback.Summary["de"] == "" {
		t.Error("fallback summary needs en and de")
	}
	for code, d := range cat.Codes {
		if d.Parent != nil {
			if _, ok := cat.Codes[*d.Parent]; !ok {
				t.Errorf("%s: parent %q is not a code", code, *d.Parent)
			}
		}
		if len(d.Kinds) == 0 || len(d.Steps) == 0 || d.Summary["en"] == "" || d.Summary["de"] == "" {
			t.Errorf("%s: kinds, steps and an en/de summary are required", code)
		}
	}
}

func TestDiagnosisFixturesNameCatalogueCodes(t *testing.T) {
	cat, err := LoadDiagnosisCatalog()
	if err != nil {
		t.Fatalf("LoadDiagnosisCatalog: %v", err)
	}
	kinds, err := ReadDir("diagnosis_fixtures")
	if err != nil || len(kinds) == 0 {
		t.Fatalf("ReadDir(diagnosis_fixtures) = %v, %v", kinds, err)
	}
	covered := map[string]bool{}
	for _, kind := range kinds {
		names, err := ReadDir("diagnosis_fixtures/" + kind)
		if err != nil {
			t.Fatalf("ReadDir(%s): %v", kind, err)
		}
		for _, n := range names {
			raw, err := ReadFile("diagnosis_fixtures/" + kind + "/" + n)
			if err != nil {
				t.Fatal(err)
			}
			var fx struct {
				Expect struct {
					Code *string `json:"code"`
				} `json:"expect"`
			}
			if err := json.Unmarshal(raw, &fx); err != nil {
				t.Fatalf("%s/%s: %v", kind, n, err)
			}
			if fx.Expect.Code == nil {
				continue
			}
			if _, ok := cat.Codes[*fx.Expect.Code]; !ok {
				t.Errorf("%s/%s: unknown code %q", kind, n, *fx.Expect.Code)
			}
			covered[*fx.Expect.Code] = true
		}
	}
	for code := range cat.Codes {
		if !covered[code] {
			t.Errorf("code %s has no fixture in the snapshot", code)
		}
	}
}

func TestRedactionRulesDecode(t *testing.T) {
	rules, err := LoadRedactionRules()
	if err != nil {
		t.Fatalf("LoadRedactionRules: %v", err)
	}
	if rules.Token.Format != "{class}#{hash}" || len(rules.Classes) == 0 || len(rules.Scrubber) == 0 {
		t.Fatalf("rules decoded incomplete: %+v", rules.Token)
	}
	if rules.Scrubber[0].Step != "known_identifiers" {
		t.Errorf("first scrubber step %q, want known_identifiers", rules.Scrubber[0].Step)
	}
}

func TestDecodeVersionedRejectsOtherSchema(t *testing.T) {
	var d DiagnosisCatalog
	err := decodeVersioned("diagnosis_catalog.json", []byte(`{"schema_version": 2}`), &d,
		func() int { return d.SchemaVersion }, DiagnosisCatalogSchemaVersion)
	if err == nil || !strings.Contains(err.Error(), "schema_version 2, want 1") {
		t.Fatalf("err = %v, want a schema_version mismatch", err)
	}
	if err := decodeVersioned("x.json", []byte(`{`), &d, func() int { return 0 }, 1); err == nil {
		t.Fatal("malformed document accepted")
	}
}
