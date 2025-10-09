// internal/domain/mission/mission_test.go
package core_test

import (
	"github.com/discoriver/asset-navigation/internal/domain/coretest"
	"testing"

	"github.com/discoriver/asset-navigation/internal/service/asset/orientation"
	"github.com/discoriver/asset-navigation/internal/service/asset/rover"
	"github.com/discoriver/asset-navigation/pkg/grid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTest(t *testing.T) (*coretest.Core, *grid.Grid2D) {
	t.Helper()

	core := coretest.New(t, coretest.WithRepos(t))

	grid := &grid.Grid2D{MaxX: 5, MaxY: 5}

	return core, grid
}

func TestMissioncore(t *testing.T) {
	t.Parallel()

	t.Run("execute valid mission", func(t *testing.T) {
		t.Parallel()

		core, g := setupTest(t)

		r := rover.NewRover(1, 2, orientation.North, g)
		err := core.AddRover("rover1", r)
		require.NoError(t, err)

		err = core.ExecuteRoverCommandString("rover1", "LMLMLMLMM")
		require.NoError(t, err)

		asset, err := core.GetRover("rover1")
		require.NoError(t, err)

		pos := asset.Position()
		assert.Equal(t, 1, pos.X)
		assert.Equal(t, 3, pos.Y)
		assert.Equal(t, "N", asset.Facing())
	})

	t.Run("duplicate rover ID", func(t *testing.T) {
		t.Parallel()

		core, g := setupTest(t)

		r1 := rover.NewRover(0, 0, orientation.North, g)
		err := core.AddRover("rover1", r1)
		require.NoError(t, err)

		r2 := rover.NewRover(1, 1, orientation.North, g)
		err = core.AddRover("rover1", r2)
		assert.Error(t, err)
	})

	t.Run("nonexistent rover", func(t *testing.T) {
		t.Parallel()

		core, _ := setupTest(t)

		err := core.ExecuteRoverCommandString("nonexistent", "MM")
		assert.Error(t, err)
	})

	t.Run("invalid commands", func(t *testing.T) {
		t.Parallel()

		core, g := setupTest(t)

		r := rover.NewRover(0, 0, orientation.North, g)
		err := core.AddRover("rover1", r)
		require.NoError(t, err)

		err = core.ExecuteRoverCommandString("rover1", "MXM")
		assert.Error(t, err)
	})

	t.Run("out of bounds movement", func(t *testing.T) {
		t.Parallel()

		core, g := setupTest(t)

		r := rover.NewRover(5, 5, orientation.North, g)
		err := core.AddRover("rover1", r)
		require.NoError(t, err)

		err = core.ExecuteRoverCommandString("rover1", "M")
		assert.Error(t, err)
	})

	t.Run("multiple rovers", func(t *testing.T) {
		t.Parallel()

		core, g := setupTest(t)

		r1 := rover.NewRover(1, 2, orientation.North, g)
		err := core.AddRover("rover1", r1)
		require.NoError(t, err)

		r2 := rover.NewRover(3, 3, orientation.East, g)
		err = core.AddRover("rover2", r2)
		require.NoError(t, err)

		err = core.ExecuteRoverCommandString("rover1", "LMLMLMLMM")
		require.NoError(t, err)

		err = core.ExecuteRoverCommandString("rover2", "MMRMMRMRRM")
		require.NoError(t, err)

		// Verify first rover
		asset1, err := core.GetRover("rover1")
		require.NoError(t, err)
		pos1 := asset1.Position()
		assert.Equal(t, 1, pos1.X)
		assert.Equal(t, 3, pos1.Y)
		assert.Equal(t, "N", asset1.Facing())

		// Verify second rover
		asset2, err := core.GetRover("rover2")
		require.NoError(t, err)
		pos2 := asset2.Position()
		assert.Equal(t, 5, pos2.X)
		assert.Equal(t, 1, pos2.Y)
		assert.Equal(t, "E", asset2.Facing())
	})
}
