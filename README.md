# Important Considerations

- The cmd/mars-rover-challenge which process user input is very basic and is likely to not work correctly. I focused on providing input via unit tests so I did not spend time on the user-input, but it is there.

# Mars Rover Navigation System
A Go implementation of a navigation system for controlling rovers on Mars. This system allows multiple rovers to navigate a rectangular plateau while maintaining safe boundaries and executing command sequences.

## Features
- Grid-based navigation system
- Support for multiple rovers
- Command processing (Move, Turn Left, Turn Right)
- Boundary enforcement
- Extensible asset interface design

## Requirements
- Go 1.24 or higher
- Task (automation and tests)
  - You may use `go test ./...` but it is not guaranteed.

## Installation
Clone the repository and install dependencies:
```
git clone https://github.com/yourusername/asset-navigation.git
cd asset-navigation
task tidy
```

## Usage
The program reads input from stdin in the following format:
```
<grid-width> <grid-height>
<rover1-x> <rover1-y> <rover1-direction>
<rover1-commands>
<rover2-x> <rover2-y> <rover2-direction>
<rover2-commands>
```

Example input:

```
5 5
1 2 N
LMLMLMLMM
3 3 E
MMRMMRMRRM
```

To run the program (not recommended):
```
go run cmd/mars-rover-challenge/main.go
```

### Commands
- L: Turn left 90 degrees
- R: Turn right 90 degrees
- M: Move forward one grid point

### Directions
- N: North
- E: East
- S: South
- W: West

## Testing
Run all tests using:
```
task test:up
```

## Example Output
For the input above, the output will be:
```
1 3 N
5 1 E
```

## Project Structure
```
.
├── cmd/
│   └── main.go           # Application entry point
├── internal/
│   ├── domain/          # Core domain logic
│   ├── service/         # Service implementations
│   └── infra/          # Infrastructure code
├── pkg/
│   └── grid/           # Grid implementation
└── README.md
```

## Design Decisions
- Interface-based design for extensibility
- Repository pattern for asset management
- Command pattern for movement processing
- Grid abstraction for different coordinate systems
- Error handling for boundary violations

For more details, see the design.md file.

## License
See LICENSE file for details
