package drone

import (
	"errors"
	"fmt"
	"github.com/discoriver/asset-navigation/internal/service/asset/orientation"
	"github.com/discoriver/asset-navigation/pkg/grid"
)

type Drone struct {
	Pos      grid.Coordinate
	Dir      orientation.Direction
	Grid     grid.Grid
	Altitude int
}

func NewDrone(x, y, z int, dir orientation.Direction, g grid.Grid) *Drone {
	return &Drone{
		Pos: grid.Coordinate{
			X: x,
			Y: y,
			Z: z,
		},
		Dir:  dir,
		Grid: g,
	}
}

func (d *Drone) AirMove() error {
	// Something to consider is that if altitude is zero (drone is landed),
	// then is is unable to move.
	dx, dy := d.Delta()
	newPos := grid.Coordinate{
		X: d.Pos.X + dx,
		Y: d.Pos.Y + dy,
		Z: 0,
	}

	if !d.Grid.InBounds(newPos) {
		return fmt.Errorf("move out of bounds")
	}
	d.Pos = newPos
	return nil
}

func (d *Drone) TurnLeft() {
	d.Dir = d.Dir.Left()
}

func (d *Drone) TurnRight() {
	d.Dir = d.Dir.Right()
}

func (d *Drone) Position() grid.Coordinate {
	return d.Pos
}

func (d *Drone) Facing() string {
	return d.Dir.String()
}

func (d *Drone) Ascend() error {
	return errors.New("unimplemented")
}

func (d *Drone) Descend() error {
	return errors.New("unimplemented")
}

// Delta translates a direction into a movement vector.
func (d *Drone) Delta() (int, int) {
	switch d.Dir {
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
