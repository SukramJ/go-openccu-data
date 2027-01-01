# Resilience audit profile

What a resilience audit of this module starts from. It is the input of the
owner's `resilience-audit` method, which several repositories share and which is
kept outside this one. It never names an open finding.

**go-openccu-data has no state and no runtime events.** It is a data module:
archives, catalogs and images that are compiled into the program of a consumer,
mainly openccu-loom. It writes no file, opens no connection, starts no goroutine
and asks the host to keep nothing. So there is nothing to back up, to lose in a
crash or to repair. What is left is the lift of a consumer onto a new version.

## What a user would lose

Nothing of their own. A missing or wrong entry shows as a missing translation,
profile, image or advice in the consumer.

## State

None. Three catalogs and the doorbell list are held in memory, each decoded
once at the first call (`openccudata.go`).

## Supported upgrades

| From | To | Way back | Where it is promised |
| --- | --- | --- | --- |
| Any tag since v0.1.0 | a later one | the former version in the consumer's `go.mod` | not stated: the README says only that the tags are SemVer, `v0.x`; there is no changelog |

`SnapshotVersion` names the openccu-data release of the data. The feature
catalog, the diagnosis catalog and the redaction rules carry a `schema_version`,
1 in every release that has them.

## Decided by the owner

Decided on 2027-01-01. Where a table on this page says "not stated" on one of these
points, the documentation does not state it yet and this decision counts.

- **Upgrade:** from every release. Versions may be skipped. A step by hand is allowed
  where the documentation names it, for example a renamed option.
- **Way back:** only with a copy made before the update. An older release must not
  silently damage newer data. Ways back that are already documented stay valid.
- **Power cut, full disk, missing peer:** what was confirmed stays, files stay
  readable, and the service goes on without a person or a restart. A library
  must make this possible for its host.

## Dependencies

None at run time. New data comes with each openccu-data release through a
workflow (README, "Regeneration"); without it the last release stays in use.

## Promises

| Event | What the documentation promises | Where |
| --- | --- | --- |
| A catalog that is missing, damaged or of another `schema_version` | the `Load…` function returns an error | the comments in `openccudata.go` |
| A damaged doorbell list | an empty set, without an error; the consumer then treats the devices as plain buttons | `DoorbellModels` in `openccudata.go` |
| Several callers use one catalog | the value is shared, and callers must not change it; for `DoorbellModels`: not stated | the comments in `openccudata.go` |

## Growth

Each catalog once in memory. `ReadFile` returns a copy at every call.

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| `TestSnapshotCarriesCoreArchives`, `TestSnapshotCarriesDeviceImages` | the named files are there | files that a new snapshot drops |
| `TestTranslationExtractDecodes`, `TestFeatureCatalogDecodes`, `TestDiagnosisCatalogDecodes`, `TestRedactionRulesDecode` | these documents decode | the easymode extract, the profiles and the overlays, which the consumer decodes |
| `TestDecodeVersionedRejectsOtherSchema` | another `schema_version` is refused | |
| `TestRegenerateRefuses` | a bad source leaves the old snapshot untouched | a copy that fails halfway |

## Accepted by decision

| Limit | Where it is recorded |
| --- | --- |
| No decoding of the archives here; the consumer does it | README; `CLAUDE.md` |

## Slices

| # | Slice (event, process) | Files | Catalogue topics | Last audit |
| --- | --- | --- | --- | --- |
| 1 | A consumer is lifted onto a new snapshot | `openccudata.go`, `data/`, `script/regenerate.sh` | A | 2027-01-01, on 251ce86 |
