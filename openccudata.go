// SPDX-License-Identifier: MIT
// Copyright (C) 2026 go-openccu-data authors.

// Package openccudata ships the OCCU/OpenCCU metadata extracts of the
// openccu-data project as a versioned Go artifact: the raw archives
// (translations, easymodes, MASTER-paramset profiles, curated
// overlays), the device images (copies from the CCU WebUI, own drawings
// for homebrew devices), plus thin typed accessors for the curated
// device-semantics classifications and the backend feature catalog.
//
// The data snapshot under data/ is regenerated on every openccu-data
// release (see script/regenerate.sh and the repository_dispatch
// workflow); SnapshotVersion records the upstream release it was
// taken from. Consumers decode the archives themselves — this module
// deliberately stays a data artifact, not a lookup framework.
//
// Licensing is split: this module's code is MIT; the extracted data
// is under the Homematic Software License 2.0 of eQ-3
// (licenses/HMSL-2.0.txt); the curated files and the drawings of
// homebrew devices are MIT, two homebrew images are Apache 2.0
// (licenses/Apache-2.0.txt). See NOTICE.md.
package openccudata

import (
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"sync"
)

// SnapshotVersion is the openccu-data release this data snapshot was
// generated from. Stamped by script/regenerate.sh.
const SnapshotVersion = "2026.12.14"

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
// The set is the caller's own.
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
	return maps.Clone(doorbellSet)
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

// DiagnosisCatalogSchemaVersion is the diagnosis_catalog.json schema
// this module decodes.
const DiagnosisCatalogSchemaVersion = 1

// RedactionRulesSchemaVersion is the redaction_rules.json schema this
// module decodes.
const RedactionRulesSchemaVersion = 1

// DiagnosisCatalog mirrors data/diagnosis_catalog.json: the curated CCU
// diagnosis codes of openccu-loom ADR 0098. A producer emits a code and
// its placeholders; every text comes from here. The normative schema is
// openccu-data's schemas/diagnosis_catalog.schema.json.
type DiagnosisCatalog struct {
	SchemaVersion int                  `json:"schema_version"`
	Codes         map[string]Diagnosis `json:"codes"`
	Fallback      DiagnosisFallback    `json:"fallback"`
}

// Diagnosis is one catalogue code.
type Diagnosis struct {
	Kinds          []string        `json:"kinds"`
	Responsibility string          `json:"responsibility"` // user, environment, ccu, device, loom, open, none
	Shared         []string        `json:"shared"`
	Likely         bool            `json:"likely"`
	Severity       string          `json:"severity"` // warning, error, critical
	Action         *string         `json:"action"`   // nil or "reauth"
	LearnMoreURL   *string         `json:"learn_more_url"`
	Parent         *string         `json:"parent"`
	Origin         string          `json:"origin"` // both, loom, direct
	Summary        Text            `json:"summary"`
	Steps          []DiagnosisStep `json:"steps"`
	Placeholders   []string        `json:"placeholders"`
}

// DiagnosisStep is one guided step; ID is stable across text changes.
type DiagnosisStep struct {
	ID   string `json:"id"`
	Text Text   `json:"text"`
}

// DiagnosisFallback is the text for a code the consumer does not know;
// its only placeholder is {code}.
type DiagnosisFallback struct {
	Summary Text `json:"summary"`
}

// RedactionRules mirrors data/redaction_rules.json: identifier classes,
// token format, attribute-key allow-list and free-text scrubber order for
// the public variant of a CCU diagnostic report.
type RedactionRules struct {
	SchemaVersion            int                       `json:"schema_version"`
	Token                    RedactionToken            `json:"token"`
	Classes                  map[string]RedactionClass `json:"classes"`
	AddressClasses           []string                  `json:"address_classes"`
	AttributeKeys            RedactionAttributeKeys    `json:"attribute_keys"`
	PlainValues              []string                  `json:"plain_values"`
	KnownIdentifierMinLength int                       `json:"known_identifier_min_length"`
	Scrubber                 []RedactionScrubStep      `json:"scrubber"`
	Secrets                  string                    `json:"secrets"`
}

// RedactionToken describes how an identifier becomes a token.
type RedactionToken struct {
	Format    string `json:"format"` // "{class}#{hash}"
	Hash      string `json:"hash"`   // "hmac-sha256"
	HashBytes int    `json:"hash_bytes"`
	SaltBytes int    `json:"salt_bytes"`
	SaltScope string `json:"salt_scope"` // "report"
}

// RedactionClass is one identifier class.
type RedactionClass struct {
	Description string `json:"description"`
}

// RedactionAttributeKeys is the allow-list: Identifier maps a key to its
// class, Descriptive keys stay readable, InterfaceID keys keep the
// interface name and replace the central part.
type RedactionAttributeKeys struct {
	Identifier  map[string]string `json:"identifier"`
	InterfaceID []string          `json:"interface_id"`
	Descriptive []string          `json:"descriptive"`
}

// RedactionScrubStep is one free-text scrubber step, applied in order.
// Class "address_class" means the token class is the IP's address class.
type RedactionScrubStep struct {
	Step            string `json:"step"`
	Pattern         string `json:"pattern,omitempty"`
	Class           string `json:"class,omitempty"`
	Order           string `json:"order,omitempty"`
	CaseInsensitive bool   `json:"case_insensitive,omitempty"`
}

var (
	diagnosisOnce sync.Once
	diagnosis     DiagnosisCatalog
	diagnosisErr  error

	redactionOnce sync.Once
	redaction     RedactionRules
	redactionErr  error
)

// LoadDiagnosisCatalog decodes the embedded diagnosis catalogue once. It
// fails when the document is missing, malformed or of another
// schema_version; validation of the entries is openccu-data's job. The
// shared fixtures stay raw: ReadDir("diagnosis_fixtures/<kind>") and
// ReadFile, because each consumer maps them onto its own signals. The
// returned value is shared: callers must not modify it.
func LoadDiagnosisCatalog() (DiagnosisCatalog, error) {
	diagnosisOnce.Do(func() {
		diagnosisErr = loadVersioned("diagnosis_catalog.json", &diagnosis, func() int { return diagnosis.SchemaVersion }, DiagnosisCatalogSchemaVersion)
	})
	return diagnosis, diagnosisErr
}

// LoadRedactionRules decodes the embedded redaction rule list once, with
// the same contract as LoadDiagnosisCatalog.
func LoadRedactionRules() (RedactionRules, error) {
	redactionOnce.Do(func() {
		redactionErr = loadVersioned("redaction_rules.json", &redaction, func() int { return redaction.SchemaVersion }, RedactionRulesSchemaVersion)
	})
	return redaction, redactionErr
}

// loadVersioned decodes name into dst and checks its schema_version.
func loadVersioned(name string, dst any, version func() int, want int) error {
	raw, err := ReadFile(name)
	if err != nil {
		return err
	}
	return decodeVersioned(name, raw, dst, version, want)
}

// decodeVersioned is loadVersioned without the embed read, so a test can
// feed a document of another schema_version.
func decodeVersioned(name string, raw []byte, dst any, version func() int, want int) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if got := version(); got != want {
		return fmt.Errorf("%s: schema_version %d, want %d", name, got, want)
	}
	return nil
}
