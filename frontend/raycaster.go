package frontend

import (
	"math"
)

// Raycaster implements a simple raycasting engine for 3D rendering
// Based on the classic Wolfenstein 3D raycasting algorithm
type Raycaster struct {
	FOV        float64 // Field of view in radians
	MaxDepth   float64 // Maximum ray distance
	WallHeight float64 // Height of walls (affects rendering scale)
}

// NewRaycaster creates a new raycaster with default settings
func NewRaycaster() *Raycaster {
	return &Raycaster{
		FOV:        math.Pi / 3, // 60 degrees
		MaxDepth:   20.0,
		WallHeight: 1.0,
	}
}

// RayHit contains information about where a ray hit a wall
type RayHit struct {
	Distance   float64 // Distance to wall
	WallX      float64 // Exact X position where ray hit (0-1 within wall cell)
	Side       int     // 0 = hit vertical (N/S) wall, 1 = hit horizontal (E/W) wall
	MapX, MapY int     // Grid cell that was hit
	HitWall    bool    // Whether a wall was hit
	IsExit     bool    // Whether the hit cell is the exit
}

// CastRay casts a single ray and returns hit information
func (rc *Raycaster) CastRay(maze *Maze, playerX, playerY, angle float64) RayHit {
	// Ray direction
	rayDirX := math.Cos(angle)
	rayDirY := math.Sin(angle)

	// Current grid cell
	mapX := int(playerX)
	mapY := int(playerY)

	// Length of ray from one x or y-side to next x or y-side
	deltaDistX := math.Abs(1.0 / rayDirX)
	deltaDistY := math.Abs(1.0 / rayDirY)

	// What direction to step in x or y (+1 or -1)
	var stepX, stepY int
	var sideDistX, sideDistY float64

	// Calculate step and initial sideDist
	if rayDirX < 0 {
		stepX = -1
		sideDistX = (playerX - float64(mapX)) * deltaDistX
	} else {
		stepX = 1
		sideDistX = (float64(mapX) + 1.0 - playerX) * deltaDistX
	}
	if rayDirY < 0 {
		stepY = -1
		sideDistY = (playerY - float64(mapY)) * deltaDistY
	} else {
		stepY = 1
		sideDistY = (float64(mapY) + 1.0 - playerY) * deltaDistY
	}

	// DDA algorithm
	hit := false
	isExit := false
	side := 0
	distance := 0.0

	for distance < rc.MaxDepth {
		// Jump to next map square
		if sideDistX < sideDistY {
			sideDistX += deltaDistX
			mapX += stepX
			side = 0
			distance = sideDistX - deltaDistX
		} else {
			sideDistY += deltaDistY
			mapY += stepY
			side = 1
			distance = sideDistY - deltaDistY
		}

		// Check if ray hit a wall
		if mapX >= 0 && mapX < maze.Width && mapY >= 0 && mapY < maze.Height {
			cell := maze.GetCell(mapX, mapY)
			if cell == CellWall {
				hit = true
				break
			}
			if cell == CellExit {
				isExit = true
				hit = true
				break
			}
		} else {
			// Out of bounds, treat as wall
			hit = true
			break
		}
	}

	// Calculate perpendicular distance to avoid fisheye effect
	var perpWallDist float64
	if side == 0 {
		perpWallDist = sideDistX - deltaDistX
	} else {
		perpWallDist = sideDistY - deltaDistY
	}
	if perpWallDist < 0.001 {
		perpWallDist = 0.001
	}

	// Calculate exact position where ray hit wall
	var wallX float64
	if side == 0 {
		wallX = playerY + perpWallDist*rayDirY
	} else {
		wallX = playerX + perpWallDist*rayDirX
	}
	wallX -= math.Floor(wallX)

	return RayHit{
		Distance: perpWallDist,
		WallX:    wallX,
		Side:     side,
		MapX:     mapX,
		MapY:     mapY,
		HitWall:  hit,
		IsExit:   isExit,
	}
}

// RenderColumn represents rendering data for a single column
type RenderColumn struct {
	WallTop    int     // Top Y position of wall
	WallBottom int     // Bottom Y position of wall
	Distance   float64 // Distance to wall
	Side       int     // Which side was hit
	IsExit     bool    // Is this the exit
}

