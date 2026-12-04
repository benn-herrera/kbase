# A scoring run writes the KB only when it writes its results

Release: 0.11.3

The plan for [ACTIVE_DESIGN.md](ACTIVE_DESIGN.md). It lands the design's change in four packages,
then the post-plan review and its burndown.

## Kickoff

- **Order.** P1 → P2 → P3 → P4 → P5 → P6, each after the one before has landed. P1 and P2 change Go
  code in `cmd/` and `internal/score/` and share the build, so they run serially. P3 and P4 change
  documents only. They follow P2 so that they describe landed code, and they run serially so that
  P4's commit is the plan's checkpoint.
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
  `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` and `ACTIVE_PLAN_REVIEW.md`. That commit is P15's
  closing commit (Post-plan burndown, **P15's closing commit lands the plan**).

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

The items below are drafted from `ACTIVE_PLAN_REVIEW.md`, one per root-cause group and executor.
R1 and R2 each touch documents owned by more than one executor, so each is split by executor: the
project documents go to `devpro:prompt-engineer`, `docs/maintaining.md` to `devpro:tech-writer`
and Go to `devpro:go-coder`. R4 is split the same way.

Each item's title names its review group (R1–R5).

`just devpro-check-design-deltas-applied` reports `drifted`; no item runs it.

**Where the items differ from the review.**

- A landing whose values all fail before the batch still takes the write lock
  (`internal/score/invoke.go:331`, `release, err := write.LockKB(root)`, before the gate loop). Only
  a landing with no values takes none (`internal/score/ledger.go:497`, `if len(values) > 0 {`;
  `:1217`, `if len(moves) == 0 {`). No text below says a run without a batch takes no lock.
- `PROJECT_DOCS/SPEC/3-compatibility-contract/stamped-documents.md` is not edited. Its sentence
  already covers score: "A write refuses where `CLAUDE.md` exists and is not the redirect".
- `TestLandValuesFailsAGoneItemAndLandsTheRest` gains no `errItemGone` assertion, since
  `internal/score/invoke_test.go:674` and `:459` already pin it. P13 corrects its messages only.

**Order.**

- The Go items run serially: P9 → P12 → P13, each after the one before has landed. They share the
  build, and P12 and P13 both edit `internal/score/invoke_test.go`.
- P8 → P11 run serially, because both edit one paragraph of `docs/maintaining.md`.
- P7, P10 and P14 edit disjoint files. They may run beside each other and beside the two chains
  above, up to the concurrent-dispatch cap.
- **P15 runs last.** It is dispatched only once the rows of P7–P14 are `landed`.

**P15's closing commit lands the plan.** It is one commit. It carries P15's work and deletes the
four ACTIVE files. In order, the session:

1. runs `just checkpoint` (about 189 s) and goes on only once that run passes;
2. sets P15's row to `landed` through `edit-plan-ticket`, so the row is current in the tree up to
   the deletion;
3. removes `ACTIVE_DESIGN.md`, `ACTIVE_PLAN.md`, `ACTIVE_PLAN_STATUS.md` and
   `ACTIVE_PLAN_REVIEW.md` with `git rm -f` (house rule `a-move-is-git-mv-a-deletion-git-rm.md`);
4. commits P15's scope and those four paths, with a message that records that P15 landed and
   that the plan landed.

**Line numbers below are from f908a12.** Locate each site by its quoted text, and use a line
number only as a hint. The Kickoff's "Before the first edit" and "Who commits" bullets apply to
every item. Measured costs of the done-line targets: `just edit-gate` about 4 s, `just test`
about 140 s, `just test-integration` about 62 s, `just check-links` a few seconds.

### P6 Post-plan burndown: draft the items

The items are P7 to P15, below.

### P7 Correct the ARCHITECTURE and SPEC statements of when a scoring run writes the KB (R1)

**Lifetime:** persistent. **Rating:** mechanical. **Executor:** `devpro:prompt-engineer`.

**Scope:**

- `PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/scoring/the-verb.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/write-batches/one-write-lock.md`
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/preconditions-and-writes.md`

Apply each pair word for word. Match each passage across its target's line breaks. Leave the
target's existing line layout alone, apart from the replaced text.

1. `the-verb.md`, lines 5–6.

   As it stands:

   ```text
   `cmd/score.go` keeps the role, the `Ask`, the locks and the resume call, in this order; none writes under `kb-root/`:
   ```

   Becomes:

   ```text
   `cmd/score.go` keeps the role, the `Ask`, the locks and the resume call, in this order. Nothing before `score.Invoke` writes under `kb-root/`, and within it only its landings do ([Writing the results](writing-the-results.md)):
   ```

2. `the-verb.md`, lines 25–26.

   As it stands:

   ```text
   The batch that writes the results rebuilds the derived views, so no rebuild precedes or follows the loop.
   ```

   Becomes:

   ```text
   Each landing's batch rebuilds the derived views, and nothing else in the run does: on `--resume`, the landings of the stopped invocation's results and of the values the re-price moves ([The re-price](the-re-price.md)), before the loop, and the loop's own landing, after it.
   ```

3. `one-write-lock.md`, line 3.

   As it stands:

   ```text
   `score` takes it only around writing its results — every value the run produced, after the item loop — never across the run ([§8](../score/writing-the-results.md)).
   ```

   Becomes:

   ```text
   `score` takes it only while it writes values — after the item loop, the values the loop produced, and on `--resume`, before it, the values a stopped invocation answered and those a changed table moves — never across the run ([§8](../score/writing-the-results.md)).
   ```

4. `preconditions-and-writes.md`, line 3. Make two replacements:
   - `A KB in an older format is refused before it too` becomes
     `A KB in an older format is refused before the locks too`.
   - `Every run but a dry run also refuses before it a KB` becomes
     `Every run but a dry run also refuses before its locks a KB`.

5. `preconditions-and-writes.md`, line 5, the first sentence.

   As it stands:

   ```text
   A run writes nothing under `kb-root/` before the write of its results ([Writing the results](writing-the-results.md)), and that write writes only where at least one value reaches its batch.
   ```

   Becomes:

   ```text
   A run writes under `kb-root/` only when it writes values ([Writing the results](writing-the-results.md), [One write lock](../write-batches/one-write-lock.md)), and only where at least one value reaches the batch.
   ```

6. `preconditions-and-writes.md`, line 5, the last sentence's end.

   As it stands:

   ```text
   is reported by `verify` (`register-freshness`, [§8](../verify.md)); every derived view is rebuilt by the next write batch, a later run's write of its results included.
   ```

   Becomes:

   ```text
   is reported by `verify` (`register-freshness`, [§8](../verify.md)) and rebuilt by the next write batch ([§8](../write-batches/writes-leave-nothing-stale.md)).
   ```

**Done when:**

- `just check-links` passes.
- This search returns nothing:

  ```
  git grep -n -e 'no rebuild precedes' -e 'none writes under' -e 'after the item loop — never' -e 'that write writes' -e 'refused before it too' -- PROJECT_DOCS
  ```

### P8 Correct the maintainer's guide on when a scoring run writes the KB (R1)

**Lifetime:** shipped. **Rating:** mechanical. **Executor:** `devpro:tech-writer`.

**Scope:** `docs/maintaining.md`.

1. Lines 121–122.

   As it stands:

   ```text
   — an item and the reason its ledger line recorded, or a refresh's own error —
   ```

   Becomes:

   ```text
   — an item and the reason its ledger line recorded —
   ```

   The run reaches no refresh now: `git grep -n -i refresh -- cmd/score.go 'internal/score/*.go' ':!*_test.go'`
   returns nothing. SPEC `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/the-closing-record.md`
   gives `failures` one item for each item the ledger records `failed`.

2. Lines 127–129.

   As it stands:

   ```text
   A run refreshes the derived files once at its start, holding the KB write lock; the derivation follows the landing, so the derived files are current whenever the run exits.
   ```

   Becomes:

   ```text
   A run writes the KB only where values land. Each landing is one write batch, which rebuilds the derived files. A run that lands nothing leaves the KB as it found it, a stale summary page included, which `kbase verify` reports.
   ```

3. Line 149, in the **Locks.** paragraph.

   As it stands:

   ```text
   `kbase score` takes the write lock only around its one landing, never across the run.
   ```

   Becomes:

   ```text
   `kbase score` takes the write lock only around each landing of values, never across the run. On `--resume`, it lands the stopped run's results and any re-priced values before the walk, then the walk's own.
   ```

Rewrap each changed paragraph to 100 columns. No other sentence changes.

**Done when** this search returns nothing:

```
git grep -n -e "refresh's own error" -e 'once at its start' -e 'its one landing' -- docs/maintaining.md
```

### P9 State the scoring run's one rebuild once, scoped to the run (R1)

**Lifetime:** shipped. **Rating:** mechanical. **Executor:** `devpro:go-coder`.

**Scope:** `internal/score/run.go`. Comments only.

1. The `Write` comment (`:76-81`). Its fourth line runs to 110 columns.
   `awk 'length>100{print FNR}' internal/score/run.go` lists `65`, `79`, `244`, `277`, `405`, `445`
   and `449`; only `79` is in scope. Replace the whole comment with:

   ```go
   // Write lands a wave's values in one landing, and returns one error per
   // value, in the order given: nil where it landed, and otherwise why it did not,
   // that item then recorded failed and the run going on. Within a run, the batch
   // a landing issues is the only rebuild of the derived views. A resume folds a
   // stopped invocation's results and re-prices through this same seam, so every
   // value reaches the KB by the path a landing takes.
   ```

2. The `Runner` comment (`:119-122`). Its last two lines read
   `// its own — the ledger writes the run's record, and the write seam its values` /
   `// in a batch that rebuilds the derived views; nothing else rebuilds them.`. Replace those two
   lines with:

   ```go
   // its own — the ledger writes the run's record, and the write seam its values.
   ```

**Done when** `just edit-gate` passes and this search returns nothing:

```
git grep -n 'nothing else rebuilds them' -- internal/score/run.go
```

### P10 List the scoring run's pre-lock refusal in the compatibility table (R2)

**Lifetime:** persistent. **Rating:** mechanical. **Executor:** `devpro:prompt-engineer`.

**Scope:** `PROJECT_DOCS/SPEC/3-compatibility-contract/index.md`.

In the table row for `` `kb-root/CLAUDE.md` exactly `@AGENTS.md` `` (line 17), replace the second
cell.

As it stands:

```text
The precheck of a write batch's rebuild of the derived views and of `update-format` (`check: agents-redirect`, [Stamped documents](stamped-documents.md))
```

Becomes:

```text
The precheck of a write batch's rebuild of the derived views, of `update-format`, and of a scoring run that is not a dry run, before its locks (`check: agents-redirect`, [Stamped documents](stamped-documents.md))
```

The fact behind it: `cmd/score.go` calls
`refusalOrFailure(fields, index.Precheck(src))` under `if !opts.DryRun {`. Check with
`git grep -n 'index.Precheck(src)' -- cmd/score.go`.

**Done when** `just check-links` passes and this search returns nothing:

```
git grep -n 'and of `update-format` (`check' -- PROJECT_DOCS/SPEC/3-compatibility-contract/index.md
```

### P11 State the scoring run's pre-lock refusal in the maintainer's guide (R2)

**Lifetime:** shipped. **Rating:** mechanical. **Executor:** `devpro:tech-writer`.
**Precondition:** P8 has landed, since both edit the same paragraph.

**Scope:** `docs/maintaining.md`.

Directly after the sentence that ends `` A KB in an older format is refused, dry run or not
(`check: index`, remedy `kbase update-format`). `` (lines 129–130 at f908a12), add this sentence:

```text
A run that is not a dry run is also refused, before it takes its locks, where `kb-root/CLAUDE.md` exists and is not the one line `@AGENTS.md` (`check: agents-redirect`).
```

Rewrap the paragraph to 100 columns. No other sentence changes.

**Done when** this search returns exactly one line, the added sentence's:

```
git grep -n 'agents-redirect' -- docs/maintaining.md
```

### P12 One home for the kb-temp clearing of a write-lock holder (R3)

**Lifetime:** shipped. **Rating:** expert. **Executor:** `devpro:go-coder`.
**Precondition:** P9 has landed (the shared build).

**Scope:** `internal/write/lock.go`, `cmd/update-format.go`, `internal/score/invoke.go` and
`internal/score/invoke_test.go`. A needed change outside this list is a stop.

**The rule, coded twice today.** It has two parts. A holder of the KB write lock removes the
`kb-temp/` a killed writer left before it writes, and fails where it cannot. It removes its own
`kb-temp/` before it lets the lock go, and logs a failure at Warn. Both of these sites code it:

- `holdKB` (`cmd/update-format.go:91`, `if err := kbwrite.RemoveTemps(root); err != nil {`, and
  `:97-98`, warning `"kb-temp outlived the write; the next writer removes it"`).
- `landValues` (`internal/score/invoke.go:374` and `:381-382`, warning
  `"kb-temp outlived the landing; the next writer removes it"`).

`git grep -l 'kbwrite.RemoveTemps' -- '*.go' ':!*_test.go'` returns those two files and
`internal/build/store.go`.

**The build's site stays.** `removeTemps` (`internal/build/store.go:138-142`) takes the KB write
lock itself around each removal. A build's own writes take no KB write lock (ARCHITECTURE §8
Locks, `PROJECT_DOCS/ARCHITECTURE/8-ledger-state-store-and-monitoring/locks.md`, "A build's own
writes, its rebuilds of the derived views included, take no KB write lock"). So a build holds no
lock across its writes to pass to the helper.

**What changes.**

1. **The helper.** In `internal/write/lock.go`, beside `LockKB`, add
   `func ClearTemps(kbRoot string, lg log.Logger) (done func(), err error)`. The caller holds the
   KB write lock.
   - It removes the leftover through `kbwrite.RemoveTemps`. Where that fails, it returns an error
     that wraps the removal's error and says that the `kb-temp` a killed writer left could not be
     removed. This is the review's weak-message fix: today the raw OS error reaches each value's
     failure.
   - `done` removes the writer's own `kb-temp`, and logs a failure once, at Warn:
     `"kb-temp outlived the write; the next writer removes it"`, with `kb-root` and `error`.
   - `internal/write` imports neither `kbase/internal/kbwrite` nor `kbase/internal/log` in
     `lock.go` today. `internal/write/ops.go` imports `log`. `kbwrite` imports no kbase package but
     `atomicfile`, `kb` and `result` (ARCHITECTURE `11-package-map/dependency-rules.md`), so the new
     import makes no cycle.
2. **`holdKB`.** Replace its two `RemoveTemps` blocks with `write.ClearTemps`. Where the clear fails,
   release the lock and return the error, as today. The returned release calls `done`, then
   unlocks. Keep its doc comment true.
3. **`landValues`.** Replace its two `RemoveTemps` blocks with `write.ClearTemps`. Where the clear
   fails, fail every batched value with the returned error and issue no batch, as today. Call
   `done` after `landBatch`, with the lock still held. The function's doc comment stays true.
4. Drop the `kbwrite` import from each file that no longer uses it.

**Tests that pin the behaviour.** They stand unchanged and must pass:

- `TestLandValuesClearsAKilledWritersTemps` and `TestLandValuesThatIssueNoBatchLeaveTheTemps`
  (`internal/score/invoke_test.go:638`, `:664`)
- `TestAWriteClearsKBTemp` (`cmd/write_commit_test.go:147`), `holdKB`'s clearing
- `TestScoreThatLandsNothingLeavesTheKBAsItFoundIt` (`cmd/score_test.go:427`)

**New test**, in `internal/score/invoke_test.go`, beside the `TestLandValues…` tests.

- **The setup.** An `invokeKB`, with `invokeValues()` judged through `judgedNow`. Inside
  `kb-root/.index/kb-temp/` (`kb.TempDir`), stand a subdirectory that holds a file and has its
  write permission removed, so that `kbwrite.RemoveTemps` fails. `kb-temp/` itself stays
  writable, so a batch could still make its temporaries there. Restore the mode in `t.Cleanup`.
  Where `os.Geteuid() == 0`, call `t.Skip`, since root ignores the mode.
- **The call.** `landValues(openOnDisk, root, values, log.Discard())`.
- **The assertions.** Every value fails, each error satisfying `errors.Is(err, fs.ErrPermission)`.
  The bytes of `kb.GraphNodesFile` and `kb.GraphEdgesFile` are unchanged.
- **What it protects:** a stated invariant no test exercises. The invariant is ARCHITECTURE §2 I13
  ("by a scoring run's landing only where it issues a batch, before the batch (the leftover of a
  killed run)") and `landValues`' comment ("failing every batched value where it cannot"). No test
  reaches the failure branch. `git grep -n 'Chmod' -- internal/score/invoke_test.go` returns one
  test, `TestInvokeFailsAnItemItCannotLand` (`:1039`). It makes `.index/` unwritable with no
  leftover standing, so the clear succeeds and the batch is what fails. A landing that went ahead
  after a failed clear would change the records, so the new test tells the clear before the batch
  from the one after.

**Done when** `just edit-gate`, `just test` and then `just test-integration` pass. In addition,
`git grep -n 'kbwrite.RemoveTemps' -- cmd/update-format.go internal/score/invoke.go` must return
nothing.

### P13 Correct the comments that still describe the start rebuild (R4)

**Lifetime:** shipped. **Rating:** mechanical. **Executor:** `devpro:go-coder`.
**Precondition:** P12 has landed (shared build, shared test file).

**Scope:** `internal/build/store.go` and `internal/score/invoke_test.go`. Comments and test
failure messages only.

1. `internal/build/store.go:98-99`, in `runningRefusal`'s comment.

   As it stands:

   ```text
   A holder that has not written it has not yet waited out the KB's writers, so a writer may go ahead.
   ```

   Becomes:

   ```text
   A build that has not written it has not yet waited out the KB's writers, and a scoring run writes the KB only under the KB write lock, so a writer may go ahead.
   ```

   Rewrap the comment to 79 columns, the width of the file's comments.
2. `internal/score/invoke_test.go`, `TestLandValuesFailsAGoneItemAndLandsTheRest`:
   - `:567`: `"errors %v, want one per value and the refused one failed"` becomes
     `"errors %v, want one per value and the gone one failed"`.
   - `:571`: `"value %d failed (%v), want it landed beside the refused one"` becomes
     `"value %d failed (%v), want it landed beside the gone one"`.

**Done when** `just edit-gate` passes and this search returns nothing:

```
git grep -n -e 'the refused one' -e 'A holder that has not written' -- internal/score/invoke_test.go internal/build/store.go
```

### P14 Stop listing the callers of `index.Refresh` in the sheet leaf (R4)

**Lifetime:** persistent. **Rating:** mechanical. **Executor:** `devpro:prompt-engineer`.

**Scope:** `PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/sheet.md`.

The list claims to name every caller of `index.Refresh` but misses three of them:

- the build's seed step, `internal/build/seed.go:57`, `written, err := w.refresh(src)`;
- the build's validation gate, `internal/build/rows.go:365`, the same call, under `"p3a.gate"`;
- the claim-graph gate, `internal/claimgraph/gate.go:15`, `written, err := index.Refresh(src, lg)`.

`init` calls `index.RefreshReporting` (`cmd/init.go:163`), which `index.Refresh` wraps
(`internal/index/refresh.go:77`). Name the functions, not their callers.

Lines 35–36.

As it stands:

```text
Every rebuild of the derived views (`index.UpdateFormat`, every caller of `index.Refresh`: `init`, the build's `phase-3a`; and a write batch's `index.PlanDerivation`) reaches the
```

Becomes:

```text
Every rebuild of the derived views (`index.UpdateFormat`; `index.RefreshReporting`, and `index.Refresh`, which wraps it, whoever calls them; and a write batch's `index.PlanDerivation`) reaches the
```

**Done when** `just check-links` passes and this search returns nothing:

```
git grep -n 'every caller of' -- PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/sheet.md
```

### P15 Test the landing's re-issue after a refusal naming its entry (R5)

**Lifetime:** persistent. **Rating:** expert. **Executor:** `devpro:go-coder`.
**Precondition:** the rows of P7–P14 are `landed`. This item's closing commit lands
the plan (Order, above).

**Scope:** `internal/score/invoke_test.go`. Nothing else. A change to non-test code is a stop.

**The gap.** `landBatch` (`internal/score/invoke.go`) has a `result.Refused` branch. Where the
refusal names entries, that branch fails those values with `valueError(details)` and issues the
rest again. No test reaches it:

- `git grep -n 'refusedEntries\|valueError' -- '*_test.go'` returns nothing.
- The one refusal test, `TestLandValuesReissuesEachValueARefusalNamingNoEntryCovers`, reaches the
  branch for a refusal that names no entry.

**New test**, beside it.

- **The setup.**
  - The reopened KB is an unchanged `invokeKB`, passed as `open` in the way that test passes
    `reopened`.
  - The written KB, `root`, is another `invokeKB` with the `supports` edge `clm-aaaaaa → clm-bbbbbb`
    removed from its edges file. It is rewritten with `kb.EncodeEdges` in the way `unloadableKB`
    rewrites it. That leaves the KB loadable, and its `edit-edge` entry names an edge that the
    records lack.
  - The values are `invokeValues()`, judged against the reopened KB.
- **The assertions.**
  - The two claim values land, with rigor 0.85 and 0.7 read through `rigorAt`.
  - The edge value fails with a non-nil error.
  - The written KB's edges file still lacks the edge.
- **What it protects:** a stated invariant no test exercises. SPEC
  `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/writing-the-results.md` states it: "An entry
  the batch refuses is that item's `failed`, and the run repeats the batch without it".
- **Where the batch refuses naming no entry** for this setup, stop and report the refusal it
  returns. Do not choose another setup. Write ops assign an entry index to an op's refusal
  (`internal/write/records.go:253`, `items[i].Entry = index`), so a refusal that names no entry
  here is a finding.

**Done when** `just edit-gate` and `just test` pass. The session then runs `just checkpoint`
before the closing commit, as **P15's closing commit lands the plan** (above) states.
