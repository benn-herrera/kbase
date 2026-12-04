# A scoring run writes the KB only when it writes its results

A `kbase score` run leaves `kb-root/` untouched until the write of its results issues a batch: the
derived views are rebuilt by that batch and by nothing before it. A run none of whose values
reaches a batch — a dry run, a refused run, or one whose calls all failed, were cancelled before
any answer, or were discarded — leaves `kb-root/` byte-identical. Every run but a dry run still
refuses, before any model call, a KB whose `kb-root/CLAUDE.md` the write of its results would
refuse. This serves whoever runs `score` — a person at the terminal or an agent through MCP — and
anyone reading the KB's git state after a run that wrote nothing.

The preceding is a summary of the detailed design below. Summaries are unavoidably lossy. The summary text is not to be consistency checked. The design is authoritative.

## SPEC delta

### [SPEC §8 Refresh and format](PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/refresh-and-format.md)

This leaf is removed; SPEC §8 Preconditions and writes replaces it.

### SPEC §8 Preconditions and writes

The leaf `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/preconditions-and-writes.md`:

```
#### Preconditions and writes

A KB whose load fails ([§10](../../10-metadata-format-version/the-load-every-fault-refused.md)) is refused before the run takes its locks, naming each fault. A KB in an older format is refused before it too, dry run or not, while its conversion is pending (`check: index`, remedy `kbase update-format`, [§10](../../10-metadata-format-version/one-version-read-and-written.md)); its result has `migration`. Every run but a dry run also refuses before it a KB the write of its results would refuse: one whose `kb-root/CLAUDE.md` exists and is not the redirect (`check: agents-redirect`, [§3](../../3-compatibility-contract/stamped-documents.md)).

A run writes nothing under `kb-root/` before the write of its results ([Writing the results](writing-the-results.md)), and that write writes only where at least one value reaches its batch. A run none of whose values reaches a batch — a dry run, a refused run, a run cancelled or failed before any item was answered, or one whose every answered value is written nowhere — leaves `kb-root/` byte-identical, derived views included. A summary page stale before a run, or left stale by a crash inside the write of the results, is reported by `verify` (`register-freshness`, [§8](../verify.md)); every derived view is rebuilt by the next write batch, a later run's write of its results included.
```

### [SPEC §8 `score`](PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/index.md)

**As it stands:**

```
- [§8 Refresh and format](refresh-and-format.md)
```

**Becomes:**

```
- [§8 Preconditions and writes](preconditions-and-writes.md)
```

### [SPEC entry point](PROJECT_DOCS/SPEC/entry-point.md)

**As it stands:**

```
    - [§8 Refresh and format](8-maintenance-subcommands/score/refresh-and-format.md)
```

**Becomes:**

```
    - [§8 Preconditions and writes](8-maintenance-subcommands/score/preconditions-and-writes.md)
```

### [SPEC §8 Outcomes](PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/outcomes.md)

**As it stands:**

```
`failed` when an item's call or write failed, or the start rebuild did; `retry` (`check: lock`, [§6](../../6-build-state-ledger-and-monitoring/git-holds-the-recoverable-record.md)) while another run holds the run lock and has not yet recorded itself, while another repository's run holds a state store shared through `--state-dir`, or where the start rebuild could not take the KB write lock past the wait;
```

**Becomes:**

```
`failed` when an item's call or write failed; `retry` (`check: lock`, [§6](../../6-build-state-ledger-and-monitoring/git-holds-the-recoverable-record.md)) while another run holds the run lock and has not yet recorded itself, or while another repository's run holds a state store shared through `--state-dir`;
```

**As it stands:**

```
- a pending conversion, and a load error ([Refresh and format](refresh-and-format.md));
```

**Becomes:**

```
- a pending conversion, a load error, and, but for a dry run, a `kb-root/CLAUDE.md` that exists and is not the redirect ([Preconditions and writes](preconditions-and-writes.md));
```

### [SPEC §8 The closing record](PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-closing-record.md)

**As it stands:**

```
A `failed` run ends with `failures`. Where the item loop itself failed, it holds
```

**Becomes:**

```
A `failed` run ends with `failures`: it holds
```

**As it stands:**

```
summary, the ledger's line being the one place a reply appears whole; a run the start rebuild stopped ends with one `check: error` item naming the rebuild's own error.
```

**Becomes:**

```
summary, the ledger's line being the one place a reply appears whole.
```

**As it stands:**

```
It is absent from a dry run and from a stop before the item loop: the start rebuild's, the ledger's or the load's.
```

**Becomes:**

```
It is absent from a dry run and from any stop before the item loop.
```

