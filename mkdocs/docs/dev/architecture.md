# Architecture

## Overview

Maze is built with a clean separation between rendering, game logic, and input handling.

```
┌─────────────────────────────────────────────────────┐
│                     main.go                         │
│                  (Entry Point)                      │
└─────────────────────┬───────────────────────────────┘
                      │
┌─────────────────────▼───────────────────────────────┐
│                   frontend/                         │
│  ┌─────────────────────────────────────────────┐   │
│  │                  UI                          │   │
│  │  (Game Loop, State Management)               │   │
│  └──────┬────────────┬────────────┬────────────┘   │
│         │            │            │                 │
│  ┌──────▼─────┐ ┌────▼─────┐ ┌───▼────────┐       │
│  │  Screens   │ │ Raycaster│ │   Maze     │       │
│  │ (Menu,Play)│ │  (3D)    │ │ (Generator)│       │
│  └──────┬─────┘ └────┬─────┘ └───┬────────┘       │
│         │            │            │                 │
│  ┌──────▼────────────▼────────────▼──────────┐    │
│  │            BrailleCanvas                   │    │
│  │      (Double-Buffered Rendering)           │    │
│  └─────────────────────┬─────────────────────┘    │
│                        │                           │
│  ┌─────────────────────▼─────────────────────┐    │
│  │               tcell.Screen                 │    │
│  │          (Terminal Interface)              │    │
│  └───────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────┘
```

## Components

### UI (ui.go)

The main controller that orchestrates all game components:

- **Game Loop**: 30 FPS ticker-based update cycle
- **State Machine**: Manages screen transitions (Menu → Playing → Celebration)
- **Input Dispatch**: Routes events to appropriate handlers

### Screens (ui_screen_*.go)

Screen-specific rendering and logic:

- **Menu**: Title, options, decorative graphics
- **Playing**: 3D view, HUD, minimap
- **Celebration**: Round completion, statistics

### Raycaster (raycaster.go)

3D rendering engine using the DDA algorithm:

1. Cast rays for each screen column
2. Calculate wall distances
3. Determine wall heights
4. Apply depth shading

```go
// Simplified raycasting loop
for x := 0; x < screenWidth; x++ {
    ray := castRay(player, angle)
    wallHeight := screenHeight / ray.Distance
    drawColumn(x, wallHeight, ray.Shade)
}
```

### Maze Generator (maze.go)

Procedural maze generation using recursive backtracking:

1. Start with grid of walls
2. Carve paths using DFS
3. Place entrance at start
4. Find exit using BFS (furthest point)

```go
// Simplified maze generation
for len(stack) > 0 {
    cell := stack.top()
    neighbors := getUnvisitedNeighbors(cell)
    if len(neighbors) > 0 {
        next := randomChoice(neighbors)
        removeWall(cell, next)
        stack.push(next)
    } else {
        stack.pop()
    }
}
```

### BrailleCanvas (braille.go)

High-resolution terminal rendering:

- **Subcell Resolution**: 2x4 dots per terminal cell
- **Double Buffering**: Front/back buffers for flicker-free rendering
- **Dirty Tracking**: Only update changed cells

```
Terminal Cell    Braille Dots    Unicode
┌───────────┐    ┌─┬─┐          U+28XX
│           │    │1│4│
│  Single   │ →  ├─┼─┤          Each dot is
│  Char     │    │2│5│          one bit in
│           │    ├─┼─┤          the character
└───────────┘    │3│6│          code
                 ├─┼─┤
                 │7│8│
                 └─┴─┘
```

## Data Flow

### Input Processing
```
Keyboard Event
    ↓
ui.handleEvent()
    ↓
ui.handlePlayingKey()
    ↓
Set movement flags
    ↓
Game loop reads flags
    ↓
Update player position
    ↓
Check collisions
```

### Rendering Pipeline
```
ui.render()
    ↓
canvas.Clear()
    ↓
raycaster.RenderFrameWithDepth()
    ↓
canvas.SwapBuffers()
    ↓
For each cell: screen.SetContent()
    ↓
screen.Show()
```

## Key Design Decisions

### Why Braille Characters?

- 8x resolution improvement over regular characters
- Native Unicode support in modern terminals
- Can represent smooth curves and angles

### Why Raycasting?

- Simple to implement
- Fast enough for 30 FPS
- Creates convincing 3D effect
- Well-documented algorithm

### Why Recursive Backtracking?

- Guarantees solvable mazes
- Creates interesting paths
- Easy to implement iteratively
- Memory efficient with stack

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
