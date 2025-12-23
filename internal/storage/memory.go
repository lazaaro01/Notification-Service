package storage

import (
	"sync"

	"notification-service/internal/notification"
)

type MemoryStorage struct {
	mu             sync.Mutex
	notifications  [] notification.Notification
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		notifications: []notification.Notification{},
	}
}

func (s *MemoryStorage) Save(n notification.Notification) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifications = append(s.notifications, n)
}

func (s *MemoryStorage) GetAll() []notification.Notification {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]notification.Notification{}, s.notifications...)
}