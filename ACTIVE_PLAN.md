# A scoring run writes the KB only when it writes its results

The plan for [ACTIVE_DESIGN.md](ACTIVE_DESIGN.md). It lands the design's change in four packages,
then the post-plan review and its burndown.

## Kickoff

- **Order.** P1 → P2 → P3 → P4 → P5 → P6, each after the one before has landed. P1 and P2 change Go
  code in `cmd/` and `internal/score/` and share the build, so they run serially. P3 and P4 change
  documents only. They follow P2 so that they describe landed code, and they run serially so that
  P4's commit is the plan's one checkpoint.
- **Before the first edit**, every executor runs `git status --short`. Any path in its package's
  scope that shows as modified is someone else's work in progress: stop and report.
- **Who commits.** Executors do not commit and do not edit `ACTIVE_PLAN_STATUS.md`. The dispatching
  session reviews the returned work and makes each package's closing commit: it sets the package's
  row through `edit-plan-ticket`, then runs `git commit -- <scope paths> ACTIVE_PLAN_STATUS.md`. Each
  package closes in that one commit. A package's **Scope** is the set of paths its executor edits.
- **The tree.** `ACTIVE_DESIGN.md`, `ACTIVE_PLAN.md` and `ACTIVE_PLAN_STATUS.md` are untracked.
  P1's closing commit adds all three: the session first runs
  `git add ACTIVE_DESIGN.md ACTIVE_PLAN.md ACTIVE_PLAN_STATUS.md`, because `git commit -- <path>`
  refuses a path git does not track, and names all three in that commit's pathspec. `ROADMAP.md` has
  an uncommitted edit that belongs to no package, and it stays out of every package commit.
- **Retire after replacement.** The start rebuild does two jobs that outlive it. P1 shows each one
  done by its replacement while the start rebuild is still in place, and P2, which removes the start
  rebuild, names P1's done-line run as its precondition.
  - *Refusing a KB whose `kb-root/CLAUDE.md` is not the redirect.* Today only the start rebuild
    refuses it on the score path: `index.Refresh` calls `index.Precheck`
    (`internal/index/refresh.go:174`, `if err := Precheck(r.src); err != nil {`). Nothing before the
    locks does. `openKB` calls `kbload.Open`, which reads only the format stamp
    (`internal/kbload/kbload.go:49-72`). `refuseLoadError` calls `index.Derive` over the records
    (`cmd/update-format.go`, `_, err := index.Derive(src)`). The redirect check is
    `kb.UnmigratedAgentsFile`, and
    `git grep -n UnmigratedAgentsFile -- '*.go' ':!*_test.go'` returns two callers:
    `internal/index/refresh.go:59`, inside `Precheck`, and `internal/kbdocs/kbdocs.go:120`, inside
    `Stamp`. `git grep -n 'kbdocs.Stamp' -- '*.go'` returns `cmd/init.go:158` and
    `internal/build/rows.go:391`, so the score path never reaches `Stamp`. The replacement is an
    explicit `index.Precheck` call before the run's locks, and P1's test shows it refusing.
  - *Clearing a killed writer's `kb-temp/` when the run writes the KB.* Today the start rebuild
    clears it through `holdWriting`, and `landValues` clears it again through its deferred
    `kbwrite.RemoveTemps` (`internal/score/invoke.go:340-344`). That deferred call runs on every
    landing, so on today's tree a landing that issues a batch already clears a leftover. No test pins
    this (`git grep -n 'kb.TempDir' -- 'internal/score/*_test.go'` returns nothing). P1 adds
    that test, which passes on today's tree with the start rebuild in place. P2 moves the clearing to
    a call made before the batch, and the same test must still pass after P2. A landing that issues
    no batch stops clearing the leftover. That is the design's change (ARCHITECTURE §2 I13), and
    P2's tests pin it.
- **No shim.** The repository has release tags (`git tag --sort=-v:refname | head -1` → `v0.11.2`),
  but the design removes the start rebuild outright. No package keeps a flag or a fallback for it.
