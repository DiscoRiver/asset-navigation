package asset

import "github.com/discoriver/asset-navigation/pkg/grid"

// Positionable represents anything that has a position in space
type Positionable interface {
	Position() grid.Coordinate
}

// Orientable represents anything that has a facing direction
type Orientable interface {
	Facing() string
}

// Rotatable represents anything that can change its orientation
type Rotatable interface {
	Orientable
	TurnLeft()
	TurnRight()
}

// Movable represents anything that can move
type Movable interface {
	Move() error
}

// Asset combines all the capabilities needed for a navigable asset
type Asset interface {
	Positionable
	Rotatable
	Movable
}
