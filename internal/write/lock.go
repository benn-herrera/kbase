package write

import (
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"kbase/internal/filelock"
	"kbase/internal/kb"
	"kbase/internal/kbwrite"
	"kbase/internal/log"
	"kbase/internal/result"
)

// LockWait bounds the wait for another writer — its read, its derivation and
// its write — so a stopped peer turns a write, or a
// starting build, into a retry rather than a hang.
const LockWait = 30 * time.Second

// LockKB takes the write lock of the KB at kbRoot: the exclusive lock on the
// directory kb-root/ sits in, which exists before kb-root/ does and leaves
// nothing to clean up. A holder that keeps it past the wait is
// filelock.ErrHeld.
func LockKB(kbRoot string) (release func(), err error) {
	l, err := filelock.Acquire(filepath.Dir(kbRoot), LockWait)
	if err != nil {
		return nil, err
	}
	return l.Release, nil
}

// ClearTemps removes the kb-temp a killed writer left under kbRoot, failing
// where it cannot; done removes the one the holder's own writes made, logging a
// removal it cannot make to lg, since the next writer's ClearTemps makes it.
// The caller holds the KB write lock, and calls done before it lets it go.
func ClearTemps(kbRoot string, lg log.Logger) (done func(), err error) {
	if err := kbwrite.RemoveTemps(kbRoot); err != nil {
		return nil, fmt.Errorf("the kb-temp a killed writer left could not be removed: %w", err)
	}
	return func() {
		if err := kbwrite.RemoveTemps(kbRoot); err != nil {
			lg.Warn("kb-temp outlived the write; the next writer removes it", "kb-root", kbRoot, "error", err)
		}
	}, nil
}

// HeldLockItem is the item a writer answers with where err is LockKB's
// filelock.ErrHeld for the KB at kbRoot, remedy the writer's own; held is false
// for any other err, nil included.
func HeldLockItem(err error, kbRoot, remedy string) (item result.Item, held bool) {
	if !errors.Is(err, filelock.ErrHeld) {
		return result.Item{}, false
	}
	return result.Item{Check: kb.CheckLock, Path: filepath.Dir(kbRoot), Remedy: remedy,
		Detail: "another write op or update-format held the KB's write lock past the wait; nothing was written"}, true
}

// RetryRemedy is the remedy of op turned away by a concurrent writer.
func RetryRemedy(op string) string {
	return "re-run kbase " + op + " with these values unchanged — never re-author values that were already right"
}
