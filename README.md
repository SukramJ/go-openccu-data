# go-openccu-data

[openccu-data](https://github.com/SukramJ/openccu-data) as a versioned
Go artifact: the OCCU/OpenCCU metadata extracts (translations,
easymodes, MASTER-paramset profiles, curated overlays, curated device
semantics, device images under `device_images/250/`: copies from the CCU WebUI, own drawings for homebrew devices) embedded into a Go module with thin typed accessors.

The snapshot under `data/` is regenerated automatically on every
openccu-data release (`repository_dispatch` → regenerate workflow →
version-bump PR); `openccudata.SnapshotVersion` records the upstream
release it was taken from. Consumers decode the archives themselves —
this module deliberately stays a **data artifact**, not a lookup
framework.

## Usage

```go
import openccudata "sukramj.dev/go-openccu-data"

raw, err := openccudata.ReadFile("translation_extract.json.gz")
models := openccudata.DoorbellModels() // curated device semantics
cat, err := openccudata.LoadFeatureCatalog() // curated backend feature catalog
diag, err := openccudata.LoadDiagnosisCatalog() // curated CCU diagnosis codes
rules, err := openccudata.LoadRedactionRules() // public-report redaction rules
fx, err := openccudata.ReadDir("diagnosis_fixtures/ccu-reachability") // raw shared fixtures
```

Primary consumer:
[openccu-loom](https://github.com/SukramJ/openccu-loom)
(`internal/ccudata` decodes the archives and layers its lookup
semantics on top).

## Versioning

Module tags are independent SemVer (`v0.x`); the embedded data stand
is identified by `SnapshotVersion` (the openccu-data CalVer release).

## Regeneration

```sh
script/regenerate.sh <path-to-openccu-data-checkout>
```

CI regeneration is triggered by openccu-data's release workflow via
`repository_dispatch` (event `data-release`); manual fallback:
`workflow_dispatch` with the release tag. Its pull request lists the files and
keys the new snapshot dropped (`script/datadiff`); removals come as patch
releases too. A run that fails opens an issue.

## Security

Report a vulnerability privately, see [SECURITY.md](./SECURITY.md).

## Licensing

Code is MIT. The extracted data is under the Homematic Software License 2.0
of eQ-3 ([text](./licenses/HMSL-2.0.txt)). The curated files and the drawings of
homebrew devices are MIT, two homebrew images are Apache 2.0
([text](./licenses/Apache-2.0.txt)) — see [`NOTICE.md`](./NOTICE.md).
