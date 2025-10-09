// Copyright © 2024-present DiscoRiver. All Rights Reserved.

package core

import (
	"github.com/discoriver/asset-navigation/internal/domain/repository/roverrepo"
	"github.com/discoriver/asset-navigation/internal/infra/store"
)

type Core struct {
	essentials *Essentials

	// Repo
	RoverRepo *roverrepo.RoverRepo
}

func New(
	essentials *Essentials,
) *Core {
	core := &Core{essentials: essentials}

	return core
}

func (c *Core) WithRepos(s *store.StoreManager) *Core {
	c.RoverRepo = roverrepo.NewRoverRepository(s.RoverStore())

	return c
}

// Essentials getter.
func (c Core) Essentials() *Essentials {
	return c.essentials
}
