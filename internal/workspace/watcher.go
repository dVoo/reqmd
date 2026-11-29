package workspace

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// PollInterval is the fallback scan interval used when the platform watcher is
// unavailable (inotify limits, unsupported filesystems).
const PollInterval = 2 * time.Second

// WatchOptions configures a filesystem watch.
type WatchOptions struct {
	Root         string
	ResultsPaths []string
	// Debounce is how long edits are collected before one batch is delivered.
	Debounce time.Duration
	// Logf receives non-fatal diagnostics (watcher errors, fallback notices).
	Logf func(string, ...any)
}

// errWatcherUnavailable reports that fsnotify could not be used.
var errWatcherUnavailable = errors.New("fsnotify unavailable")

// Watch observes the spec tree and the verification-results directories and
// delivers debounced batches of changed paths until ctx is done. The channel
// is closed on return.
//
// The paths are hints, not facts: the consumer stats and hashes each one, so
// an atomic editor save (write temp, rename over the target), a deletion, a
// duplicate event and a plain touch all resolve to the right minimal work.
func Watch(ctx context.Context, opts WatchOptions) (<-chan ChangeSet, error) {
	logf := opts.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	out := make(chan ChangeSet, 1)

	// ready reports the outcome of installing the platform watcher. Waiting for
	// it (instead of a short timer) matters: installing one watch per document
	// directory takes longer than a couple of milliseconds on a large tree, and
	// an inotify limit hit during that install must fall back to polling rather
	// than leave the caller with a channel nobody will ever feed.
	ready := make(chan error, 1)
	go func() { watchFsnotify(ctx, opts, out, logf, ready) }()

	select {
	case err := <-ready:
		if err == nil {
			return out, nil
		}
		if errors.Is(err, errWatcherUnavailable) {
			logf("fsnotify unavailable, falling back to polling (every %v)", PollInterval)
			go watchPolling(ctx, opts, out, logf)
			return out, nil
		}
		return nil, err
	case <-ctx.Done():
		return out, nil
	case <-time.After(watcherInstallTimeout):
		// A very large tree: assume the install is still progressing. The
		// watcher reports its own failures from here on.
		return out, nil
	}
}

// watcherInstallTimeout bounds how long Watch waits for the platform watcher to
// be installed before handing the channel back.
const watcherInstallTimeout = 30 * time.Second

// watchFsnotify is the event-driven implementation.
func watchFsnotify(ctx context.Context, opts WatchOptions, out chan<- ChangeSet, logf func(string, ...any), ready chan<- error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		ready <- errWatcherUnavailable
		return
	}
	defer func() { _ = watcher.Close() }()

	// watchedDirs is every directory this watcher holds a watch on, so a
	// renamed or removed document directory is recognised as such: inotify
	// keeps reporting the pre-rename path, and document membership can only be
	// settled by a rescan.
	watchedDirs := make(map[string]struct{})
	roots := watchRoots(opts)

	if err := syncWatches(watcher, roots, watchedDirs); err != nil {
		// A single unwatchable directory (permission, inotify limit) would
		// silently lose edits there, so degrade to polling everywhere.
		ready <- errWatcherUnavailable
		return
	}
	ready <- nil

	dirty := make(map[string]struct{})
	var rescan bool
	var timer *time.Timer
	var timerC <-chan time.Time

	flush := func() bool {
		if len(dirty) == 0 && !rescan {
			return true
		}
		if rescan {
			// Re-align the watches with the tree before the consumer re-reads
			// it. A directory that moved or vanished leaves a watch behind: a
			// move keeps reporting the pre-rename path, inotify drops the watch
			// on the moved inode, and a rename event for the old name arrives
			// after the new one. Handing the tree to the consumer while the
			// watches still point at the old layout would lose every edit made
			// in the meantime.
			if err := syncWatches(watcher, roots, watchedDirs); err != nil {
				logf("re-watching %s: %v", opts.Root, err)
			}
		}
		paths := make([]string, 0, len(dirty))
		for p := range dirty {
			paths = append(paths, p)
		}
		cs := ChangeSet{Paths: paths, FullRescan: rescan}
		select {
		case out <- cs:
			dirty = make(map[string]struct{})
			rescan = false
			return true
		case <-ctx.Done():
			return false
		}
	}

	// arm (re)starts the debounce timer. A pending rescan is debounced exactly
	// like a file edit: a directory event delivers no file path of its own, so
	// without the timer the rescan would wait for an unrelated file event, or
	// never run at all.
	arm := func() {
		if timer == nil {
			timer = time.NewTimer(opts.Debounce)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(opts.Debounce)
		}
		timerC = timer.C
	}

	for {
		select {
		case <-ctx.Done():
			return

		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Chmod == event.Op && event.Op&^fsnotify.Chmod == 0 {
				continue // metadata-only event
			}
			if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			name := event.Name
			if isIgnoredName(filepath.Base(name)) {
				continue
			}
			switch {
			case event.Op&fsnotify.Create != 0 && isDir(name):
				// A new directory: watch its tree, and rescan so a directory that
				// brought its own schema.yaml becomes a document.
				if watchErr := watchTree(watcher, name, watchedDirs); watchErr != nil {
					logf("watching %s: %v", name, watchErr)
				}
				rescan = true
			case event.Op&fsnotify.Create != 0 && filepath.Base(name) == "schema.yaml":
				// A schema.yaml that appears in a directory the tree already had:
				// it turns that directory into a document.
				rescan = true
			case event.Op&(fsnotify.Rename|fsnotify.Remove) != 0:
				// A directory that was renamed or removed leaves its old path in
				// the document list; the watcher follows the inode, so the paths it
				// reports from now on no longer exist.
				if _, watched := watchedDirs[name]; watched {
					rescan = true
				}
			}
			if isWatchedExtension(name) {
				dirty[name] = struct{}{}
			}
			if len(dirty) == 0 && !rescan {
				continue
			}
			arm()

		case <-timerC:
			timerC = nil
			if !flush() {
				return
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			if errors.Is(err, fsnotify.ErrEventOverflow) {
				// Events were dropped: no edit may be missed, so re-read
				// everything rather than guess which paths changed.
				rescan = true
				dirty[opts.Root] = struct{}{}
				arm()
				continue
			}
			logf("watcher error: %v", err)
		}
	}
}

