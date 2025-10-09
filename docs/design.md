# 📌 Project Name: `asset-navigation`

## 👤 Author(s)

| Name          | Email                  |
|---------------|------------------------|
| Ben Alldridge | developer@onkraken.net |

## 📅 Date: `9/10/2025`

## 📝 Version: `1.0`

---

# 📖 Overview

## 📌 Summary

This project implements a navigation system for mobile assets on Mars, specifically designed for rovers. It follows the specification provided by NASA for controlling rovers on a rectangular plateau on Mars, allowing multiple rovers to navigate using simple commands.

## 🎯 Goals & 🚫 Non-Goals

### Goals:
- Implement a reliable navigation system for rovers on Mars
- Support multiple rovers operating on the same plateau
- Process movement commands accurately and safely
- Prevent rovers from moving outside the plateau boundaries
- Provide a flexible architecture that can accommodate different types of assets

### Non-Goals:
- Collision detection between rovers
- Real-time control systems
- Graphical user interface
- Persistence of rover states
- Communication protocols with rovers

### Additional considerations that impacted design approach:

- 3 dimensional grids, capable of supporting drones
- Shift to more robust storage/persistence
- Boundary/collision behaviour
- Movement replay/rollback.
---

# 👥 User Statements & Use Cases

## 🎭 Primary Users
- Mission Control Operators: Need to input initial positions and movement commands for rovers
- System Integrators: Need to integrate the navigation system with other mission systems

## 📝 User Scenarios
1. Initialize plateau dimensions
2. Deploy rovers with initial positions and orientations
3. Send movement commands to specific rovers
4. Receive final positions and orientations of rovers

---

# 🏗️ Architectural Overview

## 🖼️ High-Level Diagram

```mermaid
graph TD
  A[Start] --> B[Read Grid Size]
  B --> C[Create Grid]
  C --> D[Read Rover Input]
  D --> E{Valid Input?}
  E -->|No| F[Error Message]
  F --> D
  E -->|Yes| G[Create Rover]
  G --> H[Read Commands]
  H --> I{Valid Commands?}
  I -->|No| J[Error Message]
  J --> H
  I -->|Yes| K[Process Commands]
  K --> L[Execute Command]
  L --> M{More Commands?}
  M -->|Yes| L
  M -->|No| N[Output Position]
  N --> O{More Rovers?}
  O -->|Yes| D
  O -->|No| P[End]

  subgraph Command Processing
    L --> Q[Left Turn]
    L --> R[Right Turn]
    L --> S[Move Forward]
    S --> T{In Bounds?}
    T -->|Yes| U[Update Position]
    T -->|No| V[Skip Move]
  end
```

## 🛠️ Key Components & Responsibilities

1. **Asset Interface**
  - Defines core capabilities (Positionable, Orientable, Rotatable, Movable)
  - Enables extension to other types of assets

2. **Rover Implementation**
  - Implements the Asset interface
  - Manages position and orientation
  - Handles movement logic

3. **Grid System**
  - Represents the plateau
  - Manages boundaries
  - Validates positions

4. **Mission Controller**
  - Manages rover registration
  - Processes command strings
  - Coordinates movements

---

# 🚀 Implementation Details

## Key Design Patterns
1. **Interface Segregation**
  - Small, focused interfaces (Positionable, Orientable, etc.)
  - Composite Asset interface

2. **Repository Pattern**
  - RoverRepository for managing rover instances
  - Abstraction for potential persistence

3. **Command Pattern**
  - Movement commands (L, R, M)
  - Encapsulated command execution

## Input Format

## Command Set
- L: Turn left 90 degrees
- R: Turn right 90 degrees
- M: Move forward one grid point

---

# ⚖️ Risks & Trade-offs

## ⚠️ Potential Challenges
1. Scalability with many rovers
2. No collision detection
3. Limited error recovery
4. Synchronous command processing

## 🔄 Alternative Approaches Considered
1. Event-driven architecture
2. Real-time movement system
3. Concurrent command processing

---

# 🛠️ Testing & Deployment

## ✅ Testing Strategy
1. Unit tests for each component
2. Integration tests for command processing
3. Boundary condition testing
4. Test cases from NASA specification

## Example Test Scenarios
1. Initial Position: 1 2 N, Commands: LMLMLMLMM
   Expected: 1 3 N
2. Initial Position: 3 3 E, Commands: MMRMMRMRRM
   Expected: 5 1 E

---

# 📚 Appendix

## 🔗 References & Links
- NASA Mars Rover specification
- Go programming language documentation
- Interface-based design patterns
