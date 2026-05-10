package main

import (
	"sync"
	"time"
)

type JobStatus string

const (
	StatusPending JobStatus = "pending"
	StatusRunning JobStatus = "running"
	StatusDone    JobStatus = "done"
	StatusError   JobStatus = "error"
)

// Job is the internal representation. Sensitive fields are never serialized.
type Job struct {
	ID         string
	Status     JobStatus
	Source     string
	Query      string
	LiAt       string `json:"-"` // session cookie — never logged or marshaled
	MaxResults int
	Results    []any
	ErrMsg     *string
	CreatedAt  time.Time
}

// JobView is the safe, serializable snapshot returned to API callers.
type JobView struct {
	Status    JobStatus `json:"status"`
	Source    string    `json:"source"`
	Results   []any     `json:"results"`
	Error     *string   `json:"error"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store is a thread-safe in-memory job registry. No TTL — jobs live until restart.
type Store struct {
	mu   sync.RWMutex
	jobs map[string]*Job
}

func NewStore() *Store {
	return &Store{jobs: make(map[string]*Job)}
}

func (s *Store) Add(job *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = job
}

// View returns a serialization-safe snapshot, or (zero, false) if not found.
func (s *Store) View(id string) (JobView, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	if !ok {
		return JobView{}, false
	}
	results := make([]any, len(job.Results))
	copy(results, job.Results)
	return JobView{
		Status:    job.Status,
		Source:    job.Source,
		Results:   results,
		Error:     job.ErrMsg,
		CreatedAt: job.CreatedAt,
	}, true
}

// Update applies fn to the job under write lock.
func (s *Store) Update(id string, fn func(*Job)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		fn(job)
	}
}
