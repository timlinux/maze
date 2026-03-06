# Maze - 3D Braille Maze Game

Welcome to Maze, a unique 3D first-person adventure game that renders entirely in braille pixels within your terminal.

## Features

- **3D First-Person View**: Navigate through mazes from an immersive first-person perspective
- **Braille Pixel Rendering**: High-resolution graphics using Unicode braille characters
- **Procedural Generation**: Every maze is unique and guaranteed to be solvable
- **Progressive Difficulty**: Each round features a larger, more challenging maze
- **Beautiful TUI**: Fully terminal-based with depth shading and color

## Quick Start

```bash
# Using Nix (recommended)
nix run github:timlinux/maze

# Or from source
git clone https://github.com/timlinux/maze.git
cd maze
nix develop
make run
```

## Screenshots

*Coming soon*

## How It Works

Maze uses a combination of techniques to create a 3D experience in the terminal:

1. **Raycasting**: The classic technique from Wolfenstein 3D, casting rays for each screen column to determine wall distances
2. **Braille Characters**: Each terminal cell displays a 2x4 grid of dots, giving 8x the resolution
3. **Depth Shading**: Walls are colored based on distance for depth perception
4. **Procedural Mazes**: Recursive backtracking ensures every maze has exactly one solution

## Getting Help

- [User Guide](user/getting-started.md) - Learn how to play
- [Developer Guide](dev/architecture.md) - Understand the code
- [GitHub Issues](https://github.com/timlinux/maze/issues) - Report bugs or request features

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
