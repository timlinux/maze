package frontend

import "github.com/gdamore/tcell/v2"

// handleEvent processes input events
func (ui *UI) handleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		ui.handleKeyEvent(ev)
	case *tcell.EventMouse:
		ui.handleMouseEvent(ev)
	case *tcell.EventResize:
		ui.handleResize(ev)
	}
}

// handleKeyEvent handles keyboard input
func (ui *UI) handleKeyEvent(ev *tcell.EventKey) {
	switch ui.currentScreen {
	case UIScreenMenu:
		ui.handleMenuKey(ev)
	case UIScreenPlaying:
		ui.handlePlayingKey(ev)
	case UIScreenCelebration:
		ui.handleCelebrationKey(ev)
	case UIScreenGameOver:
		ui.handleGameOverKey(ev)
	}
}

// handleMenuKey handles menu screen keyboard input
func (ui *UI) handleMenuKey(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyUp:
		ui.menuIndex--
		if ui.menuIndex < 0 {
			ui.menuIndex = len(ui.menuItems) - 1
		}
	case tcell.KeyDown:
		ui.menuIndex++
		if ui.menuIndex >= len(ui.menuItems) {
			ui.menuIndex = 0
		}
	case tcell.KeyEnter:
		ui.selectMenuItem()
	case tcell.KeyEscape:
		ui.running = false
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q', 'Q':
			ui.running = false
		case 'k', 'K':
			ui.openURL("https://kartoza.com")
		case 'd', 'D':
			ui.openURL("https://github.com/sponsors/timlinux")
		case 'g', 'G':
			ui.openURL("https://github.com/timlinux/maze")
		}
	}
}

// handlePlayingKey handles playing screen keyboard input
// Controls are separated into:
//   Movement: W/S (forward/backward)
//   Rotation: A/D or Left/Right arrows (turn)
//   Strafing: Q/E (sidestep)
func (ui *UI) handlePlayingKey(ev *tcell.EventKey) {
	switch ev.Key() {
	// Rotation with arrow keys
	case tcell.KeyLeft:
		ui.turnLeft = true
	case tcell.KeyRight:
		ui.turnRight = true
	case tcell.KeyEscape:
		ui.currentScreen = UIScreenMenu
		ui.resetMovement()
	case tcell.KeyRune:
		switch ev.Rune() {
		// Movement (forward/backward)
		case 'w', 'W':
			ui.moveForward = true
		case 's', 'S':
			ui.moveBackward = true
		// Rotation
		case 'a', 'A':
			ui.turnLeft = true
		case 'd', 'D':
			ui.turnRight = true
		// Strafing (sidestep)
		case 'q', 'Q':
			ui.strafeLeft = true
		case 'e', 'E':
			ui.strafeRight = true
		}
	}
}

// handleKeyRelease handles key release for movement (simulated via timeout)
func (ui *UI) resetMovement() {
	ui.moveForward = false
	ui.moveBackward = false
	ui.turnLeft = false
	ui.turnRight = false
	ui.strafeLeft = false
	ui.strafeRight = false
}

// handleCelebrationKey handles celebration screen keyboard input
func (ui *UI) handleCelebrationKey(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyEnter, tcell.KeyRune:
		ui.nextRound()
	case tcell.KeyEscape:
		ui.currentScreen = UIScreenMenu
	}
}

// handleGameOverKey handles game over screen keyboard input
func (ui *UI) handleGameOverKey(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyEnter, tcell.KeyRune:
		ui.currentScreen = UIScreenMenu
	case tcell.KeyEscape:
		ui.currentScreen = UIScreenMenu
	}
}

// handleMouseEvent handles mouse input
func (ui *UI) handleMouseEvent(ev *tcell.EventMouse) {
	switch ui.currentScreen {
	case UIScreenMenu:
		ui.handleMenuMouse(ev)
	}
}

// handleMenuMouse handles menu screen mouse input
func (ui *UI) handleMenuMouse(ev *tcell.EventMouse) {
	_, y := ev.Position()
	_, h := ui.screen.Size()

	// Check if clicking on a menu item
	menuStartY := h/2 - len(ui.menuItems)/2
	for i := range ui.menuItems {
		menuY := menuStartY + i*2
		if y == menuY {
			ui.menuIndex = i
			if ev.Buttons()&tcell.Button1 != 0 {
				ui.selectMenuItem()
			}
			break
		}
	}
}

// selectMenuItem executes the currently selected menu item
func (ui *UI) selectMenuItem() {
	switch ui.menuIndex {
	case 0: // Start Game
		ui.startGame()
	case 1: // Quit
		ui.running = false
	}
}

// handleResize handles terminal resize events
func (ui *UI) handleResize(ev *tcell.EventResize) {
	w, h := ev.Size()
	ui.screen.Sync()
	ui.canvas = NewBrailleCanvas(w, h-2)
}
