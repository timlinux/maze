# Maze Game Specification

## Overview

Maze is a 3D first-person adventure game rendered in braille pixels within the terminal. Players navigate through procedurally generated mazes from a first-person perspective, with each round featuring progressively larger and more challenging mazes.

## Architecture

```mermaid
graph TD
    A[main.go] --> B[frontend.UI]
    B --> C[BrailleCanvas]
    B --> D[Raycaster]
    B --> E[Maze Generator]
    B --> F[Player]
    D --> C
    E --> G[Recursive Backtracking]
    B --> H[tcell Screen]
```

## User Stories

### US-001: Start Game
**As a** player
**I want to** start a new game from the menu
**So that** I can begin navigating through mazes

**Acceptance Criteria:**
- Menu displays "Start Game" option
- Selecting "Start Game" generates a new maze
- Player is placed at the entrance of the maze
- 3D first-person view is rendered

### US-002: Navigate Maze
**As a** player
**I want to** move through the maze using keyboard controls
**So that** I can find the exit

**Acceptance Criteria:**
- W/Up Arrow moves forward
- S/Down Arrow moves backward
- A/D strafe left/right
- Q/E or Left/Right arrows turn left/right
- Collision detection prevents walking through walls

### US-003: Complete Round
**As a** player
**I want to** reach the exit to complete the round
**So that** I can progress to a larger maze

**Acceptance Criteria:**
- Exit is visually distinct (highlighted)
- Reaching the exit triggers celebration screen
- Next round generates a larger maze

### US-004: View Minimap
**As a** player
**I want to** see a minimap of my surroundings
**So that** I can orient myself in the maze

**Acceptance Criteria:**
- Minimap shows area around player
- Player position and direction are indicated
- Walls, paths, start, and exit are distinguished

### US-005: Depth Perception
**As a** player
**I want to** see walls shaded based on distance
**So that** I have depth perception in the 3D view

**Acceptance Criteria:**
- Near walls are brighter
- Far walls are darker
- Floor and ceiling provide perspective cues

## Functional Requirements

### FR-001: Maze Generation
- Mazes shall be generated using recursive backtracking algorithm
- All mazes shall be solvable (single connected path)
- Maze dimensions shall be odd numbers (7, 9, 11, etc.)
- Starting maze size: 7x7
- Size increases by 2 each round (9x9, 11x11, etc.)
- Maximum maze size: 51x51

### FR-002: 3D Rendering
- Raycasting algorithm for 3D perspective
- Braille Unicode characters (U+2800 range) for high resolution
- 2x4 subcell resolution per terminal character
- Depth-based shading (5 levels)
- Side shading for wall orientation

### FR-003: Player Movement
- Movement speed: configurable, default 0.1 units/frame
- Turn speed: configurable, default 0.1 radians/frame
- Collision radius: 0.2 units
- Backward movement at 60% speed
- Strafing at 70% speed

### FR-004: User Interface
- Menu screen with game title and options
- Playing screen with 3D view and HUD
- Celebration screen between rounds
- Game over screen (if implemented)
- HUD showing round number, time, maze size

### FR-005: Input Handling
- Keyboard input for all controls
- Mouse support for menu navigation
- Escape key returns to menu
- Q key quits the game

## Technical Requirements

### TR-001: Performance
- Target frame rate: 30 FPS
- Raycasting for each screen column
- Double-buffered rendering for flicker-free display
- Dirty region tracking for efficient updates

### TR-002: Dependencies
- Go 1.21 or higher
- tcell v2 for terminal rendering
- No external physics libraries (custom collision)
- No external maze libraries (custom generation)

### TR-003: Platform Support
- Linux (primary)
- macOS (tested)
- Windows (should work with tcell)

## Data Models

### Maze
```go
type Maze struct {
    Width   int
    Height  int
    Cells   [][]CellType
    StartX  int
    StartY  int
    ExitX   int
    ExitY   int
}

type CellType int
const (
    CellWall  CellType = iota
    CellPath
    CellStart
    CellExit
)
```

### Player
```go
type Player struct {
    X, Y      float64  // Position
    Angle     float64  // View angle (radians)
    Speed     float64  // Movement speed
    TurnSpeed float64  // Rotation speed
}
```

### GameState
```go
type GameState struct {
    Round      int
    MazeWidth  int
    MazeHeight int
    StartTime  int64
    EndTime    int64
    Completed  bool
}
```

## Algorithm Details

### Maze Generation (Recursive Backtracking)
1. Start with a grid filled with walls
2. Mark starting cell (1,1) as path
3. Push starting cell to stack
4. While stack is not empty:
   a. Get current cell from top of stack
   b. Find unvisited neighbors (cells 2 steps away)
   c. If unvisited neighbors exist:
      - Choose random unvisited neighbor
      - Remove wall between current and neighbor
      - Mark neighbor as path
      - Push neighbor to stack
   d. Else backtrack (pop from stack)
5. Find exit using BFS (furthest point from start)

### Raycasting (DDA Algorithm)
1. For each screen column:
   a. Calculate ray direction from player angle and FOV
   b. Use DDA to step through grid cells
   c. Record distance when wall is hit
   d. Calculate wall height from distance
   e. Draw vertical line with depth shading

### Collision Detection
1. Player has circular collision radius (0.2 units)
2. Check four corners of collision box
3. If any corner would enter a wall, block movement
4. Allow sliding along walls by checking X and Y separately

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 0.1.0 | 2024 | Initial release |

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
