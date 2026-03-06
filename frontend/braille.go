package frontend

import "math"

// Braille subcell rendering
// Each terminal character cell can represent a 2x4 grid of dots using braille characters
// This gives us 2x horizontal and 4x vertical resolution for smooth graphics
//
// Braille dot positions:
// +-+-+
// |1|4|
// +-+-+
// |2|5|
// +-+-+
// |3|6|
// +-+-+
// |7|8|
// +-+-+
//
// Unicode braille starts at U+2800 (empty) and each dot adds a bit:
// dot 1 = 0x01, dot 2 = 0x02, dot 3 = 0x04, dot 4 = 0x08
// dot 5 = 0x10, dot 6 = 0x20, dot 7 = 0x40, dot 8 = 0x80

const (
	brailleBase = 0x2800
)

// BrailleCanvas provides subcell rendering using braille characters
// Uses double buffering for smooth, flicker-free rendering
type BrailleCanvas struct {
	width       int       // Width in terminal cells
	height      int       // Height in terminal cells
	subWidth    int       // Width in subcells (width * 2)
	subHeight   int       // Height in subcells (height * 4)
	frontBuffer [][]bool  // Currently displayed buffer
	backBuffer  [][]bool  // Buffer being drawn to
	pixels      [][]bool  // Alias to current back buffer for compatibility
	charCache   [][]rune  // Cache of computed braille characters
	dirtyFlags  [][]bool  // Track which cells need updating
}

// NewBrailleCanvas creates a new braille canvas with double buffering
func NewBrailleCanvas(width, height int) *BrailleCanvas {
	subWidth := width * 2
	subHeight := height * 4

	frontBuffer := make([][]bool, subHeight)
	backBuffer := make([][]bool, subHeight)
	for y := 0; y < subHeight; y++ {
		frontBuffer[y] = make([]bool, subWidth)
		backBuffer[y] = make([]bool, subWidth)
	}

	charCache := make([][]rune, height)
	dirtyFlags := make([][]bool, height)
	for y := 0; y < height; y++ {
		charCache[y] = make([]rune, width)
		dirtyFlags[y] = make([]bool, width)
		for x := 0; x < width; x++ {
			charCache[y][x] = brailleBase // Empty braille
			dirtyFlags[y][x] = true       // Initially all dirty
		}
	}

	return &BrailleCanvas{
		width:       width,
		height:      height,
		subWidth:    subWidth,
		subHeight:   subHeight,
		frontBuffer: frontBuffer,
		backBuffer:  backBuffer,
		pixels:      backBuffer,
		charCache:   charCache,
		dirtyFlags:  dirtyFlags,
	}
}

// Clear clears the back buffer for drawing
func (bc *BrailleCanvas) Clear() {
	for y := range bc.backBuffer {
		for x := range bc.backBuffer[y] {
			bc.backBuffer[y][x] = false
		}
	}
}

// SwapBuffers swaps front and back buffers, computing dirty regions
// Returns true if any cells changed
func (bc *BrailleCanvas) SwapBuffers() bool {
	anyDirty := false

	// Compare buffers and mark dirty cells
	for cellY := 0; cellY < bc.height; cellY++ {
		for cellX := 0; cellX < bc.width; cellX++ {
			// Check if any subcell in this cell changed
			subX := cellX * 2
			subY := cellY * 4
			changed := false

			for dy := 0; dy < 4 && !changed; dy++ {
				for dx := 0; dx < 2 && !changed; dx++ {
					y := subY + dy
					x := subX + dx
					if y < bc.subHeight && x < bc.subWidth {
						if bc.backBuffer[y][x] != bc.frontBuffer[y][x] {
							changed = true
						}
					}
				}
			}

			if changed {
				bc.dirtyFlags[cellY][cellX] = true
				anyDirty = true

				// Compute and cache the new character
				bc.charCache[cellY][cellX] = bc.computeChar(cellX, cellY)
			}
		}
	}

	// Swap buffers
	bc.frontBuffer, bc.backBuffer = bc.backBuffer, bc.frontBuffer
	bc.pixels = bc.backBuffer

	return anyDirty
}

// IsDirty returns whether a cell needs to be redrawn
func (bc *BrailleCanvas) IsDirty(cellX, cellY int) bool {
	if cellX < 0 || cellX >= bc.width || cellY < 0 || cellY >= bc.height {
		return false
	}
	return bc.dirtyFlags[cellY][cellX]
}

// ClearDirty clears the dirty flag for a cell after it's been drawn
func (bc *BrailleCanvas) ClearDirty(cellX, cellY int) {
	if cellX >= 0 && cellX < bc.width && cellY >= 0 && cellY < bc.height {
		bc.dirtyFlags[cellY][cellX] = false
	}
}

// GetCachedChar returns the cached braille character (faster than GetChar)
func (bc *BrailleCanvas) GetCachedChar(cellX, cellY int) rune {
	if cellX < 0 || cellX >= bc.width || cellY < 0 || cellY >= bc.height {
		return ' '
	}
	return bc.charCache[cellY][cellX]
}

