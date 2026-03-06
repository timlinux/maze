# Packages

This document provides an annotated list of all packages in the Maze game architecture.

## Project Structure

```
maze/
├── main.go              # Entry point
├── frontend/            # Frontend package
│   ├── types.go         # Core type definitions
│   ├── braille.go       # Braille canvas rendering
│   ├── raycaster.go     # 3D raycasting engine
│   ├── maze.go          # Procedural maze generation
│   ├── styles.go        # tcell color styles
│   ├── ui.go            # Main UI controller
│   ├── ui_input.go      # Input handling
│   ├── ui_screen_menu.go        # Menu screen
│   ├── ui_screen_playing.go     # Playing screen
│   └── ui_screen_celebration.go # Celebration screen
├── mkdocs/              # Documentation
└── .github/workflows/   # CI/CD configuration
```

## Package: main

**File:** `main.go`

**Purpose:** Application entry point and command-line interface.

**Responsibilities:**
- Parse command-line flags
- Initialize and run the game UI
- Handle graceful shutdown

## Package: frontend

**Directory:** `frontend/`

**Purpose:** Terminal-based user interface and game rendering.

### frontend/types.go

**Purpose:** Core type definitions shared across the frontend package.

**Key Types:**
- `UIScreen` - Enum for different UI states (Menu, Playing, Celebration, GameOver)
- `Player` - Player position, angle, and movement speeds
- `GameState` - Round number, maze dimensions, timing, completion status

### frontend/braille.go

**Purpose:** High-resolution rendering using Unicode braille characters.

**Key Features:**
- 2x4 subcell resolution per terminal character
- Double buffering for flicker-free rendering
- Dirty region tracking for efficient updates
- Drawing primitives (lines, circles, rectangles)
- Bitmap font for text rendering

**Key Types:**
- `BrailleCanvas` - Double-buffered braille rendering canvas

### frontend/raycaster.go

**Purpose:** 3D first-person view rendering using raycasting.

**Key Features:**
- DDA (Digital Differential Analysis) algorithm for ray-wall intersection
- Field of view configuration (default 60 degrees)
- Perpendicular distance calculation (fisheye correction)
- Depth-based shading for walls
- Floor and ceiling rendering

**Key Types:**
- `Raycaster` - Raycasting engine configuration
- `RayHit` - Information about ray-wall intersection

### frontend/maze.go

**Purpose:** Procedural maze generation using recursive backtracking.

**Key Features:**
- Guaranteed solvable mazes (single connected path)
- Entrance at top-left, exit at furthest point
- Incrementally larger mazes each round
- Wall collision detection

**Key Types:**
- `Maze` - Maze grid and metadata
- `CellType` - Wall, Path, Start, Exit

### frontend/styles.go

**Purpose:** tcell color and style definitions.

**Key Features:**
- Depth-based wall coloring (5 shading levels)
- Distinct colors for UI elements
- Exit portal highlighting

### frontend/ui.go

**Purpose:** Main UI controller and game loop.

**Key Features:**
- 30 FPS game loop with ticker
- Event-driven input handling
- Screen state management
- Player movement with collision detection

**Key Types:**
- `UI` - Main UI controller

### frontend/ui_input.go

**Purpose:** Keyboard and mouse input handling.

**Key Features:**
- Context-aware input (different handling per screen)
- WASD and arrow key movement
- Menu navigation
- External link opening (Kartoza, GitHub, Donate)

### frontend/ui_screen_menu.go

**Purpose:** Main menu screen rendering.

**Key Features:**
- Bitmap title rendering
- Decorative braille graphics
- Menu item selection
- Branding footer

### frontend/ui_screen_playing.go

**Purpose:** 3D gameplay screen rendering.

**Key Features:**
- Raycasted 3D view
- Depth-based coloring
- HUD (round, time, maze size)
- Minimap with player direction

### frontend/ui_screen_celebration.go

**Purpose:** Round completion and game over screens.

**Key Features:**
- Completion statistics
- Next round preview
- Navigation instructions

## External Dependencies

### github.com/gdamore/tcell/v2

**Version:** v2.7.4

**Purpose:** Terminal cell-based rendering library.

**Usage:**
- Screen initialization and management
- Keyboard and mouse event handling
- Color and style support
- Cross-platform terminal compatibility

## Dependency Graph

```mermaid
graph LR
    main --> frontend
    frontend --> tcell
```

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
