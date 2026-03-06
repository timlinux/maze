package frontend

import (
	"math/rand"
	"time"
)

// CellType represents what's in a maze cell
type CellType int

const (
	CellWall  CellType = iota // Solid wall
	CellPath                  // Walkable path
	CellStart                 // Starting position
	CellExit                  // Exit position
)

// Direction represents a cardinal direction
type Direction int

const (
	DirNorth Direction = iota
	DirSouth
	DirEast
	DirWest
)

// Maze represents a procedurally generated maze
type Maze struct {
	Width   int
	Height  int
	Cells   [][]CellType
	StartX  int // Starting X position (entrance)
	StartY  int // Starting Y position
	ExitX   int // Exit X position
	ExitY   int // Exit Y position
}

// NewMaze creates a new empty maze filled with walls
func NewMaze(width, height int) *Maze {
	// Ensure odd dimensions for proper maze generation
	if width%2 == 0 {
		width++
	}
	if height%2 == 0 {
		height++
	}

	cells := make([][]CellType, height)
	for y := 0; y < height; y++ {
		cells[y] = make([]CellType, width)
		for x := 0; x < width; x++ {
			cells[y][x] = CellWall
		}
	}

	return &Maze{
		Width:  width,
		Height: height,
		Cells:  cells,
	}
}

// GetCell returns the cell type at the given position
func (m *Maze) GetCell(x, y int) CellType {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return CellWall
	}
	return m.Cells[y][x]
}

// SetCell sets the cell type at the given position
func (m *Maze) SetCell(x, y int, cellType CellType) {
	if x >= 0 && x < m.Width && y >= 0 && y < m.Height {
		m.Cells[y][x] = cellType
	}
}

// IsWalkable returns true if the position can be walked on
func (m *Maze) IsWalkable(x, y int) bool {
	cell := m.GetCell(x, y)
	return cell == CellPath || cell == CellStart || cell == CellExit
}

// IsWalkableFloat checks if a floating point position is walkable
// Uses a small collision radius for the player
func (m *Maze) IsWalkableFloat(x, y float64, radius float64) bool {
	// Check multiple points around the player for collision
	// Using 8 points (corners + cardinal directions) for smoother collision
	checkPoints := []struct{ x, y float64 }{
		{x - radius, y - radius}, // top-left
		{x + radius, y - radius}, // top-right
		{x - radius, y + radius}, // bottom-left
		{x + radius, y + radius}, // bottom-right
		{x, y - radius},          // top
		{x, y + radius},          // bottom
		{x - radius, y},          // left
		{x + radius, y},          // right
	}

	for _, c := range checkPoints {
		cellX := int(c.x)
		cellY := int(c.y)
		if !m.IsWalkable(cellX, cellY) {
			return false
		}
	}

	return true
}

// GetWallPushback calculates a small push vector away from nearby walls
// This prevents the player from getting stuck exactly on wall edges
func (m *Maze) GetWallPushback(x, y, radius float64) (float64, float64) {
	pushX, pushY := 0.0, 0.0
	pushStrength := 0.02

	// Check each cardinal direction for walls
	// Left
	if !m.IsWalkable(int(x-radius-0.1), int(y)) {
		pushX += pushStrength
	}
	// Right
	if !m.IsWalkable(int(x+radius+0.1), int(y)) {
		pushX -= pushStrength
	}
	// Up
	if !m.IsWalkable(int(x), int(y-radius-0.1)) {
		pushY += pushStrength
	}
	// Down
	if !m.IsWalkable(int(x), int(y+radius+0.1)) {
		pushY -= pushStrength
	}

	return pushX, pushY
}

// Generate creates a maze using recursive backtracking
// This algorithm guarantees a solvable maze with exactly one path
// between any two points
func (m *Maze) Generate() {
	rand.Seed(time.Now().UnixNano())

	// Start from position (1, 1)
	startX := 1
	startY := 1

	// Use a stack for iterative backtracking (avoids stack overflow on large mazes)
	type pos struct{ x, y int }
	stack := []pos{{startX, startY}}
	visited := make(map[pos]bool)

	// Mark starting cell as path
	m.SetCell(startX, startY, CellPath)
	visited[pos{startX, startY}] = true

	// Directions: up, down, left, right (moving by 2 to skip walls)
	directions := []struct{ dx, dy int }{
		{0, -2}, // North
		{0, 2},  // South
		{-2, 0}, // West
		{2, 0},  // East
	}

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		cx, cy := current.x, current.y

		// Find unvisited neighbors
		var unvisited []struct{ dx, dy int }
		for _, d := range directions {
			nx, ny := cx+d.dx, cy+d.dy
			if nx > 0 && nx < m.Width-1 && ny > 0 && ny < m.Height-1 {
				if !visited[pos{nx, ny}] {
					unvisited = append(unvisited, d)
				}
			}
		}

		if len(unvisited) > 0 {
			// Choose a random unvisited neighbor
			d := unvisited[rand.Intn(len(unvisited))]
			nx, ny := cx+d.dx, cy+d.dy

			// Remove wall between current and neighbor
			wallX := cx + d.dx/2
			wallY := cy + d.dy/2
			m.SetCell(wallX, wallY, CellPath)

			// Mark neighbor as visited and path
			m.SetCell(nx, ny, CellPath)
			visited[pos{nx, ny}] = true

			// Push neighbor to stack
			stack = append(stack, pos{nx, ny})
		} else {
			// Backtrack
			stack = stack[:len(stack)-1]
		}
	}

	// Set entrance at top-left area
	m.StartX = 1
	m.StartY = 1
	m.SetCell(m.StartX, m.StartY, CellStart)

	// Find a good exit position (bottom-right area)
	// Look for the furthest walkable cell from start
	m.findExit()
}

// findExit finds a suitable exit position using BFS to find the furthest point
func (m *Maze) findExit() {
	type pos struct{ x, y int }

	// BFS from start to find furthest point
	visited := make(map[pos]bool)
	queue := []pos{{m.StartX, m.StartY}}
	visited[pos{m.StartX, m.StartY}] = true
	var furthest pos = pos{m.StartX, m.StartY}

	directions := []struct{ dx, dy int }{
		{0, -1}, {0, 1}, {-1, 0}, {1, 0},
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		furthest = current // Last visited will be one of the furthest

		for _, d := range directions {
			nx, ny := current.x+d.dx, current.y+d.dy
			if m.IsWalkable(nx, ny) && !visited[pos{nx, ny}] {
				visited[pos{nx, ny}] = true
				queue = append(queue, pos{nx, ny})
			}
		}
	}

	// Set exit at the furthest point
	m.ExitX = furthest.x
	m.ExitY = furthest.y
	m.SetCell(m.ExitX, m.ExitY, CellExit)
}

// GenerateMaze creates a new procedurally generated maze of the given size
func GenerateMaze(width, height int) *Maze {
	maze := NewMaze(width, height)
	maze.Generate()
	return maze
}

// GetMazeForRound returns the appropriate maze size for a given round
func GetMazeForRound(round int) *Maze {
	// Start with 7x7 and increase by 2 each round
	baseSize := 7
	size := baseSize + (round-1)*2

	// Cap at reasonable size for performance
	if size > 51 {
		size = 51
	}

	return GenerateMaze(size, size)
}

// String returns a text representation of the maze (for debugging)
func (m *Maze) String() string {
	result := ""
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			switch m.Cells[y][x] {
			case CellWall:
				result += "#"
			case CellPath:
				result += " "
			case CellStart:
				result += "S"
			case CellExit:
				result += "E"
			}
		}
		result += "\n"
	}
	return result
}
