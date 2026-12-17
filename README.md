# JobQueue — Async Job & Webhook Dispatcher API

A concurrent backend service in Go that accepts background jobs over HTTP (`POST /jobs`), stores job state safely in memory, processes jobs asynchronously via a bounded worker pool, and supports status polling (`GET /jobs/{id}`) with graceful shutdown.

---

## Project Structure (Go MVC Equivalent)

```text
projects/jobqueue/
├── README.md                    # Project overview, API contract & flow
├── cmd/
│   └── server/
│       └── main.go              # Entry point: wires dependencies, HTTP server & graceful shutdown
└── internal/
    ├── job/
    │   ├── model.go             # Model: Job struct, Status constants, CreateRequest, ErrNotFound
    │   └── store.go             # Repository: thread-safe job storage (sync.RWMutex) [next]
    ├── worker/
    │   └── pool.go              # Service: bounded worker pool & job queue channel [next]
    └── httpapi/
        ├── handler.go           # Controller & Routes: HTTP handlers, JSON, logging middleware
        └── handler_test.go      # API & concurrency tests (httptest + -race) [next]
```

> In Go, `internal/` packages are private to this project and cannot be imported externally.

---

## How It Works (End-to-End Request Flow)

1. **Submit Job (`POST /jobs`):**
   - Client sends `{"type": "send_email", "payload": "user@example.com"}`.
   - Handler validates JSON, saves the job with status `pending`, pushes it into the bounded queue channel, and replies **`202 Accepted`** immediately (without waiting for execution).
   - If the queue is full, the API fails fast with **`429 Too Many Requests`**.
2. **Process Job (Background Worker Pool):**
   - Fixed worker goroutines pull jobs from the queue channel concurrently.
   - Each worker updates status to `running`, executes the task, and marks it `done` (or `failed`).
3. **Check Status (`GET /jobs/{id}`):**
   - Reads the latest job state safely from the store using `sync.RWMutex` (`404` if missing).
4. **Graceful Shutdown (`Ctrl+C` / `SIGTERM`):**
   - Stops accepting new HTTP requests, finishes in-flight requests, drains queued jobs, and exits cleanly.

---

## API Endpoints

| Method & Path | Purpose | Status Codes |
|---|---|---|
| `GET /healthz` | Service health check | `200 OK` |
| `POST /jobs` | Enqueue a new background job | `202 Accepted`, `400 Bad Request`, `429 Too Many Requests` |
| `GET /jobs/{id}` | Fetch job status & details | `200 OK`, `404 Not Found` |

---

## Run & Test

```sh
# Start the server
go run ./projects/jobqueue/cmd/server

# Health check
curl http://localhost:8080/healthz

# Create a job
curl -i -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"type":"send_email","payload":"ankush@test.com"}'
```
# Job-queue
