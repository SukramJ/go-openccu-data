# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```sh
go test ./...                  # run all tests
go test -run TestName ./...    # run a single test
go vet ./...                   # static checks (CI runs this)
go run mvdan.cc/gofumpt@v0.12.0 -l .   # CI fails if any file is not gofumpt-formatted
script/regenerate.sh <path-to-openccu-data-checkout>   # regenerate data/ snapshot
```

There are no external dependencies; the module is a single package at the repo root.

## What this repository is

A **data artifact, not a lookup framework** — this constraint is deliberate and should be preserved. It ships the [openccu-data](https://github.com/SukramJ/openccu-data) metadata extracts (translations, easymodes, MASTER-paramset profiles, curated overlays, device semantics, the WebUI device images under `device_images/250/`) as an embedded Go module. Consumers (primarily [openccu-loom](https://github.com/SukramJ/openccu-loom), `internal/ccudata`) decode the archives themselves and layer lookup semantics on top. Resist adding parsing/lookup logic here; the only typed accessors are `DoorbellModels()` for the small curated `device_semantics.json`, `LoadFeatureCatalog()`, a plain decode of the curated `feature_catalog.json`, and `LoadDiagnosisCatalog()` / `LoadRedactionRules()`, plain decodes of the CCU diagnosis contract (validation stays in openccu-data; the `diagnosis_fixtures/` stay raw).

## Architecture

- `openccudata.go` — the entire API: `ReadFile`/`ReadDir` over an `embed.FS`, plus `SnapshotVersion`, `DoorbellModels()`, `LoadFeatureCatalog()`, `LoadDiagnosisCatalog()` and `LoadRedactionRules()`. The embed uses `//go:embed all:data` — the `all:` prefix is required, otherwise underscore-prefixed files (`profiles/_receiver_type_aliases.json`) are silently dropped.
- `data/` — **generated, never hand-edited.** `script/regenerate.sh` deletes and recreates the whole tree from an openccu-data checkout and stamps `const SnapshotVersion` in `openccudata.go` from the checkout's `const.py`.
- `.github/workflows/regenerate-on-data-release.yml` — openccu-data's release workflow fires `repository_dispatch` (event `data-release`); this regenerates the snapshot and opens a version-bump PR. Manual fallback: `workflow_dispatch` with the release tag. It pushes with `RELEASE_PAT` (not `GITHUB_TOKEN`) so the PR still triggers CI.

## Versioning

Two independent version schemes: module tags are SemVer (`v0.x`), while `SnapshotVersion` is the upstream openccu-data CalVer release (e.g. `2026.7.0`) the embedded data was taken from. After a regeneration PR merges, a new module tag is expected; pushing a `v*` tag on a commit on `main` triggers `release-on-tag.yml`, which tests the tagged tree and creates the GitHub Release with the embedded snapshot version in its notes.

## Licensing split

Code is MIT; the extracted data under `data/` is under the Homematic Software License 2.0 of eQ-3 (`licenses/HMSL-2.0.txt`). Exceptions: `data/translation_custom/*.json`, `data/device_semantics.json`, `data/feature_catalog.json`, `data/diagnosis_catalog.json`, `data/redaction_rules.json` and `data/diagnosis_fixtures/` are hand-curated by the openccu-data maintainers and MIT. The images of homebrew devices, `data/device_images/250/hb-*.png`, are drawings made for openccu-data and MIT, except `hb-lc-bl2-rd.png` and `hb-cdl-6.png`, which are Apache 2.0 (`licenses/Apache-2.0.txt`). See `NOTICE.md` before moving or redistributing data files.

---

## Which model does which work

