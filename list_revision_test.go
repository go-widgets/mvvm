// Copyright (c) 2026 the go-widgets/mvvm authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause license that can be
// found in the LICENSE file at the root of this repository.

package mvvm

import "testing"

// TestObservableListRevision checks that Revision grows by exactly one per
// emitted change, and not at all for a call that emits nothing.
func TestObservableListRevision(t *testing.T) {
	l := NewObservableList(1, 2, 3)
	if got := l.Revision(); got != 0 {
		t.Fatalf("new list: Revision = %d, want 0", got)
	}
	var zero ObservableList[int]
	if got := zero.Revision(); got != 0 {
		t.Fatalf("zero list: Revision = %d, want 0", got)
	}

	steps := []struct {
		name    string
		do      func()
		changes bool
	}{
		{"Append", func() { l.Append(4, 5) }, true},
		{"Append nothing", func() { l.Append() }, false},
		{"Insert", func() { l.Insert(0, 0) }, true},
		{"RemoveAt", func() { l.RemoveAt(1) }, true},
		{"RemoveAt out of range", func() { l.RemoveAt(99) }, false},
		{"RemoveAt negative", func() { l.RemoveAt(-1) }, false},
		{"Set", func() { l.Set(0, 7) }, true},
		{"Set out of range", func() { l.Set(99, 7) }, false},
		{"Move", func() { l.Move(0, 2) }, true},
		{"Move to itself", func() { l.Move(1, 1) }, false},
		{"Move out of range", func() { l.Move(0, 99) }, false},
		{"Clear", func() { l.Clear() }, true},
	}
	for _, s := range steps {
		before := l.Revision()
		s.do()
		want := before
		if s.changes {
			want++
		}
		if got := l.Revision(); got != want {
			t.Errorf("%s: Revision %d -> %d, want %d", s.name, before, got, want)
		}
	}
}

// TestObservableListRevisionSeenBySubscriber checks that a subscriber already
// reads the new revision when it is called, so it can record it.
func TestObservableListRevisionSeenBySubscriber(t *testing.T) {
	l := NewObservableList[string]()
	var seen []uint64
	l.Subscribe(func(ListEvent[string]) { seen = append(seen, l.Revision()) })
	l.Append("a")
	l.Set(0, "b")
	if len(seen) != 2 || seen[0] != 1 || seen[1] != 2 {
		t.Fatalf("revisions seen by the subscriber = %v, want [1 2]", seen)
	}
}

// TestObservableListRevisionAllocs checks that reading the revision allocates
// nothing, so a reader can call it on every frame.
func TestObservableListRevisionAllocs(t *testing.T) {
	l := NewObservableList(1, 2, 3)
	var sink uint64
	if n := testing.AllocsPerRun(100, func() { sink += l.Revision() }); n != 0 {
		t.Fatalf("Revision allocates %v times per call, want 0", n)
	}
	_ = sink
}
