package job

import (
	"errors"
	"time"
)

// ErrNotFound is returned when a job ID does not exist in the store.
var ErrNotFound = errors.New("job not found")

type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

// Job represents an async background task (e.g., send email, dispatch webhook).
type Job struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Payload   string    `json:"payload"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateRequest is the JSON body expected by POST /jobs.
type CreateRequest struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}