Set by the owner for the go-fabric family on 2026-10-10 (go-fabric's
`CLAUDE.md`); the review split of 2026-11-08 (go-fabric #456) likewise.
Adopted here on 2026-11-08; re-cut by the owner on 2026-11-15, mirrored
from go-fabric #529 and openccu-loom #1108 (in the owner's words: "Wichtig
ist, dass die Qualität hoch ist, aber Fable gezielt für die Dinge
eingesetzt wird, die es wirklich besser kann"). The bar is unchanged: a
statement about openccu-data's extracts that lands in this repo is cited
later as fact — a comment that names a caller or a consumer, a docstring
that states what the other side does, a release note — so it comes from
the strongest model. But the strongest model does only the part that needs
it: reading the reference and judging. The writing, the mechanics and the
code review are Opus. The agents in
[Sub-Agent Delegation](#sub-agent-delegation) carry a default model each;
the rows below decide when a call overrides it (`model:` on the Agent
tool). Implementation defaults to Opus.

| Work | Model |
| --- | --- |
| **Coordination** of a slice: starting agents, integrating, guards, pull requests, status | **Opus**, in a fresh session per slice (the state is in the notes and the memory, never in a long context) |
| **Planning and decisions:** the slice plan; the decision briefs for the owner; *which* guard gets built and its bite line; the verdict where openccu-data at `SnapshotVersion`, its `NOTICE.md` and a consumer (openccu-loom's `internal/ccudata`) contradict each other | **Fable**, as a targeted agent |
| **Reading the reference and judging:** what an openccu-data artefact, its CalVer or its licence is at `SnapshotVersion`, and what a consumer (openccu-loom's `internal/ccudata`) takes from it — for `NOTICE.md`, `README.md`, a release note and every comment or docstring that names an openccu-data artefact, a caller or a consumer; the adversarial read of the `hunt` agent | **Fable** gives the verdict with the lines as a short fact note; **Opus** writes the entry or the comment in the file's form; **Fable** reads the finished text once against its note. Every reference statement comes from Fable |
| **Implementation**, also on the paths the next section keeps out of an agent's hands (the regeneration script and workflow — `script/regenerate.sh`, `regenerate-on-data-release.yml` with `RELEASE_PAT` — and the licence boundary in `NOTICE.md`); tests on the embedded data; release notes and docs; rebases and merge conflicts | **Opus** (the `impl` default; also what fast mode runs on) — with the Fable read of the next row before it merges where it touches one of those paths or mirrors a reference |
| **Review** of a slice's pull request | **Opus** does the code review — correctness, concurrency, error paths, tests, the fixed report shape. **Fable** reads on top, bounded: behaviour against openccu-data at `SnapshotVersion`, the paths of the row above, and every finding of high or medium severity for confirmation before it reaches an implementer |
| **Citations** | **Opus** checks every range (the file, the lines, the construct the sentence names). **Fable** reads every citation that is the reason for behaviour ("as openccu-data ships", "openccu-loom reads"), every doubtful one and a sample of the rest |
| Work a test or generator checks immediately: `script/regenerate.sh`, `gofumpt`; search and first reading of a tree whose result a stronger model or the owner reads again | **Sonnet** (the `guard` default; `impl` with `model: "sonnet"`) |
| Mechanical inventories whose answer is a list the caller can re-grep: which files reference X, which links are dead, which entries lack a counterpart | **Haiku** (`sweep` default) |

Sonnet never writes a claim about an openccu-data artefact, its CalVer or
its licence into the repo. Opus does not either: it writes what Fable's
fact note states. Haiku returns lists, never verdicts. When in doubt
whether a statement is a reference fact, it is one.

---

## Sub-Agent Delegation

As go-fabric's and openccu-loom's rule (owner, 2026-10-10). The main
conversation coordinates: integration, guards, sub-agent steering, final
verification, and push / pull request / tag. Planning, contract and wire
decisions and guard specifications come from Fable (the planning row of
[Which model does which work](#which-model-does-which-work)) and reach the
coordinator as a plan or a fact note. It still does not own typing.

**Delegate what a gate can prove; keep what only a reader can accept.**
Delegate freely: table cases, fakes, scaffolding, fixture updates, doc and
link cleanups, version bumps across the changelog set, inventories and grep
sweeps. Never delegate to an agent: the regeneration script, the
workflows, the licence boundary — those are implemented in the
coordinating session, and the stop conditions of `impl`
(`.claude/agents/impl.md`) keep them out; *which* guard gets built is
Fable's. Locating is delegable; reading is not.

| Agent | Default model | Use for |
|---|---|---|
| `impl` | Opus | scoped implementation with a stated acceptance command |
| `guard` | Sonnet | tests from a caller-written guard spec, plus the bite proof |
| `sweep` | Haiku | read-only inventories and grep sweeps, high fan-out |
| `hunt` | Fable | adversarial read-only defect hunt, ranked candidates |

Each default is one row of
[Which model does which work](#which-model-does-which-work); a call that
falls into another row passes `model:` on the Agent tool — `impl` with
`model: "sonnet"` for work a generator or formatter checks immediately.

**Size CPU-bound fan-out from the host, never from a constant** — the owner
works from a 4-core box and a 14-core box:

```sh
cores=$(nproc); agents=$(( (cores - 1) / share ))   # share = cores per agent
```

Check the 1-minute load first; if it is at or above the core count, run one
CPU-bound agent and queue the rest. Eight concurrent agents is a practical
ceiling whatever the core count. Every CPU-bound agent must **pin** its share
in the command it runs (`GOMAXPROCS=<share> go test -p <share> ./internal/x/...`, `golangci-lint run --concurrency=<share>`) — handing out a number without
pinning it changes nothing. Read-only agents cost no core worth counting;
6–8 is a practical ceiling there.

Two hard rules: **no sub-agent runs the full gate (`go test ./...`, `go vet ./...`, `gofumpt -l .`) or a
repo-wide lint** — the full gate runs once, in the main conversation, at the
end of the slice — and **no two writing agents in the same package**
(disjoint file sets, or `isolation: "worktree"`).

Every brief carries five things: the files and public surface plus one style
reference; the acceptance command the agent runs itself; the invariants it
touches; **stop conditions** (new dependency, API or wire change, credential
handling, an ADR-shaped decision — a stop is a successful outcome); and a
report format ≤ 250 words, large artefacts to the scratchpad as a path.

**A report is a claim.** Read the diff, run the gate yourself. For `guard`,
the acceptance artefact is not a green test but the **bite proof**: the named
production line removed, the test observed red with its message, the line
restored, green again.

---

## Token use

Set by the owner on 2026-10-14 ("Wichtig ist mir eine effiziente Nutzung
der Token"), as go-fabric's rule of the same date. A slice costs on
the order of half a million to a million tokens per implementing agent
before the owner's review; the rules below are what keeps that from
doubling.

- **Read slices, not files.** `sed -n a,bp`, `grep -n` with a tight
  pattern and `head`; a whole file only when the task is the file. Never
  re-read what is already in context; cite the earlier read.
- **Delegate first reads.** A source tree's inventory (openccu-data, openccu-loom's `internal/ccudata`, this repo)
  is a `sweep` or Sonnet read written to the scratchpad with `file:line`
  for every fact; the owner spot-checks the load-bearing lines and verifies
  every fact about openccu-data's extracts before it enters a brief or
  `NOTICE.md` or `README.md` — the agent's result is a map, never a citation.
- **Logs by their summary.** The gate (`go test ./...`, `go vet ./...`, `gofumpt -l .`) runs in the
  background with a summary file (one line per gate, `FAIL`/`ok` lines
  only); read the summary, and open a log only on failure, with `grep` for
  the failure markers and the error strings — never `cat`. The same for CI:
  the job log is fetched once to a file and grepped.
- **One turn, every independent call.** Reads, checks and background
  starts that do not depend on each other go out together; a wait is a
  `Monitor` or an `until` loop in the background, not polling by hand.
- **Short artefacts.** A brief names files, decisions and the acceptance
  command, not prose; a report follows the fixed shape of
  [Sub-Agent Delegation](#sub-agent-delegation) (≤ 250 words, large
  artefacts as a scratchpad path); status messages to the owner are short,
  outcome first, in German.
- **Skip what cannot have changed.** No regeneration for a comment change;
  no second gate run for a notes-only commit — say what was skipped and
  why.
- **Edit by script.** Several replacements in several files are one
  scripted call with asserted anchors, not a chain of interactive edits;
  a generated file (`data/`) is regenerated, never patched.
- **The strongest model for the part that needs it.** Set by the owner on
  2026-11-15. Fable reads references, judges and plans (the table above);
  it does not coordinate, format, write prose or run mechanics. A Fable
  agent's brief is bounded: the lines to read, the question to answer, a
  fact note back.
- **Few turns in a long session.** A coordinator waits for several agents
  at once and integrates them together; a status message carries new
  information or is not sent; a slice starts in a fresh session.
- **The assistant says when to clear the context.** Set by the owner on
  2026-11-15. It does not wait to be asked: it proposes a fresh session
  when a slice or a pull request is merged; when the context has been
  summarised once and the work that remains is of another kind; or when
  what it still needs fits in a short hand-over and the turns are mostly
  waiting for agents or pipelines. It does NOT propose one while agents of
  the session are running or a decision of the owner is open. The proposal
  comes with the hand-over already written — the state, the open points
  with where each goes, the next step, the lessons — into the memory file
  and the notes (never only into the chat), and with the exact way to go
  on: `/clear`, the model to switch to (`/model`), and the first message
  to send, which names the files to read.
- **The pipeline's guards before the pull request, not after.** The local
  guard set is `make check` (`go vet`, the gofumpt check and
  `go test -race`), which runs what `.github/workflows/ci.yml` runs. A red
  pipeline costs a round of coordinator turns.
- **Agents read what the brief names.** An implementing agent gets the
  file list and the pinned sources in the brief, reads those, and reports
  in the fixed shape; it does not survey the tree. One agent per brief;
  two agents only on disjoint paths, at most one Opus agent at a time.
- **Push, pull request and tag are the session's own calls.** An
  implementing agent works locally — branch, commits, guards — and
  reports; the owner's session reads the diff, runs the gate, pushes,
  opens the pull request and tags the merge commit; the owner merges. A
  delegated push, pull request or tag is refused by the auto-mode
  classifier ("Create Public Surface", 2026-11-07), and the review in
  [Which model does which work](#which-model-does-which-work) sits
  between the agent's report and the push anyway.
