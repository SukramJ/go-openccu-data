# Security audit profile

What a security audit of this library starts from. It is the input of the
owner's `security-audit` method, which several repositories share and which is
kept outside this one. The page describes structure, assumptions and decisions.
It never names an open finding.
Report a vulnerability as [SECURITY.md](../../SECURITY.md) says; its scope is
not repeated here.

go-openccu-data is a data artifact: extracts of the openccu-data project,
embedded in a Go module. It takes no input at run time. What can go wrong is
delivery, and data a consumer renders or uses as a rule.

## What is worth protecting

1. **The release** that openccu-loom compiles in.
2. **The personal access token** the regeneration pushes with.
3. **The redaction rules**, which decide what a public diagnostic report of a
   consumer still contains.
4. **Text and images** a consumer shows in its web page.

## Attackers

| Attacker | Has | In scope |
| --- | --- | --- |
| Whoever can change openccu-data or send its release event | names of tags, files and the version text the regeneration reads | yes, the reference attacker |
| Author of a pull request from a fork | a workflow run without secrets | yes |
| Compromised action of the pipeline | code execution in the job that uses it | yes |
| Consumer | read access to the embedded data | no |

## Entry points

| Entry point | Default | Protection | Code |
| --- | --- | --- | --- |
| `data-release` event or manual run | on | a repository token is needed to send it | `.github/workflows/regenerate-on-data-release.yml` |
| Copy of the snapshot | in that run | fixed list of source paths; tests in the pull request | `script/regenerate.sh` |
| Tag | maintainers | only a commit on `main`; tests before the release | `.github/workflows/release-on-tag.yml` |
| Dependency updates | on | Go modules only, non-major, checks required; the owner merges updates of actions | `.github/workflows/dependabot-auto-merge.yml` |
| Accessors of the module | on | embedded file system, schema version checked | `openccudata.go` |

## Outbound connections

| To | Trust | Code |
| --- | --- | --- |
| GitHub, SukramJ/openccu-data at the named tag | the same owner | `regenerate-on-data-release.yml` |

## Expected from libraries

None; `go.mod` has no `require` block.

## Expected by consumers

- Embedded data only, no input at run time (openccu-loom).
- The redaction rules compile as patterns and end in linear time.
- Archives decode to a bounded size.

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| `openccudata_test.go` | presence and decoding of the documents, schema versions | content of texts and images |
| CodeQL for Go, `go vet`, gofumpt | the accessors | workflows, scripts, known advisories |

## Accepted by decision

| Decision | Where it is recorded |
| --- | --- |
| The regeneration pushes with a personal token so that the checks run on its pull request | `CLAUDE.md`, "Architecture" |
| Validation of the documents is openccu-data's task | `LoadFeatureCatalog` in `openccudata.go` |

## Slices

The topic letters are those of the method's catalogue: F injection, G files, I
secrets, K supply chain.

| # | Slice | Files | Topics | Last audit |
| --- | --- | --- | --- | --- |
| 1 | Pipeline and script | `.github/`, `script/`, `Makefile` | F, I, K | 2026-12-30, `c39b84d` |
| 2 | Module and data | `openccudata.go`, `data/` | F, G | 2026-12-30, `c39b84d` |
