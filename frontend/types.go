package frontend

// UIScreen represents different UI screens/states
type UIScreen int

const (
	UIScreenMenu UIScreen = iota
	UIScreenPlaying
	UIScreenCelebration
	UIScreenGameOver
)

// Player represents the player's position and orientation in the maze
type Player struct {
	X, Y   float64 // Position in maze coordinates
	Angle  float64 // Viewing angle in radians (0 = looking right/east)
	Speed  float64 // Movement speed
	TurnSpeed float64 // Turning speed
}

// NewPlayer creates a new player at the given position
func NewPlayer(x, y float64) *Player {
	return &Player{
		X:         x,
		Y:         y,
		Angle:     0,
		Speed:     0.1,
		TurnSpeed: 0.1,
	}
}

// GameState holds the current game state
type GameState struct {
	Round      int
	MazeWidth  int
	MazeHeight int
	StartTime  int64
	EndTime    int64
	Completed  bool
}

// NewGameState creates a new game state for round 1
func NewGameState() *GameState {
	return &GameState{
		Round:      1,
		MazeWidth:  7,  // Starting maze size (must be odd)
		MazeHeight: 7,
	}
}

// NextRound advances to the next round with a larger maze
func (gs *GameState) NextRound() {
	gs.Round++
	// Increase maze size by 2 each round (keeping it odd)
	gs.MazeWidth += 2
	gs.MazeHeight += 2
	gs.Completed = false
	gs.StartTime = 0
	gs.EndTime = 0
}
