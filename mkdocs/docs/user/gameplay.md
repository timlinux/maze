# Gameplay

## Objective

Navigate through the maze from the entrance to the exit. Each round you complete unlocks a larger, more challenging maze.

## Rounds

| Round | Maze Size |
|-------|-----------|
| 1 | 7x7 |
| 2 | 9x9 |
| 3 | 11x11 |
| 4 | 13x13 |
| ... | +2 each round |
| Max | 51x51 |

## The 3D View

The main gameplay area shows a first-person 3D view rendered in braille characters:

- **Walls**: Displayed as vertical lines of braille dots
- **Distance shading**: Near walls are bright, far walls are dark
- **Exit**: Glows with a distinctive cyan/green color
- **Floor**: Textured pattern for depth perception
- **Ceiling**: Sparse dots for perspective

## The Minimap

In the bottom-right corner, a minimap shows your surroundings:

- `#` - Walls
- `.` - Walkable paths
- `S` - Start position
- `E` - Exit
- `>`, `v`, `<`, `^` - Your position and direction

## HUD (Heads-Up Display)

The top bar shows:

- **Round**: Current round number
- **Time**: How long you've been in the current maze
- **Maze Size**: Dimensions of the current maze

## Completing a Round

When you reach the exit:

1. A celebration screen appears
2. Your time for the round is displayed
3. Press Enter to continue to the next round
4. Press Escape to return to the menu

## Strategy Tips

1. **Follow the right wall**: A classic maze-solving technique
2. **Use the minimap**: Get your bearings when lost
3. **Look for the exit glow**: The exit has a distinctive color
4. **Remember dead ends**: Avoid backtracking into them
5. **Use depth shading**: Distant walls help gauge distance

## Difficulty Progression

As you advance through rounds:

- Mazes get larger
- More paths to explore
- More dead ends to avoid
- Longer routes to the exit

The maze generation algorithm ensures every maze is solvable with exactly one path between any two points.

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
