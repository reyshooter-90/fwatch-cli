package watch

import "testing"

func TestMergeOpCollapsesBursts(t *testing.T) {
	cases := []struct {
		name string
		a, b Op
		want Op
	}{
		{"create then write", OpCreate, OpWrite, OpCreate},
		{"create then remove", OpCreate, OpRemove, ""},
		{"remove then create", OpRemove, OpCreate, OpWrite},
		{"write then remove", OpWrite, OpRemove, OpRemove},
		{"remove then write", OpRemove, OpWrite, OpWrite},
		{"empty left side", "", OpCreate, OpCreate},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := mergeOp(tc.a, tc.b); got != tc.want {
				t.Fatalf("mergeOp(%q, %q) = %q, want %q", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestDebouncerDropsRevertedPath(t *testing.T) {
	var emitted int
	db := NewDebouncer(0, func(evs []Event) { emitted += len(evs) })
	db.Add([]Event{{Path: "tmp.db", Op: OpCreate}})
	db.Add([]Event{{Path: "tmp.db", Op: OpRemove}})
	db.Flush()
	if emitted != 0 {
		t.Fatalf("emitted %d events for a reverted path", emitted)
	}
}
