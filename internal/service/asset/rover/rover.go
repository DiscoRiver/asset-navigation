package rover

import (
	"fmt"
	"github.com/discoriver/asset-navigation/internal/service/asset/orientation"
	"github.com/discoriver/asset-navigation/pkg/grid"
)

type Rover struct {
	Pos  grid.Coordinate
	Dir  orientation.Direction
	Grid grid.Grid
}

func NewRover(x, y int, dir orientation.Direction, g grid.Grid) *Rover {
	return &Rover{
		Pos: grid.Coordinate{
			X: x,
			Y: y,
			Z: 0, // Rovers operate on the ground plane
		},
		Dir:  dir,
		Grid: g,
	}
}

func (r *Rover) Move() error {
	dx, dy := r.Delta()
	newPos := grid.Coordinate{
		X: r.Pos.X + dx,
		Y: r.Pos.Y + dy,
		Z: 0,
	}

	if !r.Grid.InBounds(newPos) {
		return fmt.Errorf("move out of bounds")
	}
	r.Pos = newPos
	return nil
}

func (r *Rover) TurnLeft() {
	r.Dir = r.Dir.Left()
}

func (r *Rover) TurnRight() {
	r.Dir = r.Dir.Right()
}

func (r *Rover) Position() grid.Coordinate {
	return r.Pos
}

func (r *Rover) Facing() string {
	return r.Dir.String()
}

// Delta translates a direction into a movement vector.
func (r *Rover) Delta() (int, int) {
	switch r.Dir {
	case orientation.North:
		return 0, 1
	case orientation.East:
		return 1, 0
	case orientation.South:
		return 0, -1
	case orientation.West:
		return -1, 0
	}
	return 0, 0
}
