package watch

import (
	"sort"
	"time"
)

// Debouncer holds events until the tree has been quiet for its window, then
// releases them as one sorted batch. It is not safe for concurrent use; the
// polling loop owns a single instance.
type Debouncer struct {
	window  time.Duration
	emit    func([]Event)
	now     func() time.Time
	pending map[string]Event
	last    time.Time
}

// NewDebouncer returns a debouncer that calls emit once per released batch.
func NewDebouncer(window time.Duration, emit func([]Event)) *Debouncer {
	return &Debouncer{window: window, emit: emit, now: time.Now, pending: make(map[string]Event)}
}

// Add folds a batch of events into the pending set, collapsing repeats per
// path and restarting the quiet window.
func (d *Debouncer) Add(events []Event) {
	for _, ev := range events {
		cur, seen := d.pending[ev.Path]
		if !seen {
			d.pending[ev.Path] = ev
			continue
		}
		merged := mergeOp(cur.Op, ev.Op)
		if merged == "" {
			delete(d.pending, ev.Path)
			continue
		}
		d.pending[ev.Path] = Event{Path: ev.Path, Op: merged}
	}
	if len(events) > 0 {
		d.last = d.now()
	}
}

// Tick releases the pending batch once the quiet window has elapsed and
// reports whether anything was emitted.
func (d *Debouncer) Tick() bool {
	if len(d.pending) == 0 || d.now().Sub(d.last) < d.window {
		return false
	}
	d.Flush()
	return true
}

// Flush releases everything pending, ignoring the window.
func (d *Debouncer) Flush() {
	if len(d.pending) == 0 {
		return
	}
	events := make([]Event, 0, len(d.pending))
	for _, ev := range d.pending {
		events = append(events, ev)
	}
	sort.Slice(events, func(i, j int) bool { return events[i].Path < events[j].Path })
	d.pending = make(map[string]Event)
	d.emit(events)
}

// mergeOp combines two observations of one path. An empty result means the
// path returned to its original state and is dropped from the batch.
func mergeOp(a, b Op) Op {
	switch {
	case a == "":
		return b
	case a == OpCreate && b == OpRemove:
		return ""
	case a == OpRemove && (b == OpCreate || b == OpWrite):
		return OpWrite
	case a == OpCreate && b == OpWrite:
		return OpCreate
	default:
		return b
	}
}
