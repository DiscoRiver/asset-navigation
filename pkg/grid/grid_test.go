package grid_test

import (
	"testing"

	"github.com/discoriver/asset-navigation/pkg/grid"
	"github.com/stretchr/testify/assert"
)

func TestGrid2D(t *testing.T) {
	t.Parallel()

	t.Run("2D grid creation and dimensions", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid2D{MaxX: 5, MaxY: 5}
		assert.Equal(t, 5, g.MaxX)
		assert.Equal(t, 5, g.MaxY)
	})

	t.Run("2D grid bounds checking", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid2D{MaxX: 5, MaxY: 5}

		tests := []struct {
			name     string
			coord    grid.Coordinate
			expected bool
		}{
			{
				name:     "origin point",
				coord:    grid.Coordinate{X: 0, Y: 0},
				expected: true,
			},
			{
				name:     "max bounds",
				coord:    grid.Coordinate{X: 5, Y: 5},
				expected: true,
			},
			{
				name:     "middle point",
				coord:    grid.Coordinate{X: 3, Y: 3},
				expected: true,
			},
			{
				name:     "negative X",
				coord:    grid.Coordinate{X: -1, Y: 0},
				expected: false,
			},
			{
				name:     "negative Y",
				coord:    grid.Coordinate{X: 0, Y: -1},
				expected: false,
			},
			{
				name:     "beyond X bound",
				coord:    grid.Coordinate{X: 6, Y: 0},
				expected: false,
			},
			{
				name:     "beyond Y bound",
				coord:    grid.Coordinate{X: 0, Y: 6},
				expected: false,
			},
			{
				name:     "ignore Z in 2D",
				coord:    grid.Coordinate{X: 1, Y: 1, Z: 10},
				expected: true,
			},
		}

		for _, tt := range tests {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				result := g.InBounds(tt.coord)
				assert.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestGrid3D(t *testing.T) {
	t.Parallel()

	t.Run("3D grid creation and dimensions", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid3D{MaxX: 5, MaxY: 5, MaxZ: 5}
		assert.Equal(t, 5, g.MaxX)
		assert.Equal(t, 5, g.MaxY)
		assert.Equal(t, 5, g.MaxZ)
	})

	t.Run("3D grid bounds checking", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid3D{MaxX: 5, MaxY: 5, MaxZ: 5}

		tests := []struct {
			name     string
			coord    grid.Coordinate
			expected bool
		}{
			{
				name:     "origin point",
				coord:    grid.Coordinate{X: 0, Y: 0, Z: 0},
				expected: true,
			},
			{
				name:     "max bounds",
				coord:    grid.Coordinate{X: 5, Y: 5, Z: 5},
				expected: true,
			},
			{
				name:     "middle point",
				coord:    grid.Coordinate{X: 3, Y: 3, Z: 3},
				expected: true,
			},
			{
				name:     "negative X",
				coord:    grid.Coordinate{X: -1, Y: 0, Z: 0},
				expected: false,
			},
			{
				name:     "negative Y",
				coord:    grid.Coordinate{X: 0, Y: -1, Z: 0},
				expected: false,
			},
			{
				name:     "negative Z",
				coord:    grid.Coordinate{X: 0, Y: 0, Z: -1},
				expected: false,
			},
			{
				name:     "beyond X bound",
				coord:    grid.Coordinate{X: 6, Y: 0, Z: 0},
				expected: false,
			},
			{
				name:     "beyond Y bound",
				coord:    grid.Coordinate{X: 0, Y: 6, Z: 0},
				expected: false,
			},
			{
				name:     "beyond Z bound",
				coord:    grid.Coordinate{X: 0, Y: 0, Z: 6},
				expected: false,
			},
		}

		for _, tt := range tests {
			tt := tt
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				result := g.InBounds(tt.coord)
				assert.Equal(t, tt.expected, result)
			})
		}
	})
}

func TestGrid2DEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("zero size grid", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid2D{MaxX: 0, MaxY: 0}

		assert.True(t, g.InBounds(grid.Coordinate{X: 0, Y: 0}))
		assert.False(t, g.InBounds(grid.Coordinate{X: 1, Y: 0}))
		assert.False(t, g.InBounds(grid.Coordinate{X: 0, Y: 1}))
	})

	t.Run("single point grid", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid2D{MaxX: 0, MaxY: 0}

		validPoints := []grid.Coordinate{
			{X: 0, Y: 0},
		}

		invalidPoints := []grid.Coordinate{
			{X: 1, Y: 0},
			{X: 0, Y: 1},
			{X: 1, Y: 1},
			{X: -1, Y: 0},
			{X: 0, Y: -1},
		}

		for _, point := range validPoints {
			assert.True(t, g.InBounds(point))
		}

		for _, point := range invalidPoints {
			assert.False(t, g.InBounds(point))
		}
	})
}

func TestGrid3DEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("zero size 3D grid", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid3D{MaxX: 0, MaxY: 0, MaxZ: 0}

		assert.True(t, g.InBounds(grid.Coordinate{X: 0, Y: 0, Z: 0}))
		assert.False(t, g.InBounds(grid.Coordinate{X: 1, Y: 0, Z: 0}))
		assert.False(t, g.InBounds(grid.Coordinate{X: 0, Y: 1, Z: 0}))
		assert.False(t, g.InBounds(grid.Coordinate{X: 0, Y: 0, Z: 1}))
	})

	t.Run("single point 3D grid", func(t *testing.T) {
		t.Parallel()
		g := &grid.Grid3D{MaxX: 0, MaxY: 0, MaxZ: 0}

		validPoints := []grid.Coordinate{
			{X: 0, Y: 0, Z: 0},
		}

		invalidPoints := []grid.Coordinate{
			{X: 1, Y: 0, Z: 0},
			{X: 0, Y: 1, Z: 0},
			{X: 0, Y: 0, Z: 1},
			{X: 1, Y: 1, Z: 1},
			{X: -1, Y: 0, Z: 0},
			{X: 0, Y: -1, Z: 0},
			{X: 0, Y: 0, Z: -1},
		}

		for _, point := range validPoints {
			assert.True(t, g.InBounds(point))
		}

		for _, point := range invalidPoints {
			assert.False(t, g.InBounds(point))
		}
	})
}