// computeChar computes the braille character for a cell from the back buffer
func (bc *BrailleCanvas) computeChar(cellX, cellY int) rune {
	subX := cellX * 2
	subY := cellY * 4

	var code rune = brailleBase

	if subY < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY][subX] {
		code |= 0x01
	}
	if subY+1 < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY+1][subX] {
		code |= 0x02
	}
	if subY+2 < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY+2][subX] {
		code |= 0x04
	}
	if subY < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY][subX+1] {
		code |= 0x08
	}
	if subY+1 < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY+1][subX+1] {
		code |= 0x10
	}
	if subY+2 < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY+2][subX+1] {
		code |= 0x20
	}
	if subY+3 < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY+3][subX] {
		code |= 0x40
	}
	if subY+3 < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY+3][subX+1] {
		code |= 0x80
	}

	return code
}

// SetPixel sets a subcell pixel
func (bc *BrailleCanvas) SetPixel(x, y int) {
	if x >= 0 && x < bc.subWidth && y >= 0 && y < bc.subHeight {
		bc.pixels[y][x] = true
	}
}

// ClearPixel clears a subcell pixel
func (bc *BrailleCanvas) ClearPixel(x, y int) {
	if x >= 0 && x < bc.subWidth && y >= 0 && y < bc.subHeight {
		bc.pixels[y][x] = false
	}
}

// GetPixel returns the state of a subcell pixel
func (bc *BrailleCanvas) GetPixel(x, y int) bool {
	if x >= 0 && x < bc.subWidth && y >= 0 && y < bc.subHeight {
		return bc.pixels[y][x]
	}
	return false
}

// DrawLine draws a line using Bresenham's algorithm
func (bc *BrailleCanvas) DrawLine(x1, y1, x2, y2 int) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	sy := 1
	if x1 > x2 {
		sx = -1
	}
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy

	for {
		bc.SetPixel(x1, y1)
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

// DrawVerticalLine draws a vertical line (optimized for raycasting)
func (bc *BrailleCanvas) DrawVerticalLine(x, y1, y2 int) {
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		bc.SetPixel(x, y)
	}
}

// DrawRect draws a filled rectangle
func (bc *BrailleCanvas) DrawRect(x1, y1, x2, y2 int) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			bc.SetPixel(x, y)
		}
	}
}

// DrawRectOutline draws a rectangle outline
func (bc *BrailleCanvas) DrawRectOutline(x1, y1, x2, y2 int) {
	bc.DrawLine(x1, y1, x2, y1) // Top
	bc.DrawLine(x1, y2, x2, y2) // Bottom
	bc.DrawLine(x1, y1, x1, y2) // Left
	bc.DrawLine(x2, y1, x2, y2) // Right
}

// DrawCircle draws a filled circle
func (bc *BrailleCanvas) DrawCircle(cx, cy, radius int) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				bc.SetPixel(cx+x, cy+y)
			}
		}
	}
}

// DrawCircleOutline draws a circle outline
func (bc *BrailleCanvas) DrawCircleOutline(cx, cy, radius int) {
	x := radius
	y := 0
	err := 0

	for x >= y {
		bc.SetPixel(cx+x, cy+y)
		bc.SetPixel(cx+y, cy+x)
		bc.SetPixel(cx-y, cy+x)
		bc.SetPixel(cx-x, cy+y)
		bc.SetPixel(cx-x, cy-y)
		bc.SetPixel(cx-y, cy-x)
		bc.SetPixel(cx+y, cy-x)
		bc.SetPixel(cx+x, cy-y)

		y++
		if err <= 0 {
			err += 2*y + 1
		}
		if err > 0 {
			x--
			err -= 2*x + 1
		}
	}
}

// GetChar returns the braille character for a terminal cell position
func (bc *BrailleCanvas) GetChar(cellX, cellY int) rune {
	if cellX < 0 || cellX >= bc.width || cellY < 0 || cellY >= bc.height {
		return ' '
	}

	subX := cellX * 2
	subY := cellY * 4

	var code rune = brailleBase

	if bc.GetPixel(subX, subY) {
		code |= 0x01
	}
	if bc.GetPixel(subX, subY+1) {
		code |= 0x02
	}
	if bc.GetPixel(subX, subY+2) {
		code |= 0x04
	}
	if bc.GetPixel(subX+1, subY) {
		code |= 0x08
	}
	if bc.GetPixel(subX+1, subY+1) {
		code |= 0x10
	}
	if bc.GetPixel(subX+1, subY+2) {
		code |= 0x20
	}
	if bc.GetPixel(subX, subY+3) {
		code |= 0x40
	}
	if bc.GetPixel(subX+1, subY+3) {
		code |= 0x80
	}

	return code
}

// GetWidth returns the width in terminal cells
func (bc *BrailleCanvas) GetWidth() int {
	return bc.width
}

// GetHeight returns the height in terminal cells
func (bc *BrailleCanvas) GetHeight() int {
	return bc.height
}

// GetSubWidth returns the width in subcells
func (bc *BrailleCanvas) GetSubWidth() int {
	return bc.subWidth
}

// GetSubHeight returns the height in subcells
func (bc *BrailleCanvas) GetSubHeight() int {
	return bc.subHeight
}

