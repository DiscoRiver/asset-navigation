package rover_test

import (
	"testing"

	"github.com/discoriver/asset-navigation/internal/service/asset"
	"github.com/discoriver/asset-navigation/internal/service/asset/orientation"
	"github.com/discoriver/asset-navigation/internal/service/asset/rover"
	"github.com/discoriver/asset-navigation/pkg/grid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpecificationScenarios(t *testing.T) {
	t.Parallel()

	// Grid size 5x5
	g := &grid.Grid2D{MaxX: 5, MaxY: 5}

	t.Run("first rover scenario: 1 2 N - LMLMLMLMM", func(t *testing.T) {
		t.Parallel()

		rover := rover.NewRover(1, 2, orientation.North, g)

		// Execute commands: LMLMLMLMM
		rover.TurnLeft()                 // L
		require.NoError(t, rover.Move()) // M
		rover.TurnLeft()                 // L
		require.NoError(t, rover.Move()) // M
		rover.TurnLeft()                 // L
		require.NoError(t, rover.Move()) // M
		rover.TurnLeft()                 // L
		require.NoError(t, rover.Move()) // M
		require.NoError(t, rover.Move()) // M

		// Final position should be 1 3 N
		pos := rover.Position()
		assert.Equal(t, 1, pos.X)
		assert.Equal(t, 3, pos.Y)
		assert.Equal(t, "N", rover.Facing())
	})

	t.Run("second rover scenario: 3 3 E - MMRMMRMRRM", func(t *testing.T) {
		t.Parallel()

		rover := rover.NewRover(3, 3, orientation.East, g)

		// Execute commands: MMRMMRMRRM
		require.NoError(t, rover.Move()) // M
		require.NoError(t, rover.Move()) // M
		rover.TurnRight()                // R
		require.NoError(t, rover.Move()) // M
		require.NoError(t, rover.Move()) // M
		rover.TurnRight()                // R
		require.NoError(t, rover.Move()) // M
		rover.TurnRight()                // R
		rover.TurnRight()                // R
		require.NoError(t, rover.Move()) // M

		// Final position should be 5 1 E
		pos := rover.Position()
		assert.Equal(t, 5, pos.X)
		assert.Equal(t, 1, pos.Y)
		assert.Equal(t, "E", rover.Facing())
	})
}

// TestAssetNavigation tests the public API of the asset-navigation package
func TestAssetNavigation(t *testing.T) {
	t.Parallel()

	g := &grid.Grid2D{MaxX: 5, MaxY: 5}

	t.Run("asset interface compliance", func(t *testing.T) {
		t.Parallel()

		// Verify that Rover implements the Asset interface at compile time
		var a asset.Asset = rover.NewRover(0, 0, orientation.North, g)
		assert.NotNil(t, a)
	})

	t.Run("basic navigation", func(t *testing.T) {
		t.Parallel()

		var a asset.Asset = rover.NewRover(0, 0, orientation.North, g)

		// Move forward one space
		err := a.Move()
		require.NoError(t, err)

		pos := a.Position()
		assert.Equal(t, 0, pos.X)
		assert.Equal(t, 1, pos.Y)
		assert.Equal(t, "N", a.Facing())
	})

	t.Run("navigation with rotation", func(t *testing.T) {
		t.Parallel()

		var a asset.Asset = rover.NewRover(2, 2, orientation.North, g)

		// Execute a sequence of movements
		moves := []struct {
			action    func()
			wantX     int
			wantY     int
			wantFace  string
			wantError bool
		}{
			{func() { a.TurnRight() }, 2, 2, "E", false},
			{func() { _ = a.Move() }, 3, 2, "E", false},
			{func() { a.TurnLeft() }, 3, 2, "N", false},
			{func() { _ = a.Move() }, 3, 3, "N", false},
		}

		for i, m := range moves {
			m.action()
			pos := a.Position()
			assert.Equal(t, m.wantX, pos.X, "step %d: X position", i)
			assert.Equal(t, m.wantY, pos.Y, "step %d: Y position", i)
			assert.Equal(t, m.wantFace, a.Facing(), "step %d: facing", i)
		}
	})

	t.Run("boundary constraints", func(t *testing.T) {
		t.Parallel()

		var a asset.Asset = rover.NewRover(5, 5, orientation.North, g)

		// Try to move beyond boundaries
		err := a.Move()
		assert.Error(t, err)

		// Position should remain unchanged
		pos := a.Position()
		assert.Equal(t, 5, pos.X)
		assert.Equal(t, 5, pos.Y)
	})

	t.Run("complete circuit", func(t *testing.T) {
		t.Parallel()

		var a asset.Asset = rover.NewRover(2, 2, orientation.North, g)
		moves := []struct {
			move     func()
			wantX    int
			wantY    int
			wantFace string
		}{
			// Move north
			{func() { require.NoError(t, a.Move()) }, 2, 3, "N"},
			// Turn and move east
			{func() { a.TurnRight() }, 2, 3, "E"},
			{func() { require.NoError(t, a.Move()) }, 3, 3, "E"},
			// Turn and move south
			{func() { a.TurnRight() }, 3, 3, "S"},
			{func() { require.NoError(t, a.Move()) }, 3, 2, "S"},
			// Turn and move west
			{func() { a.TurnRight() }, 3, 2, "W"},
			{func() { require.NoError(t, a.Move()) }, 2, 2, "W"},
			// Turn to face north again
			{func() { a.TurnRight() }, 2, 2, "N"},
		}

		for i, m := range moves {
			m.move()
			pos := a.Position()
			assert.Equal(t, m.wantX, pos.X, "step %d: X position", i)
			assert.Equal(t, m.wantY, pos.Y, "step %d: Y position", i)
			assert.Equal(t, m.wantFace, a.Facing(), "step %d: facing", i)
		}
	})

	t.Run("grid boundaries", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			startX    int
			startY    int
			direction orientation.Direction
			wantErr   bool
		}{
			{
				name:      "move from origin east",
				startX:    0,
				startY:    0,
				direction: orientation.East,
				wantErr:   false,
			},
			{
				name:      "move from origin west",
				startX:    0,
				startY:    0,
				direction: orientation.West,
				wantErr:   true,
			},
			{
				name:      "move from max bound east",
				startX:    5,
				startY:    5,
				direction: orientation.East,
				wantErr:   true,
			},
		}

		for _, tt := range tests {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				var a asset.Asset = rover.NewRover(tt.startX, tt.startY, tt.direction, g)
				err := a.Move()

				if tt.wantErr {
					assert.Error(t, err)
				} else {
					assert.NoError(t, err)
				}
			})
		}
	})
}
