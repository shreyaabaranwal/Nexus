package handlers

import (
	"sync"

	"github.com/shreyaabaranwal/nexus/internal/runtime/exec"
)

type JobStatus string

const (
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

// JobRecord tracks a job's lifecycle from creation through completion.
// Kept in-memory (not Postgres) deliberately for now — this is enough
// to prove async execution + streaming works end-to-end; a Postgres-
// backed version is a straightforward follow-up once jobs need to
// survive a server restart.
type JobRecord struct {
	ID     string
	Status JobStatus
	Result exec.Result
	Error  string
}

// JobStore is a simple thread-safe in-memory map. A mutex, not
// sync.Map, because reads (GetJob) and writes (status transitions) are
// both common here and a plain mutex is easier to reason about at this
// scale than sync.Map's more specialized read-heavy optimization.
type JobStore struct {
	mu   sync.Mutex
	jobs map[string]*JobRecord
}

func NewJobStore() *JobStore {
	return &JobStore{jobs: make(map[string]*JobRecord)}
}

func (s *JobStore) Create(id string) *JobRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := &JobRecord{ID: id, Status: JobStatusRunning}
	s.jobs[id] = rec
	return rec
}

func (s *JobStore) Complete(id string, result exec.Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.jobs[id]; ok {
		rec.Status = JobStatusCompleted
		rec.Result = result
	}
}

func (s *JobStore) Fail(id string, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rec, ok := s.jobs[id]; ok {
		rec.Status = JobStatusFailed
		rec.Error = errMsg
	}
}

func (s *JobStore) Get(id string) (*JobRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.jobs[id]
	return rec, ok
}