package roverrepo

import (
	"github.com/discoriver/asset-navigation/internal/infra/store/roverstore"
	"github.com/discoriver/asset-navigation/internal/service/asset"
)

// RoverRepo implements RoverRepository
type RoverRepo struct {
	store *roverstore.RoverStore
}

func NewRoverRepository(store *roverstore.RoverStore) *RoverRepo {
	return &RoverRepo{
		store: store,
	}
}

func (r *RoverRepo) Save(id string, rover asset.Asset) error {
	return r.store.Store(id, rover)
}

func (r *RoverRepo) Find(id string) (asset.Asset, error) {
	return r.store.Get(id)
}

func (r *RoverRepo) ListIDs() []string {
	return r.store.List()
}
