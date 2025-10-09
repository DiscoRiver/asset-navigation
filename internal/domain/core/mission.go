// internal/domain/mission/mission.go
package core

import (
	"fmt"
	"github.com/discoriver/asset-navigation/internal/service/asset"
)

type Command rune

const (
	TurnLeft  Command = 'L'
	TurnRight Command = 'R'
	Move      Command = 'M'
)

// IsValid checks if the command is valid
func (c Command) IsValid() bool {
	switch c {
	case TurnLeft, TurnRight, Move:
		return true
	default:
		return false
	}
}

// Execute executes the command on the given asset
func (c Command) Execute(a asset.Asset) error {
	switch c {
	case TurnLeft:
		a.TurnLeft()
		return nil
	case TurnRight:
		a.TurnRight()
		return nil
	case Move:
		return a.Move()
	default:
		return fmt.Errorf("invalid command: %c", c)
	}
}

// AddRover registers a rover with the controller
func (c *Core) AddRover(id string, rover asset.Asset) error {
	return c.RoverRepo.Save(id, rover)
}

// GetRover retrieves a rover by ID
func (c *Core) GetRover(id string) (asset.Asset, error) {
	return c.RoverRepo.Find(id)
}

// ExecuteRoverCommandString executes a command string for a specific rover
func (c *Core) ExecuteRoverCommandString(roverID string, commands string) error {
	rover, err := c.RoverRepo.Find(roverID)
	if err != nil {
		return err
	}

	for i, cmd := range commands {
		command := Command(cmd)
		if !command.IsValid() {
			return fmt.Errorf("invalid command at position %d: %c", i, cmd)
		}
		if err := command.Execute(rover); err != nil {
			return fmt.Errorf("command at position %d failed: %w", i, err)
		}
	}
	return nil
}
