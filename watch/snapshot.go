// Package watch provides a polling directory scanner with a per-path
// debouncer that collapses bursts of filesystem activity into batches.
package watch

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Op names the kind of change observed for one path.
type Op string

const (
	OpCreate Op = "create"
	OpWrite  Op = "write"
	OpRemove Op = "remove"
)

// Event is a single observed change; Path is relative to the watched root.
type Event struct {
	Path string `json:"path"`
	Op   Op     `json:"op"`
}

// Entry is the fingerprint kept for every regular file in a snapshot.
type Entry struct {
	Size    int64
	ModTime time.Time
	Mode    fs.FileMode
}

// Snapshot maps root-relative slash paths to their fingerprints.
type Snapshot map[string]Entry

// Take walks root and fingerprints every regular file. Entries that vanish
// mid-walk are skipped instead of failing the whole scan.
func Take(root string) (Snapshot, error) {
	snap := make(Snapshot)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		snap[filepath.ToSlash(rel)] = Entry{Size: info.Size(), ModTime: info.ModTime(), Mode: info.Mode()}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return snap, nil
}

// Diff returns the events that turn prev into next, sorted by path.
func Diff(prev, next Snapshot) []Event {
	events := make([]Event, 0, len(next))
	for path, cur := range next {
		old, seen := prev[path]
		switch {
		case !seen:
			events = append(events, Event{Path: path, Op: OpCreate})
		case old.Size != cur.Size || old.Mode != cur.Mode || !old.ModTime.Equal(cur.ModTime):
			events = append(events, Event{Path: path, Op: OpWrite})
		}
	}
	for path := range prev {
		if _, seen := next[path]; !seen {
			events = append(events, Event{Path: path, Op: OpRemove})
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Path < events[j].Path })
	return events
}
