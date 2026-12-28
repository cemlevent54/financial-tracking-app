package investments

import (
	"context"
	"finans-app-backend/internal/apperr"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ComputeTaskStatus string

const (
	TaskStatusRunning   ComputeTaskStatus = "running"
	TaskStatusCompleted ComputeTaskStatus = "completed"
	TaskStatusFailed    ComputeTaskStatus = "failed"
)

// DefaultTaskTTL is how long a finished (completed/failed) task stays
// queryable before it is purged from the store.
const DefaultTaskTTL = 30 * time.Minute

// staleRunningTTL purges tasks still marked running after this long (e.g. the
// goroutine never finished) so they don't live forever.
const staleRunningTTL = 24 * time.Hour

var ErrTaskNotFound = apperr.Define("investments.task_not_found", http.StatusNotFound, "task not found", "Görev bulunamadı.")

type ComputeTask struct {
	ID           string            `json:"id"`
	UserID       uuid.UUID         `json:"-"`
	Status       ComputeTaskStatus `json:"status"`
	Total        int               `json:"total"`
	Processed    int               `json:"processed"`
	SuccessCount int               `json:"success_count"`
	ErrorCount   int               `json:"error_count"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func (t *ComputeTask) finished() bool {
	return t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed
}

// TaskStore keeps background compute task state. Get always returns a copy,
// so callers never share memory with the worker goroutine; Update applies fn
// atomically with respect to other Get/Update calls.
type TaskStore interface {
	Create(ctx context.Context, task *ComputeTask) error
	Get(ctx context.Context, id string) (*ComputeTask, error)
	Update(ctx context.Context, id string, fn func(t *ComputeTask)) error
}

// NewComputeTask builds a fresh running task owned by userID.
func NewComputeTask(userID uuid.UUID) *ComputeTask {
	now := time.Now()
	return &ComputeTask{
		ID:        uuid.New().String(),
		UserID:    userID,
		Status:    TaskStatusRunning,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// ---------------------------------------------------------------------------
// In-memory store (görev durumu yalnızca bu API sürecinde yaşar)
// ---------------------------------------------------------------------------

type memoryTaskStore struct {
	mu    sync.Mutex
	tasks map[string]*ComputeTask
	ttl   time.Duration
	now   func() time.Time
}

// NewMemoryTaskStore returns a mutex-guarded in-memory store. Finished tasks
// older than ttl are purged lazily on every access, so the map can't grow
// without bound. Only suitable for a single backend instance.
func NewMemoryTaskStore(ttl time.Duration) TaskStore {
	if ttl <= 0 {
		ttl = DefaultTaskTTL
	}
	return &memoryTaskStore{tasks: map[string]*ComputeTask{}, ttl: ttl, now: time.Now}
}

// purgeLocked must be called with mu held.
func (s *memoryTaskStore) purgeLocked() {
	now := s.now()
	for id, t := range s.tasks {
		if (t.finished() && now.Sub(t.UpdatedAt) > s.ttl) || now.Sub(t.UpdatedAt) > staleRunningTTL {
			delete(s.tasks, id)
		}
	}
}

func (s *memoryTaskStore) Create(_ context.Context, task *ComputeTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeLocked()
	cp := *task
	s.tasks[task.ID] = &cp
	return nil
}

func (s *memoryTaskStore) Get(_ context.Context, id string) (*ComputeTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgeLocked()
	t, ok := s.tasks[id]
	if !ok {
		return nil, ErrTaskNotFound
	}
	cp := *t
	return &cp, nil
}

func (s *memoryTaskStore) Update(_ context.Context, id string, fn func(t *ComputeTask)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return ErrTaskNotFound
	}
	fn(t)
	t.UpdatedAt = s.now()
	return nil
}