- **The design and the plan leave.** The commit that lands the plan deletes `ACTIVE_DESIGN.md`,
  `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` and `ACTIVE_PLAN_REVIEW.md`. That commit is the one that
  sets the last burndown item's row to `landed`. Where the review finds nothing to fix, it is P6's
  own commit.

## P1 Refuse a KB the write of the results would refuse, before the run's locks

**Lifetime:** shipped. **Rating:** expert. **Executor:** `devpro:go-coder`.
**Design entries:**
[ARCHITECTURE §6 The verb (ARCHITECTURE delta)](ACTIVE_DESIGN.md#architecture-6-the-verb), the
step-4 pair, and
[ARCHITECTURE §6 The verb (Code delta)](ACTIVE_DESIGN.md#architecture-6-the-verb-1), its
`index.Precheck` sentences.

**Scope:** `cmd/score.go`, `cmd/score_test.go`, `internal/index/refresh.go` and
`internal/score/invoke_test.go`. Nothing else.

**What changes.**

1. `cmd/score.go`. Directly after the pending-conversion refusal
   (`:269`, `if outcome, f, stop := refusalOrFailure(fields, index.PendingConversion(src)); stop {`)
   and before `score.RunID` (`:273`), add a refusal that is skipped under `opts.DryRun`:
   `index.Precheck(src)` passed through `refusalOrFailure(fields, …)`. Give it a one-line comment in
   the style of the comments above it. Leave the start rebuild (`:291-299`, `scoreRefresh`) in
   place: P2 removes it.
2. `internal/index/refresh.go:52`. The comment reads
   `// Precheck is what a refresh and update-format refuse before they write: a`. Score is now a
   caller too, and `internal/write/ops.go:383` already is one. Rewrite the comment so that it states
   what Precheck refuses and no longer lists its callers.

**New tests.**

- **In `cmd/score_test.go`**, built with the incumbent helpers `scoreRepo`, `writeRepo` and
  `scoreIn`. The fixture is a `scoreRepo` KB whose `kb-root/CLAUDE.md` exists and is not the
  redirect, and over which a build holds the operation lock, set up as `TestScoreRefusals` sets one
  up (`build.Hold(filepath.Join(repo, kb.KBDir), buildState, buildstore.KindBuild, "", time.Now())`).
  A non-dry run over that fixture must be `refused`, with exactly one refusal item whose `check` is
  `kb.UnmigratedAgentsCheck` (`internal/kb/leaf.go:257`,
  `const UnmigratedAgentsCheck = "agents-redirect"`), and `dialled` 0.
  - **The defect it fails on:** the refusal arrives only after the run's locks, from the start
    rebuild. On today's tree the run meets the build's lock first, so the test fails with
    `check: lock`. Once P2 removes the start rebuild, nothing but this call keeps a run from asking
    every item and failing at the landing.
- **In `internal/score/invoke_test.go`, beside the `TestLandValues…` tests.**
  - The setup: an `invokeKB` with a file standing in `kb-root/.index/kb-temp/` (`kb.TempDir`), as a
    killed writer would leave it.
  - The call: `landValues(openOnDisk, root, values, log.Discard())` with `invokeValues()`, each
    value's `Judged` set through `judgedNow`, so that every value lands in one batch.
  - The test asserts that every error is nil and that `kb.TempDir` no longer stands.
  - **What it protects:** a stated invariant no test exercises. `kbwrite.RemoveTemps`' contract
    (`internal/kbwrite/kbwrite.go:29-34`, `a writer calls it once its writes are done, and before it
    starts, where a killed writer left the directory`) and ARCHITECTURE §2 I13 (`by a scoring run's
    landing before it lets the lock go`). It passes on today's tree. It is the retire-after-
    replacement run for the `kb-temp/` job (Kickoff), and P2 must leave it passing.

**Done when** `just edit-gate` and `just test` pass. This run is P2's precondition.

## P2 Remove the start rebuild

**Lifetime:** shipped. **Rating:** expert. **Executor:** `devpro:go-coder`.
**Precondition:** P1 has landed, and its done-line run (`just edit-gate`, `just test`) passed with
the start rebuild still in place.
**Design entries:**
[ARCHITECTURE §6 The verb (Code delta)](ACTIVE_DESIGN.md#architecture-6-the-verb-1), all of it
except the `index.Precheck` sentences, which P1 landed. Also the code that two ARCHITECTURE
entries imply:
[ARCHITECTURE §2 Invariants](ACTIVE_DESIGN.md#architecture-2-invariants) and
[ARCHITECTURE §8 Locks](ACTIVE_DESIGN.md#architecture-8-locks).

**Scope:** `cmd/score.go`, `cmd/update-format.go`, `cmd/score_test.go`, `cmd/score_tool_test.go`,
`internal/score/invoke.go`, `internal/score/invoke_test.go` and `internal/score/run.go`. Nothing
else. A needed change outside this list is a stop.

**Line numbers below are from before P1.** P1 inserts lines into `cmd/score.go` after `:269` and
adds a test to `cmd/score_test.go` and `internal/score/invoke_test.go`. Locate each site by its
quoted text, and use a line number only as a hint.

**Reference searches**, run at plan time over `'*.go'`:

- `git grep -l holdWriting` → `cmd/score.go`, `cmd/update-format.go`
- `git grep -l scoreRefresh` → `cmd/score.go`
- `git grep -l 'holdKB('` → `cmd/init.go`, `cmd/update-format.go`, `cmd/write_op.go`. `holdKB`'s
  signature does not change, so none of these is edited.
- `git grep -l sayNoDot` → `cmd/init.go`, `cmd/score.go`, `cmd/score_test.go`,
  `cmd/update-format.go`, `cmd/write_op.go`. `sayNoDot` stays. Only its `score` call and the test
  that expects it go.
- `git grep -l landValues` → `internal/score/invoke.go`, `internal/score/invoke_test.go`. The
  signature does not change.

**What is removed and changed.**

1. `cmd/score.go`:
   - Delete the start-rebuild block (`:291-299`, which opens `// The run's start refresh: the
     derived files are current before the walk,`).
   - Delete `scoreRefresh` and its comment (`:397-418`). With it go the `sayNoDot(opts.Stderr,
     "score")` notice and the `retry` with the `lock` item.
   - Rewrite the scoring-role comment (`:242-245`, `names no model for it refuses before the run's
     start refresh, with the`) so that it no longer names a start refresh.
   - Do not edit `scoreLong` or `scoreCLINote`. P5's "No MCP-surface review" rests on that.
2. `cmd/update-format.go`:
   - Delete `holdWriting` (`:80-113`).
   - `holdKB` (`:72-78`) takes `holdWriting`'s body with the run-lock probe unconditional: the
     probe before the wait, the probe after taking the lock, `kbwrite.RemoveTemps` once the lock is
     held, and the release that removes the verb's `kb-temp/` before it unlocks.
   - Fold the kb-temp sentences of `holdWriting`'s comment into `holdKB`'s comment. Drop the
     sentence about a scoring run's refresh.
3. `internal/score/invoke.go`, `landValues` (`:321-375`). This is the
   [§2 I13](ACTIVE_DESIGN.md#architecture-2-invariants) change: a landing removes `kb-temp/` only
   where it issues a batch.
   - Delete the deferred `kbwrite.RemoveTemps` at `:338-344`.
   - Where `batch` is non-empty, after the loop that builds it and before
     `landBatch(root, values, batch, errs, lg)` (`:373`), call `kbwrite.RemoveTemps(root)` to clear
     the leftover of a killed run. If that removal fails, fail every batched value with its error and
     issue no batch, as `holdKB` fails its verb when its start removal fails.
   - After `landBatch`, with the lock still held, call `kbwrite.RemoveTemps(root)` again, logging a
     failure as `:342` does today.
   - Where no batch is issued, nothing under `kb-root/` is touched.
   - Update the function's comment to match.
4. `internal/score/invoke.go:45-46`. The comment reads `// Invocation is one invocation of a scoring
   run, from a KB its caller has` / `// opened, refreshed and locked.` Drop "refreshed".
5. `internal/score/run.go`. Two comments state that the caller refreshes:
   - `:78-79`: `Publishing what landed` / `is the caller's refresh.`
   - `:122`: `the caller refreshes what the two changed.`

   Rewrite both to say that the batch the write seam issues rebuilds the derived views, and that
   nothing else does.

**Tests that change.** Each changes to what the SPEC delta states.

- `cmd/score_test.go` `TestScoreSaysTheKeyTravelsInCleartext`, the loopback case (`:486-495`):
  stderr is empty. Keep its `t.Setenv("PATH", gitOnlyPath(t))`, which is what would make a
  reinstated start rebuild print the no-dot line. Rewrite its doc comment (`:464-465`, `on a PATH
  without dot, stderr holds` / `only the lines saying no sheet was drawn.`) to match.
- `cmd/score_test.go` `TestScoreFailedRunClosesOnFailures`: its assertions stand. Its comment
  (`:404-407`, `the page stands current from scoreRepo's refresh, so the run's` / `start refresh has
  no changed file to write`) no longer reasons through the start refresh.
- `cmd/score_tool_test.go` `TestMCPScoreReportsARunStillStarting`: delete it, from its doc comment
  at `:391` to its closing brace. The `kbase/internal/write` import goes with it, since `write.` at
  `:408` is the file's only use. The not-started branch of the launch wait
  (`internal/mcp/launch.go`), which `build` and `score` share, stays pinned by
  `TestMCPBuildReportsARunStillStarting` (`git grep -n 'func TestMCPBuildReportsARunStillStarting'`
  → `cmd/mcp_test.go:1020`).
- `internal/score/invoke_test.go:89`: the comment `state, as a caller hands it over: the KB
  refreshed and opened, a run id` drops "refreshed". The `index.Refresh` at `:93` stays: it prepares
  the fixture and pins nothing.
- `internal/score/invoke_test.go` `TestLandValuesFailsARefusedEntryAndLandsTheRest` (`:548-553`).
  Its doc comment says the write batch refuses `clm-ffffff`. It does not. `landValues` fails that
  value with `errItemGone` at its `inKB` check (`internal/score/invoke.go:358-360`,
  `if !inKB(ix, v.Item) {` / `errs[i] = errItemGone`), before any batch, because no `invokeKB`
  record carries `clm-ffffff` (`internal/score/invoke_test.go:43-46`). Rename the test to
  `TestLandValuesFailsAGoneItemAndLandsTheRest` (`git grep -n TestLandValuesFailsARefusedEntry`
  returns only its doc comment and definition, `internal/score/invoke_test.go:548` and `:553`). Rewrite its doc comment to say that the value fails before the
  batch and every other value lands in one mixed batch. Leave its assertions as they are.

A test outside this list may fail because its fixture relied on the start rebuild to make the KB's
derived views current. Where that is the cause, refresh the fixture in its setup, never loosen its
assertion, and name the test in the report. Any other failing test is a finding: report it and do
not edit it.

**New tests.**

- **In `cmd/score_test.go`.**
  - The client: the failing double the incumbent tests use. Pass `scoreIn` the factory
    `func() model.Client { m := modeltest.NewScriptedMock(nil, nil); m.SetError(model.StatusError{Code: http.StatusBadRequest, Body: …}); return m.Client() }`,
    as `TestScoreRecordsAProviderRefusalAsItsOwnReason` does (`cmd/score_scoring_test.go:37-41`).
    `SetError` makes every call fail (`internal/model/modeltest/mockllm.go:243-248`).
  - The run: a non-dry `score` with `scoreOptions{Pass: query.PassRigor}` over a `scoreRepo` KB. It
    makes model calls, lands no value, and ends `failed`.
  - Before the run, make two changes to the KB. First, make the summary page stale. The page is
    `kb-root/kb-summary.md` (`filepath.Join(repo, kb.KBDir, kb.RegisterFile)`; `kb.RegisterFile` is
    `format40.SummaryFile`, `internal/formats/format40/citation.go:69`, `= "kb-summary.md"`), which
    `scoreRepo`'s refresh writes. Fail the test if it does not stand, then append a line to it.
    Second, stand a file in `kb-root/.index/kb-temp/` (`kb.TempDir`), as a killed writer would
    leave it.
  - The test asserts that every path and byte under `kb-root/` is unchanged by the run, the stale
    page and the leftover file included.
  - **Defect:** the start rebuild rewrites the stale page and removes the leftover, so the test
    fails before this package.
- **In `internal/score/invoke_test.go`, beside the `TestLandValues…` tests.**
  - The setup: an `invokeKB` with a file standing in `kb-root/.index/kb-temp/`.
  - The call: `landValues` given values that all fail before the batch. Use a value for
    `clm-ffffff`, which fails with `errItemGone` at the `inKB` check (`invoke.go:358-360`), as in the
    renamed `TestLandValuesFailsAGoneItemAndLandsTheRest`.
  - The test asserts that the leftover still stands.
  - **Defect:** today's deferred `RemoveTemps` (`:338-344`) runs once the lock is taken, whether or
    not a batch is issued, so the test fails before this package.

P1's `kb-temp/` test in `internal/score/invoke_test.go` (a landing that issues a batch clears a
leftover) must still pass. After this package, the call before the batch is what clears it.

**Done when** `just edit-gate`, `just test` and then `just test-integration` pass.
`test-integration` builds `./bin/kbase` through its recipes' `build` dependency (justfile:246,
`test-integration-results-fixture: build`), and its `score` legs run over that binary. In addition,
`git grep -n -e scoreRefresh -e holdWriting -- '*.go'` must return nothing.

## P3 State the score lock in the maintainer's guide

**Lifetime:** shipped. **Rating:** mechanical. **Executor:** `devpro:tech-writer`.

**Scope:** `docs/maintaining.md`.

In the **Locks.** paragraph of `docs/maintaining.md`, the sentence reads: `` `kbase score` takes the
write lock around its start refresh and its one landing, never across the run.`` (it spans a line
break). Replace that sentence with: `` `kbase score` takes the write lock only around its one
landing, never across the run.`` Rewrap the paragraph to 100 columns. No other sentence changes.

**Done when** `just check-links` passes.

## P4 Apply the SPEC and ARCHITECTURE deltas

**Lifetime:** persistent. **Rating:** mechanical. **Executor:** `devpro:prompt-engineer`.
**Design entries:** every entry under
[SPEC delta](ACTIVE_DESIGN.md#spec-delta) and
[ARCHITECTURE delta](ACTIVE_DESIGN.md#architecture-delta).

**Scope:**

- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/refresh-and-format.md`, moved to
  `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/preconditions-and-writes.md`. Both paths are
  in the scope, and in the closing commit's pathspec.
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/index.md`
- `PROJECT_DOCS/SPEC/entry-point.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/outcomes.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-closing-record.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-run-s-locks.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-scoring-role.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/write-batches/one-write-lock.md`
- `PROJECT_DOCS/SPEC/11-the-mcp-server/tools.md`
- `PROJECT_DOCS/ARCHITECTURE/2-invariants.md`
- `PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/scoring/the-verb.md`
- `PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/sheet.md`
- `PROJECT_DOCS/ARCHITECTURE/8-ledger-state-store-and-monitoring/locks.md`
- `PROJECT_DOCS/ARCHITECTURE/11-package-map/dependency-rules.md`
- `PROJECT_DOCS/ARCHITECTURE/11-package-map/loading.md`

**What to do.**

1. Move the leaf: `git mv PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/refresh-and-format.md
   PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/preconditions-and-writes.md` (house rule
   `a-move-is-git-mv-a-deletion-git-rm.md`). Then replace the moved file's whole text with the
   fenced text of the
   [SPEC §8 Preconditions and writes](ACTIVE_DESIGN.md#spec-8-preconditions-and-writes) entry.
2. Apply each **As it stands → Becomes** pair to its target, word for word. That is 20 pairs. Match
   each passage across the target's line breaks.
3. **Links.** The fenced passages' relative links are already written relative to their targets,
   so apply them as written and rebase none. Plan-time check, run from
   `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/`:
   `command ls ../../10-metadata-format-version/the-load-every-fault-refused.md ../../10-metadata-format-version/one-version-read-and-written.md ../../3-compatibility-contract/stamped-documents.md writing-the-results.md ../verify.md ../write-batches/one-write-lock.md`
   lists all six.
4. **Plan-time state.** `just devpro-check-design-deltas-applied` →
   `pairs: 20, landed: 0, pending: 20, drifted: 0, conflicting: 0, problems: 0`. Every pair matches
   its target as it stands. A pair that reports `drifted` when the package starts is a stop.

**Done when:**

- `just check-links` passes. It covers the moved leaf's reachability and the three links that
  named `refresh-and-format.md`: `score/index.md:48`, `entry-point.md:89` and `outcomes.md:11`.
- `just devpro-check-design-deltas-applied` reports `landed: 20, pending: 0`.
- `git grep -n -i -e 'start rebuild' -e 'start refresh' -e 'refresh-and-format' -e holdWriting -- ':!ACTIVE_DESIGN.md' ':!ACTIVE_PLAN.md'`
  returns nothing.

**Checkpoint.** P4's closing commit is the plan's checkpoint. The session runs `just checkpoint`
before it, and the commit waits until that run passes.

## P5 Post-plan review

**Lifetime:** shipped. **Rating:** expert.

**Reviewers.**

- `devpro:go-coder` reviews the Go changes and their tests.
- `devpro:architect` reviews the structure (`holdKB`, `landValues`) and the project documents'
  claims about the code.
- `devpro:tech-writer` reviews `docs/maintaining.md`.
- `devpro:prompt-engineer` reviews the SPEC and ARCHITECTURE leaves that changed.

Each reviewer is given the project documents and `ACTIVE_DESIGN.md`, not this plan. Each writes an
independent review into `.devpro-temp/`. The session synthesizes the reviews into
`ACTIVE_PLAN_REVIEW.md`.

**No MCP-surface review** (CONVENTIONS `plan-execute-process/index.md`). The plan changes nothing
that MCP serves:

- No package edits the served help texts (`scoreLong`, `scoreCLINote` and the command's `Short`
  in `cmd/score.go`, and `runLaunchMCPNote` in `cmd/build.go`), a flag or a tool schema. Run
  `git grep -n -i -e refresh -e rebuild -- cmd/score.go cmd/build.go` and read each hit that
  falls inside one of those four. At plan time the hits are `cmd/score.go:243`, `:291`, `:296`,
  `:397`, `:398`, `:403` and `:413`: comments and code, none inside `scoreLong` (`:471`),
  `scoreCLINote` (`:534`), `Short` (`:539`) or `runLaunchMCPNote` (`cmd/build.go:257`). So no
  served help text names the start rebuild.
- The design's SPEC §11 Tools entry changes a contract document. SPEC §11 Resources states that
  contract documents are not served ("Nothing else is served").

If a hit falls inside one of those four strings in the landed tree, or the landed diff touches one,
the trigger holds after all, and the review adds the `architect` reading of
`just measure-mcp-surface`.

**Done when** `just check-links` passes, `ACTIVE_PLAN_REVIEW.md` is committed, and P5's row reads
`landed`. The review document states the findings, or that the reviewers found none.

## Post-plan burndown

### P6 Post-plan burndown: draft the items

Drafted from `ACTIVE_PLAN_REVIEW.md` once the post-plan review lands.