// RenderFrame renders the 3D view to the braille canvas
func (rc *Raycaster) RenderFrame(canvas *BrailleCanvas, maze *Maze, player *Player) {
	screenWidth := canvas.GetSubWidth()
	screenHeight := canvas.GetSubHeight()

	halfHeight := screenHeight / 2

	// Cast a ray for each column
	for x := 0; x < screenWidth; x++ {
		// Calculate ray angle for this column
		// Map screen x to angle offset from player direction
		cameraX := 2.0*float64(x)/float64(screenWidth) - 1.0 // -1 to 1
		rayAngle := player.Angle + cameraX*rc.FOV/2

		// Cast the ray
		hit := rc.CastRay(maze, player.X, player.Y, rayAngle)

		// Calculate wall height on screen
		lineHeight := int(float64(screenHeight) / hit.Distance)
		if lineHeight > screenHeight*2 {
			lineHeight = screenHeight * 2
		}

		// Calculate draw start and end
		drawStart := halfHeight - lineHeight/2
		drawEnd := halfHeight + lineHeight/2

		if drawStart < 0 {
			drawStart = 0
		}
		if drawEnd >= screenHeight {
			drawEnd = screenHeight - 1
		}

		// Draw the wall column
		if hit.HitWall {
			// Draw floor (bottom half, sparse dots for texture)
			for y := drawEnd + 1; y < screenHeight; y++ {
				// Floor gets sparser further from center to create depth
				floorDist := float64(y - halfHeight)
				if int(floorDist)%4 == 0 && x%4 == 0 {
					canvas.SetPixel(x, y)
				}
			}

			// Draw the wall
			for y := drawStart; y <= drawEnd; y++ {
				canvas.SetPixel(x, y)
			}
		}
	}
}

// DepthShade returns a brightness level (0-4) based on distance
// 0 = brightest (closest), 4 = darkest (farthest)
func DepthShade(distance, maxDepth float64) int {
	// Normalize distance to 0-1 range
	normalizedDist := distance / maxDepth
	if normalizedDist > 1.0 {
		normalizedDist = 1.0
	}

	// Map to shade level (0-4)
	shade := int(normalizedDist * 4)
	if shade > 4 {
		shade = 4
	}

	return shade
}

// RenderFrameWithDepth renders the 3D view with depth information for coloring
// Returns a 2D array of depth values for each subcell column
func (rc *Raycaster) RenderFrameWithDepth(canvas *BrailleCanvas, maze *Maze, player *Player) []float64 {
	screenWidth := canvas.GetSubWidth()
	screenHeight := canvas.GetSubHeight()

	depths := make([]float64, screenWidth)
	halfHeight := screenHeight / 2

	// Cast a ray for each column
	for x := 0; x < screenWidth; x++ {
		// Calculate ray angle for this column
		cameraX := 2.0*float64(x)/float64(screenWidth) - 1.0
		rayAngle := player.Angle + cameraX*rc.FOV/2

		// Cast the ray
		hit := rc.CastRay(maze, player.X, player.Y, rayAngle)
		depths[x] = hit.Distance

		// Calculate wall height on screen
		lineHeight := int(float64(screenHeight) / hit.Distance)
		if lineHeight > screenHeight*2 {
			lineHeight = screenHeight * 2
		}

		// Calculate draw start and end
		drawStart := halfHeight - lineHeight/2
		drawEnd := halfHeight + lineHeight/2

		if drawStart < 0 {
			drawStart = 0
		}
		if drawEnd >= screenHeight {
			drawEnd = screenHeight - 1
		}

		// Draw ceiling (sparse texture for depth)
		for y := 0; y < drawStart; y++ {
			ceilDist := float64(halfHeight - y)
			// Sparser pattern for ceiling based on distance
			spacing := 6 + int(ceilDist/20)
			if spacing > 0 && y%spacing == 0 && x%spacing == 0 {
				canvas.SetPixel(x, y)
			}
		}

		// Draw the wall
		if hit.HitWall {
			// Add texture pattern based on side and distance
			shade := DepthShade(hit.Distance, rc.MaxDepth)

			for y := drawStart; y <= drawEnd; y++ {
				// Apply shading - skip some pixels for darker areas
				if shade == 0 || (shade == 1 && (x+y)%2 == 0) || (shade == 2 && (x+y)%3 == 0) || (shade == 3 && (x+y)%4 == 0) || (shade == 4 && (x+y)%5 == 0) {
					// Side shading - horizontal walls are darker
					if hit.Side == 1 && (x+y)%2 == 1 {
						continue // Skip every other pixel for shadow
					}
					canvas.SetPixel(x, y)
				}
			}
		}

		// Draw floor (textured based on distance)
		for y := drawEnd + 1; y < screenHeight; y++ {
			floorDist := float64(y - halfHeight)
			// Floor pattern with perspective
			spacing := 3 + int(floorDist/10)
			if spacing > 0 && y%spacing == 0 && x%(spacing+1) == 0 {
				canvas.SetPixel(x, y)
			}
		}
	}

	return depths
}

// GetColumnDepths returns depth information for each terminal column
// This is used for coloring columns based on distance
func (rc *Raycaster) GetColumnDepths(screenWidth int, maze *Maze, player *Player) []float64 {
	depths := make([]float64, screenWidth)

	for x := 0; x < screenWidth; x++ {
		cameraX := 2.0*float64(x)/float64(screenWidth) - 1.0
		rayAngle := player.Angle + cameraX*rc.FOV/2
		hit := rc.CastRay(maze, player.X, player.Y, rayAngle)
		depths[x] = hit.Distance
	}

	return depths
}
