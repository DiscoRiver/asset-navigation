// internal/infra/store/store.go
package store

import "github.com/discoriver/asset-navigation/internal/infra/store/roverstore"

// StoreManager holds all stores
type StoreManager struct {
	roverStore *roverstore.RoverStore
}

func NewStoreManager() *StoreManager {
	return &StoreManager{
		roverStore: roverstore.NewRoverStore(),
	}
}

func (sm *StoreManager) RoverStore() *roverstore.RoverStore {
	return sm.roverStore
}
