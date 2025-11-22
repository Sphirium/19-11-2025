package storage

import (
	"sync"

	"github.com/Sphirium/19-11-2025/internal/models"
)

// MemoryStore хранит задачи в памяти
type MemoryStore struct {
	data    map[int]*models.TaskResult
	mutex   sync.RWMutex
	counter int
	cMu     sync.Mutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[int]*models.TaskResult),
	}
}

// GetTask возвращает задачу по ID
func (ms *MemoryStore) GetTask(id int) (*models.TaskResult, bool) {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()
	task, ok := ms.data[id]
	return task, ok
}

// SetTask устанавливает задачу
func (ms *MemoryStore) SetTask(id int, task *models.TaskResult) {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()
	ms.data[id] = task
}

// IncrementAndGetID увеличивает счетчик и возвращает новый ID
func (ms *MemoryStore) IncrementAndGetID() int {
	ms.cMu.Lock()
	defer ms.cMu.Unlock()
	id := ms.counter
	ms.counter++
	return id
}
