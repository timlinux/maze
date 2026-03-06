package frontend

func (ui *UI) renderMenu() {
	w, h := ui.screen.Size()

	// Create a temporary canvas for the menu screen
	canvas := NewBrailleCanvas(w, h)

	// Calculate subcell dimensions
	subW := canvas.GetSubWidth()
	subH := canvas.GetSubHeight()

	// Draw decorative border
	canvas.DrawRectOutline(2, 2, subW-3, subH-3)

	// Draw "MAZE" title using bitmap font
	mazeWidth := GetBitmapTextWidth("MAZE")
	mazeX := subW/2 - mazeWidth/2
	mazeY := 12
	canvas.DrawBitmapText("MAZE", mazeX, mazeY)

	// Draw decorative maze pattern around title
	// Left side maze decoration
	for y := mazeY - 4; y < mazeY+16; y += 4 {
		canvas.DrawLine(mazeX-20, y, mazeX-10, y)
		if y < mazeY+12 {
			canvas.DrawLine(mazeX-15, y, mazeX-15, y+4)
		}
	}
	// Right side maze decoration
	for y := mazeY - 4; y < mazeY+16; y += 4 {
		canvas.DrawLine(mazeX+mazeWidth+10, y, mazeX+mazeWidth+20, y)
		if y < mazeY+12 {
			canvas.DrawLine(mazeX+mazeWidth+15, y, mazeX+mazeWidth+15, y+4)
		}
	}

	// Calculate menu text position
	menuTextY := h/2 + 1
	menuItemSpacing := 2

	// Draw selection indicators for menu items using braille
	for i := range ui.menuItems {
		textCellY := menuTextY + i*menuItemSpacing
		itemSubY := textCellY * 4

		if i == ui.menuIndex {
			// Draw selection box
			boxLeft := subW/2 - 40
			boxRight := subW/2 + 40
			canvas.DrawRectOutline(boxLeft, itemSubY-2, boxRight, itemSubY+6)

			// Draw arrow indicators
			// Left arrow
			canvas.DrawLine(boxLeft-8, itemSubY+2, boxLeft-2, itemSubY+2)
			canvas.DrawLine(boxLeft-2, itemSubY+2, boxLeft-5, itemSubY-1)
			canvas.DrawLine(boxLeft-2, itemSubY+2, boxLeft-5, itemSubY+5)

			// Right arrow
			canvas.DrawLine(boxRight+2, itemSubY+2, boxRight+8, itemSubY+2)
			canvas.DrawLine(boxRight+2, itemSubY+2, boxRight+5, itemSubY-1)
			canvas.DrawLine(boxRight+2, itemSubY+2, boxRight+5, itemSubY+5)
		} else {
			// Draw small circle for unselected items
			canvas.DrawCircleOutline(subW/2, itemSubY+2, 4)
		}
	}

	// Draw a decorative 3D perspective corridor at the bottom
	corridorCenterX := subW / 2
	corridorY := subH - 40
	for depth := 0; depth < 5; depth++ {
		offset := depth * 8
		size := 30 - depth*5
		canvas.DrawRectOutline(
			corridorCenterX-size,
			corridorY-size/2+offset,
			corridorCenterX+size,
			corridorY+size/2+offset,
		)
	}

	// Render the canvas to the screen with colors
	for cellY := 0; cellY < h; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := canvas.GetChar(cellX, cellY)

			subY := cellY * 4
			style := styleDefault

			// Title area - gold color
			if subY >= mazeY-6 && subY < mazeY+16 {
				style = styleTitle
			} else if cellY >= menuTextY-1 && cellY <= menuTextY+len(ui.menuItems)*menuItemSpacing {
				// Menu area
				style = styleMenuSel
			} else if subY >= corridorY-20 {
				// Corridor decoration
				style = styleWall2
			} else {
				style = styleBorder
			}

			if char != 0x2800 {
				ui.screen.SetContent(cellX, cellY, char, nil, style)
			}
		}
	}

	// Draw header text
	header := "3D BRAILLE MAZE"
	ui.drawStringCentered(0, header, styleTitle)

	// Draw subtitle
	subtitle := "A First-Person Adventure"
	ui.drawStringCentered(1, subtitle, styleInfo)

	// Menu items as text
	for i, item := range ui.menuItems {
		y := menuTextY + i*menuItemSpacing
		if i == ui.menuIndex {
			itemText := "> " + item + " <"
			ui.drawStringCentered(y, itemText, styleMenuSel)
		} else {
			ui.drawStringCentered(y, item, styleMenu)
		}
	}

	// Controls at bottom
	controls := "Arrow Keys: Navigate  |  Enter: Select  |  Q: Quit"
	ui.drawStringCentered(h-3, controls, styleInfo)

	// Branding footer
	branding := "Made with <3 by [K]artoza | [D]onate! | [G]itHub"
	ui.drawStringCentered(h-1, branding, styleInfo)
}
