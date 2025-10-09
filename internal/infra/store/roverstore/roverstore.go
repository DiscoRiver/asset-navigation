package roverstore

import (
	"fmt"
	"github.com/discoriver/asset-navigation/internal/service/asset"
	"sync"
)

// RoverStore manages rover persistence.
//
// In an ideal world there would be some better persistence,
// in which case we would likely have a DB field and associated
// infra components to support it. This is where we would bulid the
// SQL with github.com/huandu/go-sqlbuilder.
type RoverStore struct {
	mu     sync.RWMutex
	rovers map[string]asset.Asset
}

func NewRoverStore() *RoverStore {
	return &RoverStore{
		rovers: make(map[string]asset.Asset),
	}
}

func (s *RoverStore) Store(id string, rover asset.Asset) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.rovers[id]; exists {
		return fmt.Errorf("rover with ID %s already exists", id)
	}

	s.rovers[id] = rover
	return nil
}

func (s *RoverStore) Get(id string) (asset.Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rover, exists := s.rovers[id]
	if !exists {
		return nil, fmt.Errorf("rover with ID %s not found", id)
	}

	return rover, nil
}

func (s *RoverStore) List() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]string, 0, len(s.rovers))
	for id := range s.rovers {
		ids = append(ids, id)
	}
	return ids
}
