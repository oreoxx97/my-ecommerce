package repository

import (
	"sync"
	"time"
)

// Record สำหรับเก็บ refresh token
type RefreshRecord struct {
	Username string
	Expires  time.Time
}

// TokenStore interface
type TokenStore interface {
	SaveRefresh(jti, username string, expires time.Time)
	GetRefresh(jti string) (RefreshRecord, bool)
	IsRevoked(jti string) bool
	RevokeRefresh(jti string)
}

// In-memory store
type inMemoryTokenStore struct {
	data map[string]RefreshRecord
	mu   sync.RWMutex
}

func NewInMemoryTokenStore() TokenStore {
	return &inMemoryTokenStore{
		data: make(map[string]RefreshRecord),
	}
}

func (s *inMemoryTokenStore) SaveRefresh(jti, username string, expires time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[jti] = RefreshRecord{Username: username, Expires: expires}
}

func (s *inMemoryTokenStore) GetRefresh(jti string) (RefreshRecord, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.data[jti]
	return rec, ok
}

func (s *inMemoryTokenStore) IsRevoked(jti string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.data[jti]
	return !ok // ถ้าไม่มีใน map = revoked
}

func (s *inMemoryTokenStore) RevokeRefresh(jti string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, jti)
}