// Helper functions

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sin(x float64) float64 {
	return math.Sin(x)
}

func cos(x float64) float64 {
	return math.Cos(x)
}

// Bitmap font for big chunky letters
var bitmapLetters = map[rune][]string{
	'M': {
		"XX    XX",
		"XXX  XXX",
		"XXXXXXXX",
		"XX XX XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
	},
	'A': {
		"  XXXX  ",
		" XX  XX ",
		"XX    XX",
		"XX    XX",
		"XXXXXXXX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
	},
	'Z': {
		"XXXXXXXX",
		"      XX",
		"     XX ",
		"   XX   ",
		"  XX    ",
		" XX     ",
		"XX      ",
		"XXXXXXXX",
	},
	'E': {
		"XXXXXXXX",
		"XX      ",
		"XX      ",
		"XXXXXX  ",
		"XX      ",
		"XX      ",
		"XX      ",
		"XXXXXXXX",
	},
	'R': {
		"XXXXXX  ",
		"XX    XX",
		"XX    XX",
		"XXXXXX  ",
		"XX  XX  ",
		"XX   XX ",
		"XX    XX",
		"XX    XX",
	},
	'O': {
		" XXXXXX ",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		" XXXXXX ",
	},
	'U': {
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		" XXXXXX ",
	},
	'N': {
		"XX    XX",
		"XXX   XX",
		"XXXX  XX",
		"XX XX XX",
		"XX  XXXX",
		"XX   XXX",
		"XX    XX",
		"XX    XX",
	},
	'D': {
		"XXXXX   ",
		"XX   XX ",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX    XX",
		"XX   XX ",
		"XXXXX   ",
	},
	'!': {
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"      ",
		"  XX  ",
		"  XX  ",
	},
	' ': {
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
	},
}

// DrawBitmapLetter draws a single letter at the given position
func (bc *BrailleCanvas) DrawBitmapLetter(letter rune, x, y int) int {
	bitmap, ok := bitmapLetters[letter]
	if !ok {
		return 0
	}

	width := 0
	for row, line := range bitmap {
		for col, char := range line {
			if char == 'X' {
				bc.SetPixel(x+col, y+row)
			}
			if col+1 > width {
				width = col + 1
			}
		}
	}

	return width
}

// DrawBitmapText draws text using bitmap letters
func (bc *BrailleCanvas) DrawBitmapText(text string, x, y int) int {
	totalWidth := 0
	for _, letter := range text {
		width := bc.DrawBitmapLetter(letter, x+totalWidth, y)
		if width > 0 {
			totalWidth += width + 2 // 2 pixel gap between letters
		}
	}
	return totalWidth
}

// GetBitmapTextWidth returns the width of text when rendered as bitmap
func GetBitmapTextWidth(text string) int {
	count := 0
	for _, letter := range text {
		if _, ok := bitmapLetters[letter]; ok {
			count++
		}
	}
	if count == 0 {
		return 0
	}
	// Each letter is ~8 pixels wide with 2 pixel gap
	return count*8 + (count-1)*2
}

// Bitmap digits for numbers
var bitmapDigits = map[rune][]string{
	'0': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'1': {
		"  XX  ",
		" XXX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"XXXXXX",
	},
	'2': {
		" XXXX ",
		"XX  XX",
		"    XX",
		"   XX ",
		"  XX  ",
		" XX   ",
		"XX    ",
		"XXXXXX",
	},
	'3': {
		" XXXX ",
		"XX  XX",
		"    XX",
		"  XXX ",
		"    XX",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
	'4': {
		"   XXX",
		"  X XX",
		" X  XX",
		"X   XX",
		"XXXXXX",
		"    XX",
		"    XX",
		"    XX",
	},
	'5': {
		"XXXXXX",
		"XX    ",
		"XXXXX ",
		"    XX",
		"    XX",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
	'6': {
		" XXXX ",
		"XX    ",
		"XX    ",
		"XXXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'7': {
		"XXXXXX",
		"    XX",
		"   XX ",
		"  XX  ",
		"  XX  ",
		" XX   ",
		" XX   ",
		" XX   ",
	},
	'8': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		" XXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'9': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		" XXXXX",
		"    XX",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
}

// DrawBitmapDigit draws a single digit at the given position
func (bc *BrailleCanvas) DrawBitmapDigit(digit rune, x, y int) int {
	bitmap, ok := bitmapDigits[digit]
	if !ok {
		return 0
	}

	for row, line := range bitmap {
		for col, char := range line {
			if char == 'X' {
				bc.SetPixel(x+col, y+row)
			}
		}
	}

	return 6
}

// DrawBitmapNumber draws a number as big chunky digits
func (bc *BrailleCanvas) DrawBitmapNumber(num int, x, y int) int {
	numStr := ""
	if num == 0 {
		numStr = "0"
	} else {
		n := num
		for n > 0 {
			numStr = string(rune('0'+n%10)) + numStr
			n /= 10
		}
	}

	totalWidth := 0
	for _, digit := range numStr {
		width := bc.DrawBitmapDigit(digit, x+totalWidth, y)
		totalWidth += width + 2
	}

	return totalWidth
}
