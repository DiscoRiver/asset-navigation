package drone

import (
	"fmt"
	"strings"
)

// Command represents a single rover command
type Command rune

const (
	Left    Command = 'L'
	Right   Command = 'R'
	Move    Command = 'M'
	Ascend  Command = 'A'
	Descend Command = 'D'
)

// ParseCommands converts a string of commands into a slice of Command
func ParseCommands(input string) ([]Command, error) {
	commands := make([]Command, 0, len(input))
	for _, c := range strings.ToUpper(input) {
		switch Command(c) {
		case Left, Right, Move:
			commands = append(commands, Command(c))
		default:
			return nil, fmt.Errorf("invalid command: %c", c)
		}
	}
	return commands, nil
}

// ExecuteCommands executes a series of commands on the rover
func (r *Drone) ExecuteCommands(commands []Command) error {
	for i, cmd := range commands {
		switch cmd {
		case Left:
			r.TurnLeft()
		case Right:
			r.TurnRight()
		case Move:
			if err := r.AirMove(); err != nil {
				return fmt.Errorf("command %d failed: %w", i, err)
			}
		case Ascend:
			if err := r.Ascend(); err != nil {
				return fmt.Errorf("command %d failed: %w", i, err)
			}
		case Descend:
			if err := r.Descend(); err != nil {
				return fmt.Errorf("command %d failed: %w", i, err)
			}
		}
	}
	return nil
}