// watchTree adds dir and every directory below it to the watcher. fsnotify is
// per directory, not recursive, and the tree keeps directories that are not
// documents yet: a schema.yaml written into one of them turns it into a
// document, and no watch on that directory would mean no event at all.
//
// Hidden directories are skipped: a check never reads a document out of VCS or
// tool metadata, and watching a .git tree costs thousands of watches.
func watchTree(watcher *fsnotify.Watcher, dir string, watched map[string]struct{}) error {
	return walkTree(dir, func(path string, d fs.DirEntry) error {
		if !d.IsDir() {
			return nil
		}
		if err := watcher.Add(path); err != nil {
			return err
		}
		watched[path] = struct{}{}
		return nil
	})
}

// syncWatches makes the installed watches match the tree on disk: every
// directory below the watched roots is watched, and the watch on a directory
// that no longer exists is dropped. It runs at startup and again before every
// rescan is delivered, because a rescan is exactly the moment the tree's shape
// changed.
func syncWatches(watcher *fsnotify.Watcher, roots []string, watched map[string]struct{}) error {
	for _, root := range roots {
		if err := watchTree(watcher, root, watched); err != nil {
			return err
		}
	}
	for dir := range watched {
		if _, err := os.Stat(dir); err != nil {
			_ = watcher.Remove(dir)
			delete(watched, dir)
		}
	}
	return nil
}

// walkTree walks one watched tree, calling fn for every directory and file that
// can affect a check. A directory that cannot be read is skipped: a single
// permission problem must not make the whole tree unwatchable.
func walkTree(root string, fn func(path string, d fs.DirEntry) error) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			return fs.SkipDir
		}
		if d.IsDir() && path != root && strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir
		}
		return fn(path, d)
	})
}

// watchRoots returns the roots whose directory trees are watched: the spec tree
// and each results path (the directory itself, or the one holding a single
// results file).
func watchRoots(opts WatchOptions) []string {
	roots := []string{opts.Root}
	for _, rp := range opts.ResultsPaths {
		rp = filepath.Clean(rp)
		if info, err := os.Stat(rp); err == nil && info.IsDir() {
			roots = append(roots, rp)
			continue
		}
		roots = append(roots, filepath.Dir(rp))
	}

	seen := make(map[string]bool, len(roots))
	out := roots[:0]
	for _, dir := range roots {
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		out = append(out, dir)
	}
	return out
}

// isDir reports whether path exists and is a directory.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// watchPolling is the fallback implementation: it compares modification times
// and reports the exact paths that changed instead of forcing a full rebuild.
func watchPolling(ctx context.Context, opts WatchOptions, out chan<- ChangeSet, logf func(string, ...any)) {
	state := snapshotMtimes(opts)
	ticker := time.NewTicker(PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next := snapshotMtimes(opts)
			var changed []string
			gone := false
			for path, mtime := range next {
				if prev, ok := state[path]; !ok || !mtime.Equal(prev) {
					changed = append(changed, path)
				}
			}
			for path := range state {
				if _, ok := next[path]; !ok {
					changed = append(changed, path)
					gone = true
				}
			}
			state = next
			if len(changed) == 0 {
				continue
			}
			cs := ChangeSet{Paths: changed, FullRescan: gone}
			select {
			case out <- cs:
			case <-ctx.Done():
				return
			}
			logf("polling: %d path(s) changed", len(changed))
		}
	}
}

// snapshotMtimes records the modification time of every watched file.
func snapshotMtimes(opts WatchOptions) map[string]time.Time {
	out := make(map[string]time.Time)
	for _, root := range watchRoots(opts) {
		_ = walkTree(root, func(path string, d fs.DirEntry) error {
			if d.IsDir() || !isWatchedExtension(d.Name()) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			out[path] = info.ModTime()
			return nil
		})
	}
	return out
}

// isWatchedExtension reports whether a file name can affect a check: Markdown
// and schema files in the spec tree, JSON/Markdown in a results tree (CTRF
// reports and manual result documents).
func isWatchedExtension(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".yaml", ".yml", ".json":
		return true
	}
	return false
}

// isIgnoredName reports editor scratch and backup files that must never
// trigger a re-check: atomic saves write a temp file and rename it over the
// target, so the temp name appears in the same event batch as the real file.
//
// A leading dot is not one of them: `.hidden.md` is a spec file like any other
// for `check`, `ls` and `export`, so the resident session must watch it too.
func isIgnoredName(name string) bool {
	switch {
	case strings.HasPrefix(name, ".#"): // emacs lock file
		return true
	case strings.HasSuffix(name, "~"): // backup
		return true
	case strings.HasSuffix(name, ".swp"), strings.HasSuffix(name, ".swo"): // vim swap, `.file.md.swp` included
		return true
	case strings.HasSuffix(name, ".tmp"), strings.HasSuffix(name, ".temp"):
		return true
	case strings.HasSuffix(name, ".goutputstream"): // gio/GNOME atomic save
		return true
	case name == "4913": // vim's write-probe file
		return true
	}
	return false
}
