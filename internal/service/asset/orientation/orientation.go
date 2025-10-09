package orientation

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

func (d Direction) String() string {
	switch d {
	case North:
		return "N"
	case East:
		return "E"
	case South:
		return "S"
	case West:
		return "W"
	default:
		return "?"
	}
}

func (d Direction) Left() Direction {
	return (d + 3) % 4 // +3 is equal to -1 in mod 4 arithmetic. It avoids negative numbers.
}

func (d Direction) Right() Direction {
	return (d + 1) % 4
}
