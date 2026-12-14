package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestNextOrdersByPriority(t *testing.T) {
	s := newStore()
	s.Add("low", "", 1)
	high := s.Add("high", "run-high", 9)
	got, ok := s.Next()
	if !ok {
		t.Fatal("expected a job")
	}
	if got.ID != high.ID {
		t.Fatalf("got %s, want %s", got.ID, high.ID)
	}
}

func TestNextUsesOldestWhenPrioritiesMatch(t *testing.T) {
	s := newStore()
	first := s.Add("first", "", 3)
	second := s.Add("second", "", 3)
	s.Jobs[0].CreatedAt = time.Now().Add(-time.Hour)
	s.Jobs[1].CreatedAt = time.Now()
	got, ok := s.Next()
	if !ok {
		t.Fatal("expected a job")
	}
	if got.ID != first.ID {
		t.Fatalf("got %s, want oldest %s", got.ID, first.ID)
	}
	if got.ID == second.ID {
		t.Fatalf("selected newer job %s", second.ID)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.json")
	s := newStore()
	job := s.Add("accuracy", "python eval.py", 4)
	if err := saveStore(path, s); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Jobs) != 1 {
		t.Fatalf("got %d jobs", len(loaded.Jobs))
	}
	if loaded.Jobs[0].ID != job.ID {
		t.Fatalf("id mismatch")
	}
}

func TestStatsCountsFinished(t *testing.T) {
	s := newStore()
	job := s.Add("safety", "", 2)
	s.Next()
	s.Done(job.ID)
	st := s.Stats(time.Now().UTC())
	if st.Done != 1 || st.CompletedLast24h != 1 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}
