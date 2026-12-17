package job

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Store defines thread-safe persistence operations for jobs.
type Store interface {
	Create(req CreateRequest) Job
	GetByID(id string) (Job, error)
	UpdateStatus(id string, status Status) error
}

// MemoryStore is an in-memory Store safe for concurrent reads and writes.
type MemoryStore struct {
	mu     sync.RWMutex
	jobs   map[string]Job
	nextID atomic.Uint64
}

// NewMemoryStore initializes an empty thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		jobs: make(map[string]Job),
	}
}

// Create generates a unique ID ("job-1", "job-2", ...), saves a pending Job, and returns it.
func (s *MemoryStore) Create(req CreateRequest) Job {
	// TODO 1:
	//  - Generate unique ID using `s.nextID.Add(1)` and `fmt.Sprintf("job-%d", ...)`
	//  - Build `j := Job{ID: id, Type: req.Type, Payload: req.Payload, Status: StatusPending, CreatedAt: time.Now().UTC()}`
	//  - Lock `s.mu.Lock()`, `defer s.mu.Unlock()`, save `s.jobs[id] = j`, and return `j`.
	//
	// Reference:
	//	id := fmt.Sprintf("job-%d", s.nextID.Add(1))
	//	j := Job{
	//		ID:        id,
	//		Type:      req.Type,
	//		Payload:   req.Payload,
	//		Status:    StatusPending,
	//		CreatedAt: time.Now().UTC(),
	//	}
	//	s.mu.Lock()
	//	defer s.mu.Unlock()
	//	s.jobs[id] = j
	//	return j

	_ = fmt.Sprintf
	_ = time.Now
	return Job{}
}

// GetByID returns a Job by ID under a shared read lock (RLock), or ErrNotFound if missing.
func (s *MemoryStore) GetByID(id string) (Job, error) {
	// TODO 2:
	//  - Use `s.mu.RLock()` and `defer s.mu.RUnlock()` (so multiple readers run together!)
	//  - Look up `j, ok := s.jobs[id]`
	//  - If `!ok`, return `Job{}, ErrNotFound`
	//  - Otherwise return `j, nil`
	//
	// Reference:
	//	s.mu.RLock()
	//	defer s.mu.RUnlock()
	//	j, ok := s.jobs[id]
	//	if !ok {
	//		return Job{}, ErrNotFound
	//	}
	//	return j, nil

	return Job{}, ErrNotFound
}

// UpdateStatus updates an existing job's status under an exclusive write lock (Lock).
func (s *MemoryStore) UpdateStatus(id string, status Status) error {
	// TODO 3:
	//  - Lock `s.mu.Lock()` and `defer s.mu.Unlock()`
	//  - Check `j, ok := s.jobs[id]`; if `!ok`, return `ErrNotFound`
	//  - Set `j.Status = status` and write back `s.jobs[id] = j`
	//  - Return `nil`
	//
	// Reference:
	//	s.mu.Lock()
	//	defer s.mu.Unlock()
	//	j, ok := s.jobs[id]
	//	if !ok {
	//		return ErrNotFound
	//	}
	//	j.Status = status
	//	s.jobs[id] = j
	//	return nil

	return nil
}
