// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

// Package openccudata ships the OCCU/OpenCCU metadata extracts of the
// openccu-data project as a versioned Go artifact: the raw archives
// (translations, easymodes, MASTER-paramset profiles, curated
// overlays), the CCU WebUI device images, plus thin typed accessors for the curated
// device-semantics classifications and the backend feature catalog.
//
// The data snapshot under data/ is regenerated on every openccu-data
// release (see script/regenerate.sh and the repository_dispatch
// workflow); SnapshotVersion records the upstream release it was
// taken from. Consumers decode the archives themselves — this module
// deliberately stays a data artifact, not a lookup framework.
//
// Licensing is split: this module's code is MIT; the extracted data
// inherits the eQ-3 HomeMatic Software License (free for private and
// non-commercial use). See NOTICE.md.
package openccudata

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// SnapshotVersion is the openccu-data release this data snapshot was
// generated from. Stamped by script/regenerate.sh.
const SnapshotVersion = "2026.12.1"

// files carries the embedded data snapshot. Exposed through ReadFile
// so the path layout stays an implementation detail.
//
// The all: prefix keeps underscore-prefixed files
// (profiles/_receiver_type_aliases.json) in the embed — plain
// path patterns silently skip them.
//
//go:embed all:data
var files embed.FS

// ReadFile returns one embedded artifact by its snapshot-relative
// name, e.g. "translation_extract.json.gz",
// "profiles/SWITCH_VIRTUAL_RECEIVER.json.gz",
// "translation_custom/device_models_de.json",
// "device_semantics.json" or
// "device_images/250/coupling/hm-coupling-dim.png".
func ReadFile(name string) ([]byte, error) {
	return files.ReadFile("data/" + name)
}

// ReadDir lists one embedded snapshot directory ("." for the root),
// so consumers can enumerate profile archives and curated overlays
// without hardcoding the file set.
func ReadDir(name string) ([]string, error) {
	path := "data"
	if name != "" && name != "." {
		path += "/" + name
	}
	entries, err := files.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out, nil
}

// deviceSemantics mirrors data/device_semantics.json: curated device
// classifications shared across the stack. Keys starting with "_" are
// documentation.
type deviceSemantics struct {
	DoorbellModels []string `json:"doorbell_models"`
}

var (
	semanticsOnce sync.Once
	doorbellSet   map[string]struct{}
)

// DoorbellModels returns the curated set of device models whose
// press/ring channel is a doorbell rather than a generic button.
// Consumers map the ring press of these devices onto their platform's
// doorbell semantics (e.g. Home Assistant's standard `ring` event
// type). Returns an empty set when the embedded document is missing
// or malformed — callers then fall back to generic button semantics.
func DoorbellModels() map[string]struct{} {
	semanticsOnce.Do(func() {
		doorbellSet = map[string]struct{}{}
		raw, err := ReadFile("device_semantics.json")
		if err != nil {
			return
		}
		var doc deviceSemantics
		if err := json.Unmarshal(raw, &doc); err != nil {
			return
		}
		for _, m := range doc.DoorbellModels {
			if m = strings.TrimSpace(m); m != "" {
				doorbellSet[m] = struct{}{}
			}
		}
	})
	return doorbellSet
}

// FeatureCatalogSchemaVersion is the feature_catalog.json schema this
// module decodes.
const FeatureCatalogSchemaVersion = 1

// Text is a translated string keyed by language ("en", "de").
type Text map[string]string

// FeatureCatalog mirrors data/feature_catalog.json: the curated
// catalog of what each backend variant (CCU, OpenCCU, OpenCCU Lite,
// CCU-Jack, Homegear) offers, per access path ("direct" = aiohomematic,
// "loom" = openccu-loom). It states what a variant can offer; the
// runtime state of one installation is the consumer's business.
type FeatureCatalog struct {
	SchemaVersion int                       `json:"schema_version"`
	Paths         map[string]CatalogPath    `json:"paths"`
	Variants      map[string]CatalogVariant `json:"variants"`
	Features      []CatalogFeature          `json:"features"`
}

// CatalogPath names one access path.
type CatalogPath struct {
	Name Text `json:"name"`
}

// CatalogVariant is one system variant and the paths it is reachable on.
type CatalogVariant struct {
	Name  Text     `json:"name"`
	Note  Text     `json:"note,omitempty"`
	Paths []string `json:"paths"`
}

// CatalogFeature is one catalog entry. Support holds one cell per
// "<variant>/<path>" combination listed in Variants.
type CatalogFeature struct {
	Key      string                 `json:"key"`
	Group    string                 `json:"group"`
	Origin   string                 `json:"origin"`   // "loom" or "catalog"
	Delivery string                 `json:"delivery"` // push, poll, hybrid, on_demand
	Name     Text                   `json:"name"`
	Support  map[string]CatalogCell `json:"support"`
}

// CatalogCell is the support of one feature on one variant/path.
type CatalogCell struct {
	Status   string               `json:"status"` // supported, unsupported, conditional
	Requires []CatalogRequirement `json:"requires,omitempty"`
}

// CatalogRequirement is one condition a "conditional" cell depends on.
// Kind is system, capability, addon, scope, backend or config.
type CatalogRequirement struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
	Note  Text   `json:"note,omitempty"`
}

var (
	catalogOnce sync.Once
	catalog     FeatureCatalog
	catalogErr  error
)

// LoadFeatureCatalog decodes the embedded feature catalog once. It
// fails when the document is missing, malformed or of another
// schema_version; validation of the cells is openccu-data's job.
// The returned value is shared: callers must not modify it.
func LoadFeatureCatalog() (FeatureCatalog, error) {
	catalogOnce.Do(func() {
		raw, err := ReadFile("feature_catalog.json")
		if err != nil {
			catalogErr = err
			return
		}
		if err := json.Unmarshal(raw, &catalog); err != nil {
			catalogErr = err
			return
		}
		if catalog.SchemaVersion != FeatureCatalogSchemaVersion {
			catalogErr = fmt.Errorf("feature_catalog.json: schema_version %d, want %d",
				catalog.SchemaVersion, FeatureCatalogSchemaVersion)
		}
	})
	return catalog, catalogErr
}
