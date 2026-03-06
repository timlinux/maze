package frontend

import (
	"fmt"
	"time"
)

func (ui *UI) renderCelebration() {
	w, h := ui.screen.Size()

	// Create a canvas for celebration graphics
	canvas := NewBrailleCanvas(w, h)
	subW := canvas.GetSubWidth()
	subH := canvas.GetSubHeight()

	// Draw decorative border with double lines
	canvas.DrawRectOutline(4, 4, subW-5, subH-5)
	canvas.DrawRectOutline(8, 8, subW-9, subH-9)

	// Draw "ROUND" text
	roundWidth := GetBitmapTextWidth("ROUND")
	roundX := subW/2 - roundWidth/2
	roundY := 20
	canvas.DrawBitmapText("ROUND", roundX, roundY)

	// Draw round number
	roundNumY := roundY + 16
	canvas.DrawBitmapNumber(ui.gameState.Round, subW/2-10, roundNumY)

	// Draw decorative stars around the text
	starPositions := []struct{ x, y int }{
		{20, 30},
		{subW - 20, 30},
		{30, subH/2 - 20},
		{subW - 30, subH/2 - 20},
		{20, subH - 30},
		{subW - 20, subH - 30},
	}
	for _, pos := range starPositions {
		canvas.DrawCircleOutline(pos.x, pos.y, 8)
		canvas.DrawCircleOutline(pos.x, pos.y, 4)
	}

	// Draw a checkered flag pattern at the bottom
	flagY := subH - 50
	flagHeight := 16
	squareSize := 8
	for row := 0; row < flagHeight/squareSize; row++ {
		for col := 0; col < subW/squareSize; col++ {
			if (row+col)%2 == 0 {
				x1 := col * squareSize
				y1 := flagY + row*squareSize
				x2 := x1 + squareSize - 1
				y2 := y1 + squareSize - 1
				canvas.DrawRect(x1, y1, x2, y2)
			}
		}
	}

	// Render canvas to screen
	for cellY := 0; cellY < h; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := canvas.GetChar(cellX, cellY)
			subY := cellY * 4

			style := styleDefault
			if subY >= roundY-4 && subY < roundNumY+16 {
				style = styleSuccess
			} else if subY >= flagY-4 {
				style = styleTitle
			} else {
				style = styleBorder
			}

			if char != 0x2800 {
				ui.screen.SetContent(cellX, cellY, char, nil, style)
			}
		}
	}

	// Draw text overlays
	header := "MAZE COMPLETED!"
	ui.drawStringCentered(0, header, styleSuccess)

	// Calculate elapsed time
	elapsed := time.Duration(ui.gameState.EndTime-ui.gameState.StartTime) * time.Second
	timeStr := fmt.Sprintf("Time: %02d:%02d", int(elapsed.Minutes()), int(elapsed.Seconds())%60)

	statsY := h/2 + 2
	ui.drawStringCentered(statsY, timeStr, styleInfo)

	mazeSize := fmt.Sprintf("Maze Size: %dx%d", ui.gameState.MazeWidth+(ui.gameState.Round-1)*2,
		ui.gameState.MazeHeight+(ui.gameState.Round-1)*2)
	ui.drawStringCentered(statsY+1, mazeSize, styleInfo)

	// Next round info
	nextMazeSize := ui.gameState.MazeWidth + ui.gameState.Round*2
	nextInfo := fmt.Sprintf("Next: %dx%d maze awaits!", nextMazeSize, nextMazeSize)
	ui.drawStringCentered(statsY+3, nextInfo, styleMenu)

	// Instructions
	instructions := "Press ENTER to continue to the next round"
	ui.drawStringCentered(h-3, instructions, styleMenuSel)

	escInfo := "Press ESC to return to menu"
	ui.drawStringCentered(h-2, escInfo, styleInfo)
}

func (ui *UI) renderGameOver() {
	w, h := ui.screen.Size()

	// Create a canvas for game over graphics
	canvas := NewBrailleCanvas(w, h)
	subW := canvas.GetSubWidth()
	subH := canvas.GetSubHeight()

	// Draw border
	canvas.DrawRectOutline(4, 4, subW-5, subH-5)

	// Draw "END" text
	endWidth := GetBitmapTextWidth("END")
	endX := subW/2 - endWidth/2
	endY := subH/2 - 20
	canvas.DrawBitmapText("END", endX, endY)

	// Render canvas to screen
	for cellY := 0; cellY < h; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := canvas.GetChar(cellX, cellY)
			if char != 0x2800 {
				ui.screen.SetContent(cellX, cellY, char, nil, styleTitle)
			}
		}
	}

	// Draw text
	header := "GAME OVER"
	ui.drawStringCentered(2, header, styleTitle)

	stats := fmt.Sprintf("You completed %d rounds!", ui.gameState.Round)
	ui.drawStringCentered(h/2+2, stats, styleInfo)

	instructions := "Press ENTER or ESC to return to menu"
	ui.drawStringCentered(h-2, instructions, styleMenu)
}
