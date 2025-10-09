// cmd/main.go
package main

import (
	"bufio"
	"fmt"
	"github.com/discoriver/asset-navigation/internal/infra/store"
	"os"
	"strings"

	"github.com/discoriver/asset-navigation/internal/domain/core"
	"github.com/discoriver/asset-navigation/internal/service/asset/orientation"
	"github.com/discoriver/asset-navigation/internal/service/asset/rover"
	"github.com/discoriver/asset-navigation/pkg/grid"
)

func main() {
	// Initialize core components
	s := store.NewStoreManager()
	core := core.New(nil).WithRepos(s)

	// Read from standard input
	scanner := bufio.NewScanner(os.Stdin)

	// Read grid size
	if !scanner.Scan() {
		fmt.Println("Expected grid size")
		os.Exit(1)
	}

	// Parse grid size
	var maxX, maxY int
	if _, err := fmt.Sscanf(scanner.Text(), "%d %d", &maxX, &maxY); err != nil {
		fmt.Printf("Error parsing grid size: %v\n", err)
		os.Exit(1)
	}

	// Create grid with specified size
	g := &grid.Grid2D{MaxX: maxX, MaxY: maxY}

	// Process rover instructions
	roverCount := 1
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Parse initial position
		var x, y int
		var dirStr string
		if _, err := fmt.Sscanf(line, "%d %d %s", &x, &y, &dirStr); err != nil {
			fmt.Printf("Error parsing position: %v\n", err)
			continue
		}

		// Validate position is within grid
		if x < 0 || x > maxX || y < 0 || y > maxY {
			fmt.Printf("Initial position (%d,%d) is outside grid bounds\n", x, y)
			continue
		}

		// Convert direction string to Direction
		var dir orientation.Direction
		switch strings.ToUpper(dirStr) {
		case "N":
			dir = orientation.North
		case "E":
			dir = orientation.East
		case "S":
			dir = orientation.South
		case "W":
			dir = orientation.West
		default:
			fmt.Printf("Invalid direction: %s\n", dirStr)
			continue
		}

		// Create new rover
		r := rover.NewRover(x, y, dir, g)
		roverID := fmt.Sprintf("rover%d", roverCount)
		if err := core.AddRover(roverID, r); err != nil {
			fmt.Printf("Error adding rover: %v\n", err)
			continue
		}

		// Read commands
		if !scanner.Scan() {
			fmt.Println("Expected commands for rover")
			break
		}
		commands := strings.TrimSpace(scanner.Text())

		// Execute commands
		if err := core.ExecuteRoverCommandString(roverID, commands); err != nil {
			fmt.Printf("Error executing commands: %v\n", err)
			continue
		}

		// Get final position
		asset, err := core.GetRover(roverID)
		if err != nil {
			fmt.Printf("Error getting rover: %v\n", err)
			continue
		}

		// Output result
		pos := asset.Position()
		fmt.Printf("%d %d %s\n", pos.X, pos.Y, r.Facing())

		roverCount++
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading input: %v\n", err)
		os.Exit(1)
	}
}
