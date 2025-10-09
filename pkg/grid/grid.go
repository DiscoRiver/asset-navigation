package grid

// Coordinate represents a point in space
type Coordinate struct {
	X, Y, Z int
}

// Grid represents a space that assets can move in
type Grid interface {
	// InBounds checks if a coordinate is within the grid's boundaries
	InBounds(coord Coordinate) bool
}

// Grid2D represents a 2D plane
type Grid2D struct {
	MaxX, MaxY int
}

func (g *Grid2D) InBounds(coord Coordinate) bool {
	return coord.X >= 0 && coord.X <= g.MaxX &&
		coord.Y >= 0 && coord.Y <= g.MaxY
}

// Grid3D represents a 3D space
type Grid3D struct {
	MaxX, MaxY, MaxZ int
}

func (g *Grid3D) InBounds(coord Coordinate) bool {
	return coord.X >= 0 && coord.X <= g.MaxX &&
		coord.Y >= 0 && coord.Y <= g.MaxY &&
		coord.Z >= 0 && coord.Z <= g.MaxZ
}
