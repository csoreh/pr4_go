package repository

import (
	"sort"
	"sync"

	"device-registry/internal/domain"
)

type DeviceRepository interface {
	GetAll() []domain.Device
	GetByID(id string) (domain.Device, bool)
	Create(device domain.Device) error
	Update(device domain.Device) error
	Delete(id string) error
}

type MemoryStore struct {
	lock  sync.RWMutex
	items map[string]domain.Device
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{items: map[string]domain.Device{}}
}

func (s *MemoryStore) GetAll() []domain.Device {
	s.lock.RLock()
	defer s.lock.RUnlock()

	list := make([]domain.Device, 0, len(s.items))
	for _, d := range s.items {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].UpdatedAt.Before(list[j].UpdatedAt) })
	return list
}

func (s *MemoryStore) GetByID(id string) (domain.Device, bool) {
	s.lock.RLock()
	defer s.lock.RUnlock()
	d, ok := s.items[id]
	return d, ok
}

func (s *MemoryStore) Create(device domain.Device) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	if _, exists := s.items[device.ID]; exists {
		return domain.ErrDuplicate
	}
	s.items[device.ID] = device
	return nil
}

func (s *MemoryStore) Update(device domain.Device) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	if _, exists := s.items[device.ID]; !exists {
		return domain.ErrNotFound
	}
	s.items[device.ID] = device
	return nil
}

func (s *MemoryStore) Delete(id string) error {
	s.lock.Lock()
	defer s.lock.Unlock()
	if _, exists := s.items[id]; !exists {
		return domain.ErrNotFound
	}
	delete(s.items, id)
	return nil
}
