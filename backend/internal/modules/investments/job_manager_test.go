package investments

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMemoryTaskStore_ConcurrentUpdateAndGet(t *testing.T) {
	store := NewMemoryTaskStore(time.Minute)
	ctx := context.Background()
	task := NewComputeTask(uuid.New())
	if err := store.Create(ctx, task); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = store.Update(ctx, task.ID, func(t *ComputeTask) { t.Processed++ })
		}()
		go func() {
			defer wg.Done()
			_, _ = store.Get(ctx, task.ID)
		}()
	}
	wg.Wait()

	got, err := store.Get(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Processed != 50 {
		t.Fatalf("Processed = %d, want 50", got.Processed)
	}
}

func TestMemoryTaskStore_GetReturnsCopy(t *testing.T) {
	store := NewMemoryTaskStore(time.Minute)
	ctx := context.Background()
	task := NewComputeTask(uuid.New())
	_ = store.Create(ctx, task)

	got, _ := store.Get(ctx, task.ID)
	got.Processed = 99

	again, _ := store.Get(ctx, task.ID)
	if again.Processed != 0 {
		t.Fatalf("store state mutated through returned copy: %d", again.Processed)
	}
}

func TestMemoryTaskStore_TTLPurgesFinishedTasks(t *testing.T) {
	s := NewMemoryTaskStore(10 * time.Minute).(*memoryTaskStore)
	now := time.Now()
	s.now = func() time.Time { return now }
	ctx := context.Background()

	done := NewComputeTask(uuid.New())
	running := NewComputeTask(uuid.New())
	_ = s.Create(ctx, done)
	_ = s.Create(ctx, running)
	_ = s.Update(ctx, done.ID, func(t *ComputeTask) { t.Status = TaskStatusCompleted })

	now = now.Add(11 * time.Minute)

	if _, err := s.Get(ctx, done.ID); err != ErrTaskNotFound {
		t.Fatalf("finished task should be purged after TTL, got err=%v", err)
	}
	if _, err := s.Get(ctx, running.ID); err != nil {
		t.Fatalf("running task should survive TTL, got err=%v", err)
	}
}

func TestService_GetComputeTask_EnforcesOwnership(t *testing.T) {
	store := NewMemoryTaskStore(time.Minute)
	svc := &investmentService{taskStore: store}
	ctx := context.Background()
	owner, other := uuid.New(), uuid.New()

	task := NewComputeTask(owner)
	_ = store.Create(ctx, task)

	if _, err := svc.GetComputeTask(ctx, task.ID, owner); err != nil {
		t.Fatalf("owner should see task: %v", err)
	}
	if _, err := svc.GetComputeTask(ctx, task.ID, other); err != ErrTaskNotFound {
		t.Fatalf("other user must get ErrTaskNotFound, got %v", err)
	}
}
