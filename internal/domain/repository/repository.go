package repository

import "github.com/discoriver/asset-navigation/internal/service/asset"

// RoverRepository provides domain-focused operations for rover management
type RoverRepository interface {
	Save(id string, rover asset.Asset) error
	Find(id string) (asset.Asset, error)
	ListIDs() []string
}
