package store

import "sync"

type Status string

const(
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone Status ="done"
	StatusFailed Status = "failed"
)
type Task struct {
	ID string `json:"id"`
	Payload []byte `json:"payload,omitempty"`
	Status Status `json:"status"`
}

type Memory struct{
	mu sync.RWMutex
	tasks map[string]*Task
}

func NewMemory() *Memory{
	return &Memory{tasks: make(map[string]*Task)}
}
func (m *Memory) Put(t*Task){
	m.mu.Lock()
	m.tasks[t.ID] = t
	m.mu.Unlock()
}

func (m *Memory) Get(id string) (*Task, bool){
	m.mu.RLock()
	t, ok:= m.tasks[id]
	m.mu.RUnlock()
	return t, ok
}

func (m *Memory) SetStatus(id string, s Status){
	m.mu.Lock()
	if t, ok := m.tasks[id]; ok{
		t.Status = s
	}
	m.mu.Unlock()
}