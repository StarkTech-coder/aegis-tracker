package store

import (
	"sync"
	"aegis-tracker/internal/model"
)

type MemoryStore struct {
	mu    sync.RWMutex
	data  map[string]*model.TelemetryData
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]*model.TelemetryData),
	}
}

func (s *MemoryStore) Save(telemetry *model.TelemetryData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[telemetry.DeviceID] = telemetry
}

func (s *MemoryStore) Get(deviceID string) (*model.TelemetryData, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[deviceID]
	return val, ok
}