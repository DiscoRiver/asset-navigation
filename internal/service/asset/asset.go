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

// GroundMovable represents anything that can move
type GroundMovable interface {
	Move() error
}

/*
Adding an additional axis (z) is an exponential challenge. Some initial questions;

- Can the drone move with an elevation of zero? i.e can it act as a ground asset?
- Altitude is a new boundary?
- Atmospheric interference to stability is a larger factor?

Firstly we'd need to abstract asset types, something like this;


type AssetType interface {
	GroundAsset | AirAsset
}

type Navigator[T AssetType] struct {
	asset T
}

func NewNavigator[T AssetType](asset T) *Navigator[T] {
	return &Navigator[T]{
		asset: asset,
	}
}

This kind of generic composition
*/

// GroundAsset combines all the capabilities needed for a navigable asset
type Asset interface {
	Positionable
	Rotatable
	GroundMovable
}

// This is an example of how an air asset would be defined.
type AirMovable interface {
	AirMove() error
	Ascend() error
	Descend() error
	GetAltitude() int
}

type AirAsset interface {
	Positionable
	Rotatable
	AirMovable
}
