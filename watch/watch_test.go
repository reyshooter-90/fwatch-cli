package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func opsByPath(events []Event) map[string]Op {
	out := make(map[string]Op, len(events))
	for _, ev := range events {
		out[ev.Path] = ev.Op
	}
	return out
}

func TestDiffTracksLifecycle(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "app.db"), "one")
	first, err := Take(dir)
	if err != nil {
		t.Fatalf("take: %v", err)
	}
	writeFile(t, filepath.Join(dir, "app.db"), "one plus more")
	writeFile(t, filepath.Join(dir, "index.db"), "fresh")
	second, err := Take(dir)
	if err != nil {
		t.Fatalf("take: %v", err)
	}
	got := opsByPath(Diff(first, second))
	if got["app.db"] != OpWrite {
		t.Errorf("app.db op = %q, want %q", got["app.db"], OpWrite)
	}
	if got["index.db"] != OpCreate {
		t.Errorf("index.db op = %q, want %q", got["index.db"], OpCreate)
	}
	if err := os.Remove(filepath.Join(dir, "index.db")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	third, err := Take(dir)
	if err != nil {
		t.Fatalf("take: %v", err)
	}
	if got := opsByPath(Diff(second, third)); got["index.db"] != OpRemove {
		t.Errorf("index.db op = %q, want %q", got["index.db"], OpRemove)
	}
}

func TestTakeSkipsDirectories(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "nested", "deeper"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeFile(t, filepath.Join(dir, "nested", "deeper", "leaf.db"), "x")
	snap, err := Take(dir)
	if err != nil {
		t.Fatalf("take: %v", err)
	}
	if len(snap) != 1 {
		t.Fatalf("snapshot size = %d, want 1", len(snap))
	}
	if _, ok := snap["nested/deeper/leaf.db"]; !ok {
		t.Errorf("missing slash-separated key, got %v", snap)
	}
}

func TestDebouncerWaitsForQuietWindow(t *testing.T) {
	var batches [][]Event
	db := NewDebouncer(50*time.Millisecond, func(evs []Event) { batches = append(batches, evs) })
	clock := time.Unix(1_700_000_000, 0)
	db.now = func() time.Time { return clock }
	db.Add([]Event{{Path: "src/a.go", Op: OpCreate}})
	db.Add([]Event{{Path: "src/a.go", Op: OpWrite}, {Path: "src/b.go", Op: OpWrite}})
	clock = clock.Add(10 * time.Millisecond)
	if db.Tick() {
		t.Fatal("batch released before the quiet window elapsed")
	}
	clock = clock.Add(100 * time.Millisecond)
	if !db.Tick() {
		t.Fatal("batch was not released after the quiet window")
	}
	if len(batches) != 1 {
		t.Fatalf("batches = %d, want 1", len(batches))
	}
	got := batches[0]
	if len(got) != 2 || got[0].Path != "src/a.go" || got[0].Op != OpCreate || got[1].Path != "src/b.go" {
		t.Fatalf("unexpected batch: %+v", got)
	}
}
