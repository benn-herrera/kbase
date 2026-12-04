# Post-plan review: a scoring run writes the KB only when it writes its results

Reviewers: `devpro:go-coder` (Go changes and tests), `devpro:architect` (structure, the project
documents' claims about the code), `devpro:tech-writer` (`docs/maintaining.md` and other guides),
`devpro:prompt-engineer` (the changed SPEC and ARCHITECTURE leaves). Scope: commits 4af5175, 066f12f,
5f2e113 and 3efc591. No MCP-surface review: no served help text changed.

The code matches the accepted design. No reviewer found a Critical defect. The findings below are
grouped by root cause; each names its location and the fix.

## R1 Documents misstate when and how often a scoring run writes the KB

A run writes `kb-root/` only in a batch that lands values, but that can happen more than once: a
`--resume` lands the stopped run's folded results (`internal/score/ledger.go:556`) and any re-priced
values (`internal/score/ledger.go:1220`) through `Resume`, called at `internal/score/invoke.go:181`
before the walk at `:193`, and then the item loop's own landing. A run whose values reach no batch
writes nothing and takes no write lock. These statements say otherwise or say it unclearly:

- `PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/scoring/the-verb.md`: "no rebuild precedes
  or follows the loop" omits the resume's landings; "none writes under `kb-root/`" (lines 5–6) reads
  as covering `score.Invoke`, whose landings do write.
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/write-batches/one-write-lock.md`: "only around writing
  its results … after the item loop" omits the resume's landings. SPEC change; the architect's
  proposed rewording is in `.devpro-temp/P5-review-architect.md`.
- `PROJECT_DOCS/SPEC/8-maintenance-subcommands/score/preconditions-and-writes.md`: "refuses before
  it" has no clear antecedent (write "before its locks"); its last clause restates
  `write-batches/writes-leave-nothing-stale.md` (cite it instead); "that write writes" reads badly.
- `docs/maintaining.md:127-129`: still says "A run refreshes the derived files once at its start,
  holding the KB write lock" and that the derived files are current whenever the run exits.
- `docs/maintaining.md:149`: "its one landing". Fix: around each landing of values, and not at all
  where none lands.
- `internal/score/run.go`, the `Write` and `Runner` comments: "nothing else rebuilds the derived
  views" is stated twice and is false read outside the scoring run; one line runs to 110 columns.
  State it once, on `Write`, scoped to the run, wrapped.

## R2 The new pre-lock refusal is not stated where readers look for it

A non-dry run now refuses, before its locks, a KB `index.Precheck` refuses: a `kb-root` that is not a
directory, or a `kb-root/CLAUDE.md` that exists and is not the redirect
(`internal/index/refresh.go:54-59`).

- `PROJECT_DOCS/SPEC/3-compatibility-contract/index.md` (table row) and
  `PROJECT_DOCS/SPEC/3-compatibility-contract/stamped-documents.md` (redirect sentence) list only
  write batches and `update-format` as refusing a non-redirect `CLAUDE.md`.
- `docs/maintaining.md` never mentions the refusal; it belongs beside the older-format refusal
  sentence at `:129-130`.

## R3 The kb-temp clearing rule has three homes and a weak failure message

- The rule "clear a killed writer's `kb-temp/` before writing, the writer's own after" is coded
  separately in `holdKB` (`cmd/update-format.go`), `landValues` (`internal/score/invoke.go`) and the
  build's `removeTemps` (`internal/build/store.go:141`). One helper in `internal/kbwrite` would hold it.
- Where the clear before a batch fails, `internal/score/invoke.go:374` records the raw OS error as
  each value's failure; it does not say the `kb-temp/` clear failed.
- No test reaches that failure branch, and none tells the clear before the batch from the one after.

## R4 Stale comments and listings outside the changed lines

- `internal/build/store.go:96-101`, `runningRefusal`: says an operation-lock holder waits out the
  KB's writers before writing its state directory; true of a build, no longer of a scoring run.
- `PROJECT_DOCS/ARCHITECTURE/6-kb-model-and-maintenance/sheet.md`: claims to list every caller of
  `index.Refresh` and omits the build's seed step, its validation gate and
  `internal/claimgraph/gate.go`.
- `internal/score/invoke_test.go`, `TestLandValuesFailsAGoneItemAndLandsTheRest`: its failure
  messages still say "refused"; it could assert `errItemGone`.

## R5 Coverage gap found during planning

- `landBatch`'s named-entry refusal path (`internal/score/invoke.go`, the branch that fails an entry
  the batch refuses by name and re-issues the rest) has no test reaching it, since the test formerly
  described as covering it fails its item before any batch.

## Optional

- `holdWrite` (`cmd/update-format.go`) has one caller and could fold into `holdKB`.
