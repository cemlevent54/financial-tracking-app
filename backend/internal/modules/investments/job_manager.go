package investments

import (
	"sync"
	"time"
)

type ComputeTaskStatus string

const (
	TaskStatusRunning   ComputeTaskStatus = "running"
	TaskStatusCompleted ComputeTaskStatus = "completed"
	TaskStatusFailed    ComputeTaskStatus = "failed"
)

type ComputeTask struct {
	ID           string            `json:"id"`
	Status       ComputeTaskStatus `json:"status"`
	Total        int               `json:"total"`
	Processed    int               `json:"processed"`
	SuccessCount int               `json:"success_count"`
	ErrorCount   int               `json:"error_count"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

var (
	taskStore sync.Map
)

func CreateComputeTask(id string, total int) *ComputeTask {
	task := &ComputeTask{
		ID:           id,
		Status:       TaskStatusRunning,
		Total:        total,
		Processed:    0,
		SuccessCount: 0,
		ErrorCount:   0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	taskStore.Store(id, task)
	return task
}

func GetComputeTask(id string) (*ComputeTask, bool) {
	val, ok := taskStore.Load(id)
	if !ok {
		return nil, false
	}
	task, ok := val.(*ComputeTask)
	return task, ok
}

func UpdateComputeTask(id string, updateFn func(t *ComputeTask)) {
	val, ok := taskStore.Load(id)
	if !ok {
		return
	}
	task := val.(*ComputeTask)
	updateFn(task)
	task.UpdatedAt = time.Now()
	// Struct pointer olduğu için memory'de güncellenecektir, ancak netlik açısından tekrar Store edebiliriz.
	// sync.Map concurrency-safe'dir ancak struct'ın içi için ekstra bir mutex kullanmadık, 
	// ProcessComputeAllAsync tek bir goroutine üzerinden çalışacağı için Data Race riski taşımaz.
}
