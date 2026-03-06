package frontend

import "github.com/gdamore/tcell/v2"

// Color palette for the game
var (
	// Wall colors - varying shades based on distance
	colorWallBright  = tcell.NewRGBColor(180, 180, 200) // Close walls
	colorWallMedium  = tcell.NewRGBColor(120, 120, 150) // Medium distance
	colorWallDim     = tcell.NewRGBColor(80, 80, 110)   // Far walls
	colorWallDark    = tcell.NewRGBColor(50, 50, 70)    // Very far
	colorWallDarkest = tcell.NewRGBColor(30, 30, 45)    // Maximum distance

	// Wall side shadow (for horizontal walls)
	colorWallShadow = tcell.NewRGBColor(60, 60, 80)

	// Exit portal - bright green/cyan
	colorExit = tcell.NewRGBColor(0, 255, 180)

	// Floor and ceiling
	colorFloor   = tcell.NewRGBColor(40, 40, 50)
	colorCeiling = tcell.NewRGBColor(20, 20, 35)

	// UI colors
	colorTitle  = tcell.NewRGBColor(255, 215, 0)  // Gold
	colorMenu   = tcell.NewRGBColor(200, 200, 200)
	colorMenuSel = tcell.NewRGBColor(255, 255, 100)
	colorInfo   = tcell.NewRGBColor(150, 150, 180)
	colorHUD    = tcell.NewRGBColor(100, 200, 100)
	colorBorder = tcell.NewRGBColor(100, 100, 130)

	// Celebration colors
	colorSuccess = tcell.NewRGBColor(100, 255, 100)
)

// Styles for tcell
var (
	styleDefault  = tcell.StyleDefault
	styleWall0    = tcell.StyleDefault.Foreground(colorWallBright)
	styleWall1    = tcell.StyleDefault.Foreground(colorWallMedium)
	styleWall2    = tcell.StyleDefault.Foreground(colorWallDim)
	styleWall3    = tcell.StyleDefault.Foreground(colorWallDark)
	styleWall4    = tcell.StyleDefault.Foreground(colorWallDarkest)
	styleWallSide = tcell.StyleDefault.Foreground(colorWallShadow)
	styleExit     = tcell.StyleDefault.Foreground(colorExit)
	styleFloor    = tcell.StyleDefault.Foreground(colorFloor)
	styleCeiling  = tcell.StyleDefault.Foreground(colorCeiling)
	styleTitle    = tcell.StyleDefault.Foreground(colorTitle)
	styleMenu     = tcell.StyleDefault.Foreground(colorMenu)
	styleMenuSel  = tcell.StyleDefault.Foreground(colorMenuSel).Bold(true)
	styleInfo     = tcell.StyleDefault.Foreground(colorInfo)
	styleHUD      = tcell.StyleDefault.Foreground(colorHUD)
	styleBorder   = tcell.StyleDefault.Foreground(colorBorder)
	styleSuccess  = tcell.StyleDefault.Foreground(colorSuccess).Bold(true)
)

// GetWallStyle returns the appropriate style based on distance
func GetWallStyle(distance, maxDepth float64) tcell.Style {
	shade := DepthShade(distance, maxDepth)
	switch shade {
	case 0:
		return styleWall0
	case 1:
		return styleWall1
	case 2:
		return styleWall2
	case 3:
		return styleWall3
	default:
		return styleWall4
	}
}

// ShadeStyles is an array for quick lookup
var ShadeStyles = []tcell.Style{
	styleWall0,
	styleWall1,
	styleWall2,
	styleWall3,
	styleWall4,
}
