package frontend

import (
	"fmt"
	"time"
)

func (ui *UI) renderPlaying() {
	if ui.maze == nil || ui.player == nil {
		return
	}

	w, h := ui.screen.Size()

	// Clear and render the 3D view
	ui.canvas.Clear()

	// Get depth information for each column
	depths := ui.raycaster.RenderFrameWithDepth(ui.canvas, ui.maze, ui.player)

	// Swap buffers
	ui.canvas.SwapBuffers()

	// Render the canvas to screen with depth-based coloring
	viewHeight := h - 2 // Leave room for HUD at top and bottom

	for cellY := 0; cellY < viewHeight; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := ui.canvas.GetChar(cellX, cellY)

			if char == 0x2800 {
				continue // Skip empty cells
			}

			// Get average depth for this terminal cell (spans 2 subcells horizontally)
			subcellX := cellX * 2
			avgDepth := 0.0
			if subcellX < len(depths) {
				avgDepth = depths[subcellX]
				if subcellX+1 < len(depths) {
					avgDepth = (avgDepth + depths[subcellX+1]) / 2
				}
			}

			// Get style based on depth
			style := GetWallStyle(avgDepth, ui.raycaster.MaxDepth)

			// Check if we're looking at the exit
			cameraX := 2.0*float64(subcellX)/float64(ui.canvas.GetSubWidth()) - 1.0
			rayAngle := ui.player.Angle + cameraX*ui.raycaster.FOV/2
			hit := ui.raycaster.CastRay(ui.maze, ui.player.X, ui.player.Y, rayAngle)
			if hit.IsExit && avgDepth < ui.raycaster.MaxDepth/2 {
				style = styleExit
			}

			ui.screen.SetContent(cellX, cellY+1, char, nil, style)
		}
	}

	// Draw HUD at top
	ui.renderHUD()

	// Draw minimap in corner
	ui.renderMinimap()

	// Reset movement flags after each frame (simulate key release)
	// This makes movement tap-based rather than hold-based
	// For smoother movement, we'd need proper key release events
	ui.resetMovementAfterFrame()
}

// renderHUD renders the heads-up display
func (ui *UI) renderHUD() {
	w, _ := ui.screen.Size()

	// Top bar background
	for x := 0; x < w; x++ {
		ui.screen.SetContent(x, 0, ' ', nil, styleDefault.Background(colorFloor))
	}

	// Round number
	roundText := fmt.Sprintf(" Round %d ", ui.gameState.Round)
	ui.drawString(0, 0, roundText, styleHUD)

	// Timer
	elapsed := time.Since(ui.startTime)
	timeText := fmt.Sprintf(" Time: %02d:%02d ", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
	ui.drawString(w/2-len(timeText)/2, 0, timeText, styleHUD)

	// Maze size
	sizeText := fmt.Sprintf(" Maze: %dx%d ", ui.maze.Width, ui.maze.Height)
	ui.drawString(w-len(sizeText), 0, sizeText, styleHUD)
}

// renderMinimap renders a small map in the corner
func (ui *UI) renderMinimap() {
	w, h := ui.screen.Size()

	// Minimap dimensions
	mapSize := 7 // Show 7x7 area around player
	mapStartX := w - mapSize - 2
	mapStartY := h - mapSize - 1

	// Draw minimap border
	for x := mapStartX - 1; x <= mapStartX+mapSize; x++ {
		ui.screen.SetContent(x, mapStartY-1, '-', nil, styleBorder)
		ui.screen.SetContent(x, mapStartY+mapSize, '-', nil, styleBorder)
	}
	for y := mapStartY - 1; y <= mapStartY+mapSize; y++ {
		ui.screen.SetContent(mapStartX-1, y, '|', nil, styleBorder)
		ui.screen.SetContent(mapStartX+mapSize, y, '|', nil, styleBorder)
	}

	// Player position in maze
	playerMapX := int(ui.player.X)
	playerMapY := int(ui.player.Y)

	// Draw minimap cells
	for dy := 0; dy < mapSize; dy++ {
		for dx := 0; dx < mapSize; dx++ {
			// Calculate maze position (centered on player)
			mazeX := playerMapX - mapSize/2 + dx
			mazeY := playerMapY - mapSize/2 + dy

			screenX := mapStartX + dx
			screenY := mapStartY + dy

			// Check if this is the player position
			if dx == mapSize/2 && dy == mapSize/2 {
				// Draw player with direction indicator
				var dirChar rune
				angle := ui.player.Angle
				if angle < 0 {
					angle += 6.28318
				}
				angle = float64(int(angle*4/6.28318+0.5) % 4)
				switch int(angle) {
				case 0:
					dirChar = '>'
				case 1:
					dirChar = 'v'
				case 2:
					dirChar = '<'
				case 3:
					dirChar = '^'
				default:
					dirChar = '@'
				}
				ui.screen.SetContent(screenX, screenY, dirChar, nil, styleSuccess)
				continue
			}

			// Get cell type
			cell := ui.maze.GetCell(mazeX, mazeY)
			var char rune
			var style = styleBorder

			switch cell {
			case CellWall:
				char = '#'
				style = styleWall2
			case CellPath:
				char = '.'
				style = styleFloor
			case CellStart:
				char = 'S'
				style = styleHUD
			case CellExit:
				char = 'E'
				style = styleExit
			default:
				char = ' '
			}

			ui.screen.SetContent(screenX, screenY, char, nil, style)
		}
	}
}

// resetMovementAfterFrame resets movement for tap-based controls
func (ui *UI) resetMovementAfterFrame() {
	// Keep movement going for smooth controls
	// Reset will happen on next key event or timeout
}
