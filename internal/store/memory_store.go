package store

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]memoryItem
}

type memoryItem struct {
	value     int
	expiresAt time.Time
}

func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		items: make(map[string]memoryItem),
	}

	// background cleanup goroutine
	go s.cleanupExpired()

	return s
}

func (s *MemoryStore) Increment(ctx context.Context, key string, ttl time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.items[key]

	// new key OR expired key
	if !exists || time.Now().After(item.expiresAt) {
		s.items[key] = memoryItem{
			value:     1,
			expiresAt: time.Now().Add(ttl),
		}
		return 1, nil
	}

	item.value++
	s.items[key] = item
	return item.value, nil
}

func (s *MemoryStore) Get(ctx context.Context, key string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.items[key]
	if !exists || time.Now().After(item.expiresAt) {
		return 0, nil
	}

	return item.value, nil
}

func (s *MemoryStore) Set(ctx context.Context, key string, value int, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[key] = memoryItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	return nil
}

func (s *MemoryStore) cleanupExpired() {
	ticker := time.NewTicker(time.Minute)

	for range ticker.C {
		s.mu.Lock()
		now := time.Now()

		for k, v := range s.items {
			if now.After(v.expiresAt) {
				delete(s.items, k)
			}
		}

		s.mu.Unlock()
	}
}