### [SPEC §8 The run's locks](PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-run-s-locks.md)

**As it stands:**

```
before it writes anything and before its start rebuild:
```

**Becomes:**

```
before it writes anything:
```

### [SPEC §8 The scoring role](PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-scoring-role.md)

**As it stands:**

```
naming that key, before the KB is opened and before the run's start rebuild — and
```

**Becomes:**

```
naming that key, before the KB is opened — and
```

### [SPEC §8 One write lock](PROJECT_DOCS/SPEC/8-maintenance-subcommands/write-batches/one-write-lock.md)

**As it stands:**

```
`score` takes it around writing its results — every value the run produced, after the item loop — and around its rebuild at the start, never across the run
```

**Becomes:**

```
`score` takes it only around writing its results — every value the run produced, after the item loop — never across the run
```

### [SPEC §11 Tools](PROJECT_DOCS/SPEC/11-the-mcp-server/tools.md)

**As it stands:**

```
A run starting during a write waits that write out before its first stage (`build`) or its first rebuild of the derived views (`score`), and is visible to `status` while it waits.
```

**Becomes:**

```
A `build` starting during a write waits that write out before its first stage, and is visible to `status` while it waits; a `score` run waits out a write only when it writes its results ([§8](../8-maintenance-subcommands/write-batches/one-write-lock.md)).
```

## ARCHITECTURE delta

### [ARCHITECTURE §2 Invariants](PROJECT_DOCS/ARCHITECTURE/2-invariants.md)

**As it stands:**

```
by `cmd`'s `holdWriting` once the lock is held (the leftover of a killed run) and in the release it returns (the verb's own); by a scoring run's landing before it lets the lock go;
```

**Becomes:**

```
by `cmd`'s `holdKB` once the lock is held (the leftover of a killed run) and in the release it returns (the verb's own); by a scoring run's landing only where it issues a batch, before the batch (the leftover of a killed run) and before it lets the lock go, so a landing that issues none leaves `kb-root/` as it found it;
```

### [ARCHITECTURE §6 The verb](PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/scoring/the-verb.md)

**As it stands:**

```
`runScore` calls `scoreRun`, the body. `cmd/score.go` keeps the role, the `Ask`, the locks, the start
rebuild and the resume call, in this order:
```

**Becomes:**

```
`runScore` calls `scoreRun`, the body. `cmd/score.go` keeps the role, the `Ask`, the locks and the
resume call, in this order; none writes under `kb-root/`:
```

**As it stands:**

```
4. `openKB` and the `migration` record; the load-error refusal; the pending-conversion refusal
   (`index.PendingConversion`).
5. `score.RunID`, then the run's locks through `build.Hold` ([§8](../../8-ledger-state-store-and-monitoring/locks.md)), before any record of the run
   is written.
6. One rebuild of the derived views through `holdWriting`, skipped under `--dry-run`, which releases the
   KB write lock before the loop.
7. The `Launch`, `scoringLaunch`, then `score.Invoke` given that `Launch`.
```

**Becomes:**

```
4. `openKB` and the `migration` record; the load-error refusal; the pending-conversion refusal
   (`index.PendingConversion`); and, skipped under `--dry-run`, the refusal the write of the results
   would make of the KB as it stands (`index.Precheck`).
5. `score.RunID`, then the run's locks through `build.Hold` ([§8](../../8-ledger-state-store-and-monitoring/locks.md)), before any record of the run
   is written.
6. The `Launch`, `scoringLaunch`, then `score.Invoke` given that `Launch`.
```

**As it stands:**

```
results rebuilds the derived views, so no rebuild follows the loop.
```

**Becomes:**

```
results rebuilds the derived views, so no rebuild precedes or follows the loop.
```

### [ARCHITECTURE §6 Sheet](PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/sheet.md)

**As it stands:**

```
Every rebuild of the derived views (`index.UpdateFormat`, every caller of `index.Refresh`: `init`,
`score`'s start rebuild, the build's `phase-3a`; and a write batch's `index.PlanDerivation`) reaches the
```

**Becomes:**

```
Every rebuild of the derived views (`index.UpdateFormat`, every caller of `index.Refresh`: `init`,
the build's `phase-3a`; and a write batch's `index.PlanDerivation`) reaches the
```

### [ARCHITECTURE §8 Locks](PROJECT_DOCS/ARCHITECTURE/8-ledger-state-store-and-monitoring/locks.md)

**As it stands:**

```
`cmd/score.go`, before it writes its first record or does its start rebuild.
```

**Becomes:**

```
`cmd/score.go`, before it writes its first record.
```

