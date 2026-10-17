package investments

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ComputeTaskStatus string

const (
	TaskStatusRunning   ComputeTaskStatus = "running"
	TaskStatusCompleted ComputeTaskStatus = "completed"
	TaskStatusFailed    ComputeTaskStatus = "failed"
)

// computeAllJobKind is the background_jobs.kind value for "Tümünü Hesapla".
const computeAllJobKind = "investments.compute_all"

// DefaultTaskTTL is how long a finished (completed/failed) task stays
// queryable before it is purged from the store.
const DefaultTaskTTL = 30 * time.Minute

// staleRunningTTL purges tasks still marked running after this long (e.g. the
// process died mid-run) so they don't live forever.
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
// In-memory store (tek instance için varsayılan)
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

// ---------------------------------------------------------------------------
// Postgres store (background_jobs) — çoklu backend instance'ı için
// ---------------------------------------------------------------------------

type pgTaskStore struct {
	db  *pgxpool.Pool
	ttl time.Duration
}

// NewPostgresTaskStore persists tasks in the background_jobs table so every
// backend instance sees the same task state. Finished rows older than ttl are
// deleted whenever a new task is created.
func NewPostgresTaskStore(db *pgxpool.Pool, ttl time.Duration) TaskStore {
	if ttl <= 0 {
		ttl = DefaultTaskTTL
	}
	return &pgTaskStore{db: db, ttl: ttl}
}

func (s *pgTaskStore) Create(ctx context.Context, task *ComputeTask) error {
	if _, err := s.db.Exec(ctx, `
		DELETE FROM background_jobs
		WHERE (status IN ('completed','failed') AND updated_at < now() - make_interval(secs => $1))
		   OR updated_at < now() - make_interval(secs => $2)
	`, s.ttl.Seconds(), staleRunningTTL.Seconds()); err != nil {
		return err
	}
	id, err := uuid.Parse(task.ID)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, `
		INSERT INTO background_jobs (id, user_id, kind, status, total, processed, success_count, error_count, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, id, task.UserID, computeAllJobKind, string(task.Status), task.Total, task.Processed,
		task.SuccessCount, task.ErrorCount, task.CreatedAt, task.UpdatedAt)
	return err
}

func scanTask(row pgx.Row) (*ComputeTask, error) {
	var t ComputeTask
	var id uuid.UUID
	var status string
	if err := row.Scan(&id, &t.UserID, &status, &t.Total, &t.Processed, &t.SuccessCount,
		&t.ErrorCount, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}
	t.ID = id.String()
	t.Status = ComputeTaskStatus(status)
	return &t, nil
}

const taskColumns = `id, user_id, status, total, processed, success_count, error_count, created_at, updated_at`

func (s *pgTaskStore) Get(ctx context.Context, id string) (*ComputeTask, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrTaskNotFound
	}
	return scanTask(s.db.QueryRow(ctx, `SELECT `+taskColumns+` FROM background_jobs WHERE id = $1`, uid))
}

func (s *pgTaskStore) Update(ctx context.Context, id string, fn func(t *ComputeTask)) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ErrTaskNotFound
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	t, err := scanTask(tx.QueryRow(ctx, `SELECT `+taskColumns+` FROM background_jobs WHERE id = $1 FOR UPDATE`, uid))
	if err != nil {
		return err
	}
	fn(t)
	if _, err := tx.Exec(ctx, `
		UPDATE background_jobs
		SET status=$1, total=$2, processed=$3, success_count=$4, error_count=$5, updated_at=now()
		WHERE id=$6
	`, string(t.Status), t.Total, t.Processed, t.SuccessCount, t.ErrorCount, uid); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
