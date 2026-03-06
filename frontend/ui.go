package frontend

import (
	"os/exec"
	"runtime"
	"time"

	"github.com/gdamore/tcell/v2"
)

// UI is the main terminal user interface
type UI struct {
	screen    tcell.Screen
	canvas    *BrailleCanvas
	raycaster *Raycaster

	// Game state
	currentScreen UIScreen
	gameState     *GameState
	maze          *Maze
	player        *Player

	// Menu state
	menuItems []string
	menuIndex int

	// Timing
	lastUpdate time.Time
	startTime  time.Time

	// Input state
	moveForward  bool
	moveBackward bool
	turnLeft     bool
	turnRight    bool
	strafeLeft   bool
	strafeRight  bool

	// Running state
	running bool
}

// NewUI creates a new UI instance
func NewUI() (*UI, error) {
	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}

	if err := screen.Init(); err != nil {
		return nil, err
	}

	screen.EnableMouse()
	screen.SetStyle(styleDefault)
	screen.Clear()

	w, h := screen.Size()

	ui := &UI{
		screen:        screen,
		canvas:        NewBrailleCanvas(w, h-2), // Leave room for HUD
		raycaster:     NewRaycaster(),
		currentScreen: UIScreenMenu,
		gameState:     NewGameState(),
		menuItems:     []string{"Start Game", "Quit"},
		menuIndex:     0,
		lastUpdate:    time.Now(),
		running:       true,
	}

	return ui, nil
}

// Close cleans up the UI
func (ui *UI) Close() {
	ui.screen.Fini()
}

// Run starts the main game loop
func (ui *UI) Run() error {
	// Set up game loop ticker (30 FPS)
	ticker := time.NewTicker(time.Second / 30)
	defer ticker.Stop()

	// Event channel
	eventChan := make(chan tcell.Event)
	go func() {
		for ui.running {
			ev := ui.screen.PollEvent()
			if ev != nil {
				eventChan <- ev
			}
		}
	}()

	for ui.running {
		select {
		case ev := <-eventChan:
			ui.handleEvent(ev)
		case <-ticker.C:
			ui.update()
			ui.render()
		}
	}

	return nil
}

// update updates game state
func (ui *UI) update() {
	now := time.Now()
	dt := now.Sub(ui.lastUpdate).Seconds()
	ui.lastUpdate = now

	switch ui.currentScreen {
	case UIScreenPlaying:
		ui.updatePlaying(dt)
	}
}

// updatePlaying updates the game state during play
func (ui *UI) updatePlaying(dt float64) {
	if ui.player == nil || ui.maze == nil {
		return
	}

	// Collision radius - smaller value prevents getting stuck
	const collisionRadius = 0.15

	// Process movement for this frame, then reset flags
	// This ensures no movement when no keys are pressed
	defer ui.resetMovement()

	// Movement speed
	moveSpeed := ui.player.Speed * dt * 60 // Normalize to 60 FPS
	turnSpeed := ui.player.TurnSpeed * dt * 60

	// Handle turning
	if ui.turnLeft {
		ui.player.Angle -= turnSpeed
	}
	if ui.turnRight {
		ui.player.Angle += turnSpeed
	}

	// Calculate desired movement
	var moveX, moveY float64

	if ui.moveForward {
		moveX += cos(ui.player.Angle) * moveSpeed
		moveY += sin(ui.player.Angle) * moveSpeed
	}
	if ui.moveBackward {
		moveX -= cos(ui.player.Angle) * moveSpeed * 0.6
		moveY -= sin(ui.player.Angle) * moveSpeed * 0.6
	}
	if ui.strafeLeft {
		strafeAngle := ui.player.Angle - 1.5708
		moveX += cos(strafeAngle) * moveSpeed * 0.7
		moveY += sin(strafeAngle) * moveSpeed * 0.7
	}
	if ui.strafeRight {
		strafeAngle := ui.player.Angle + 1.5708
		moveX += cos(strafeAngle) * moveSpeed * 0.7
		moveY += sin(strafeAngle) * moveSpeed * 0.7
	}

	// Apply movement with wall sliding
	if moveX != 0 || moveY != 0 {
		ui.applyMovement(moveX, moveY, collisionRadius)
	}

	// Apply small pushback from walls to prevent getting stuck on edges
	pushX, pushY := ui.maze.GetWallPushback(ui.player.X, ui.player.Y, collisionRadius)
	if pushX != 0 || pushY != 0 {
		newX := ui.player.X + pushX
		newY := ui.player.Y + pushY
		if ui.maze.IsWalkableFloat(newX, newY, collisionRadius) {
			ui.player.X = newX
			ui.player.Y = newY
		}
	}

	// Check if player reached the exit
	playerCellX := int(ui.player.X)
	playerCellY := int(ui.player.Y)
	if playerCellX == ui.maze.ExitX && playerCellY == ui.maze.ExitY {
		ui.gameState.Completed = true
		ui.gameState.EndTime = time.Now().Unix()
		ui.currentScreen = UIScreenCelebration
	}
}

// applyMovement applies movement with wall sliding collision detection
func (ui *UI) applyMovement(moveX, moveY, radius float64) {
	// Try full movement first
	newX := ui.player.X + moveX
	newY := ui.player.Y + moveY

	if ui.maze.IsWalkableFloat(newX, newY, radius) {
		ui.player.X = newX
		ui.player.Y = newY
		return
	}

	// Try X movement only (slide along Y wall)
	if moveX != 0 && ui.maze.IsWalkableFloat(newX, ui.player.Y, radius) {
		ui.player.X = newX
	}

	// Try Y movement only (slide along X wall)
	if moveY != 0 && ui.maze.IsWalkableFloat(ui.player.X, newY, radius) {
		ui.player.Y = newY
	}
}

// render renders the current screen
func (ui *UI) render() {
	ui.screen.Clear()

	switch ui.currentScreen {
	case UIScreenMenu:
		ui.renderMenu()
	case UIScreenPlaying:
		ui.renderPlaying()
	case UIScreenCelebration:
		ui.renderCelebration()
	case UIScreenGameOver:
		ui.renderGameOver()
	}

	ui.screen.Show()
}

// startGame starts a new game
func (ui *UI) startGame() {
	ui.gameState = NewGameState()
	ui.startRound()
}

// startRound starts the current round
func (ui *UI) startRound() {
	ui.maze = GetMazeForRound(ui.gameState.Round)
	ui.player = NewPlayer(
		float64(ui.maze.StartX)+0.5,
		float64(ui.maze.StartY)+0.5,
	)
	ui.player.Angle = 0 // Face east initially

	// Resize canvas if needed
	w, h := ui.screen.Size()
	ui.canvas = NewBrailleCanvas(w, h-2)

	ui.gameState.StartTime = time.Now().Unix()
	ui.startTime = time.Now()
	ui.currentScreen = UIScreenPlaying
}

// nextRound advances to the next round
func (ui *UI) nextRound() {
	ui.gameState.NextRound()
	ui.startRound()
}

// drawString draws a string at the given position
func (ui *UI) drawString(x, y int, s string, style tcell.Style) {
	for i, r := range s {
		ui.screen.SetContent(x+i, y, r, nil, style)
	}
}

// drawStringCentered draws a string centered at the given y position
func (ui *UI) drawStringCentered(y int, s string, style tcell.Style) {
	w, _ := ui.screen.Size()
	x := (w - len(s)) / 2
	ui.drawString(x, y, s, style)
}

// openURL opens a URL in the default browser
func (ui *UI) openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	cmd.Start()
}