**As it stands:**

```
`cmd`'s `holdKB` (write batches, `update-format` and `init`) and `holdWriting`, and
`score.landValues`. `holdKB` probes `build.RunningOperation` for a held run lock before it waits on the
write lock and again after taking it, so a run that started during the wait is refused at once. A scoring
run's own start rebuild (`scoreRefresh`) and `landValues` take the KB write lock and make no probe: they
write as the run that holds the run lock. A scoring run holds the KB write lock around writing its
results and around its start rebuild, never across the run ([§6](../6-kb-model-and-maintenance/scoring/writing-the-results.md)).
```

**Becomes:**

```
`cmd`'s `holdKB` (write batches, `update-format` and `init`) and
`score.landValues`. `holdKB` probes `build.RunningOperation` for a held run lock before it waits on the
write lock and again after taking it, so a run that started during the wait is refused at once. A scoring
run's `landValues` takes the KB write lock and makes no probe: it writes as the run that holds the run
lock. A scoring run holds the KB write lock only around writing its results, never across the run
([§6](../6-kb-model-and-maintenance/scoring/writing-the-results.md)).
```

### [ARCHITECTURE §11 Dependency rules](PROJECT_DOCS/ARCHITECTURE/11-package-map/dependency-rules.md)

**As it stands:**

```
  `statedir` or `kbdocs`: the verb takes the run's locks, opens the KB, resolves the state directory
  and runs the start rebuild of the derived views. A batch reopens the KB, to compare each value's
```

**Becomes:**

```
  `statedir` or `kbdocs`: the verb takes the run's locks, opens the KB and resolves the state
  directory. A batch reopens the KB, to compare each value's
```

### [ARCHITECTURE §11 Loading](PROJECT_DOCS/ARCHITECTURE/11-package-map/loading.md)

**As it stands:**

```
through `index.PendingConversion` before it writes: `write.Run`, `score`'s verb before its start
rebuild of the derived views, and the build's resume (`loadFormat`). No write lands on an unconverted
```

**Becomes:**

```
through `index.PendingConversion` before it writes: `write.Run`, `score`'s verb before it takes the
run's locks, and the build's resume (`loadFormat`). No write lands on an unconverted
```

## Code delta

### [ARCHITECTURE §6 The verb](PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/scoring/the-verb.md)

A refactor that removes the start rebuild's code and leaves the leaf as its delta above has it. The
`index.Precheck` call is the-verb step 4's delta; `landValues`' `kb-temp/` removal is ARCHITECTURE
§2 I13's delta; `holdWriting`'s removal is that of I13 and §8 Locks. Beyond those: in
`cmd/score.go`, `scoreRefresh` and its call go, with its `sayNoDot(opts.Stderr, "score")` notice and
its `retry` with the `lock` item; the `index.Precheck` refusal goes through `refusalOrFailure`;
`sayNoDot` stays, for `init`, `update-format` and the write ops. `holdKB` takes `holdWriting`'s body
with the run-lock probe unconditional. The comments that name the start refresh are corrected: the
scoring-role comment above `scoringRole`'s call, the block above the removed call, and
`Invocation`'s comment in `internal/score/invoke.go`, which no longer says its caller refreshed the
KB. No test or code path names `scoreRefresh` or `holdWriting` afterwards.

Tests that pin the start rebuild, each changed to what the SPEC delta states:

- `cmd/score_test.go` `TestScoreSaysTheKeyTravelsInCleartext`, loopback case: stderr is empty.
- `cmd/score_test.go` `TestScoreFailedRunClosesOnFailures`: its assertions stand; its comment no
  longer reasons through the start refresh.
- `cmd/score_tool_test.go` `TestMCPScoreReportsARunStillStarting` goes: no step of a score run
  waits before its ledger. The launch wait's not-started branch (`internal/mcp/launch.go`), which
  `build` and `score` share, stays pinned by `cmd/mcp_test.go` `TestMCPBuildReportsARunStillStarting`.
- `internal/score/invoke_test.go`, the helper commented "as a caller hands it over: the KB refreshed
  and opened": its `index.Refresh` prepares the fixture and pins nothing; its comment drops
  "refreshed".

New tests:

- A `score` run that makes model calls and writes no value — every call failing — over a KB whose
  summary page is stale and whose `kb-root/.index/kb-temp/` a killed writer left leaves every file
  under `kb-root/` byte-identical. It fails before the change.
- A `score` run, not a dry run, over a KB whose `kb-root/CLAUDE.md` is not the redirect is
  `refused`, `check: agents-redirect`, with no model call made.
