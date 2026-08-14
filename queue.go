package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const storeVersion = 1

type Job struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Command    string     `json:"command,omitempty"`
	Priority   int        `json:"priority"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type Store struct {
	Version int   `json:"version"`
	Jobs    []Job `json:"jobs"`
}

func newStore() *Store {
	return &Store{Version: storeVersion}
}

func loadStore(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return newStore(), nil
	}
	if err != nil {
		return nil, err
	}
	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("read queue: %w", err)
	}
	if s.Version == 0 {
		s.Version = storeVersion
	}
	if s.Jobs == nil {
		s.Jobs = []Job{}
	}
	return &s, nil
}

func saveStore(path string, s *Store) error {
	s.Version = storeVersion
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Store) Add(name, command string, priority int) Job {
	now := time.Now().UTC()
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", name, now.UnixNano(), len(s.Jobs))))
	job := Job{
		ID:        hex.EncodeToString(sum[:6]),
		Name:      name,
		Command:   command,
		Priority:  priority,
		Status:    "queued",
		CreatedAt: now,
	}
	s.Jobs = append(s.Jobs, job)
	return job
}

func (s *Store) Next() (Job, bool) {
	idx := -1
	for i := range s.Jobs {
		if s.Jobs[i].Status != "queued" {
			continue
		}
		if idx == -1 || s.Jobs[i].Priority > s.Jobs[idx].Priority ||
			(s.Jobs[i].Priority == s.Jobs[idx].Priority && s.Jobs[i].CreatedAt.Before(s.Jobs[idx].CreatedAt)) {
			idx = i
		}
	}
	if idx == -1 {
		return Job{}, false
	}
	now := time.Now().UTC()
	s.Jobs[idx].Status = "running"
	s.Jobs[idx].StartedAt = &now
	return s.Jobs[idx], true
}

func (s *Store) Done(id string) (Job, bool) {
	for i := range s.Jobs {
		if s.Jobs[i].ID != id {
			continue
		}
		now := time.Now().UTC()
		s.Jobs[i].Status = "done"
		s.Jobs[i].FinishedAt = &now
		return s.Jobs[i], true
	}
	return Job{}, false
}

type Stats struct {
	Queued           int
	Running          int
	Done             int
	CompletedLast24h int
}

func (s *Store) Stats(now time.Time) Stats {
	var st Stats
	for _, j := range s.Jobs {
		switch j.Status {
		case "queued":
			st.Queued++
		case "running":
			st.Running++
		case "done":
			st.Done++
		}
		if j.Status == "done" && j.FinishedAt != nil && now.Sub(*j.FinishedAt) <= 24*time.Hour {
			st.CompletedLast24h++
		}
	}
	return st
}
