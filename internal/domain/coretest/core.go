package coretest

import (
	"github.com/discoriver/asset-navigation/internal/domain/core"
	"github.com/discoriver/asset-navigation/internal/infra/store"
	"testing"
)

type Core struct {
	*core.Core
	t *testing.T
}

type CoreOption func(*core.Core)

func WithRepos(t *testing.T) CoreOption {
	return func(c *core.Core) {
		t.Helper()

		// Create store manager.
		//
		// This would be initialised with a DB if we had one.
		storeManager := store.NewStoreManager()

		// Set up repositories with the store manager
		c.WithRepos(storeManager)
	}
}

// New creates a new Core instance for testing
func New(t *testing.T, opts ...CoreOption) *Core {
	t.Helper()

	// Create minimal essentials for testing
	essentials := &core.Essentials{}

	// Create base Core
	c := core.New(essentials)

	// Apply all options
	for _, opt := range opts {
		opt(c)
	}

	testCore := &Core{
		c,
		t,
	}

	return testCore
}
