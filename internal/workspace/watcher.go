package workspace

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dVoo/reqmd/internal/parser"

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

	for _, dir := range watchDirs(opts) {
		if addErr := watcher.Add(dir); addErr != nil {
			// A single unwatchable directory (permission, inotify limit) would
			// silently lose edits there, so degrade to polling everywhere.
			ready <- errWatcherUnavailable
			return
		}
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
			if event.Op&fsnotify.Create != 0 {
				if fi, statErr := os.Stat(name); statErr == nil && fi.IsDir() {
					// A new directory: watch it when it is a document, and force a
					// rescans either way so a directory that just gained a
					// schema.yaml is picked up.
					watchNewDir(watcher, name)
					rescan = true
				} else if filepath.Base(name) == "schema.yaml" {
					_ = watcher.Add(filepath.Dir(name))
					rescan = true
				}
			}
			if !isWatchedExtension(name) {
				continue
			}
			dirty[name] = struct{}{}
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
				continue
			}
			logf("watcher error: %v", err)
		}
	}
}

// watchNewDir adds a newly created directory tree to the watcher.
func watchNewDir(watcher *fsnotify.Watcher, dir string) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fs.SkipDir
		}
		if !d.IsDir() {
			return nil
		}
		_ = watcher.Add(path)
		return nil
	})
}

// watchDirs returns every directory that must be watched: the tree root, every
// document directory, and the results directories (including their manual
// result document dirs).
func watchDirs(opts WatchOptions) []string {
	dirs := []string{opts.Root}
	if docDirs, err := parser.DocDirs(opts.Root); err == nil {
		dirs = append(dirs, docDirs...)
	}
	for _, rp := range opts.ResultsPaths {
		info, err := os.Stat(rp)
		switch {
		case err != nil:
			dirs = append(dirs, filepath.Dir(rp))
		case info.IsDir():
			dirs = append(dirs, rp)
			if sub, err := parser.DocDirs(rp); err == nil {
				dirs = append(dirs, sub...)
			}
		default:
			dirs = append(dirs, filepath.Dir(rp))
		}
	}

	seen := make(map[string]bool, len(dirs))
	out := dirs[:0]
	for _, dir := range dirs {
		if dir == "" || seen[dir] {
			continue
		}
		seen[dir] = true
		out = append(out, dir)
	}
	return out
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
	for _, dir := range watchDirs(opts) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !isWatchedExtension(e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			out[filepath.Join(dir, e.Name())] = info.ModTime()
		}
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
func isIgnoredName(name string) bool {
	switch {
	case strings.HasPrefix(name, "."): // .#file.md (emacs lock), .file.md.swp
		return true
	case strings.HasSuffix(name, "~"): // backup
		return true
	case strings.HasSuffix(name, ".swp"), strings.HasSuffix(name, ".swo"):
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
