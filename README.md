# Maze

A 3D first-person adventure maze game rendered entirely in braille pixels in your terminal.

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go Version](https://img.shields.io/badge/go-1.21+-00ADD8.svg)

## Features

- **3D First-Person View**: Experience procedurally generated mazes from a first-person perspective
- **Braille Pixel Rendering**: High-resolution graphics using Unicode braille characters
- **Physics Engine**: Smooth movement with wall collision detection
- **Progressive Difficulty**: Each round features larger, more complex mazes
- **Beautiful TUI**: Fully terminal-based with color shading for depth

## Screenshots

*Coming soon*

## Installation

### Using Nix (Recommended)

```bash
nix run github:timlinux/maze
```

### From Source

```bash
git clone https://github.com/timlinux/maze.git
cd maze
nix develop  # or ensure Go 1.21+ is installed
make build
./maze
```

## Controls

| Key | Action |
|-----|--------|
| W | Move forward |
| S | Move backward |
| A / Left Arrow | Turn left |
| D / Right Arrow | Turn right |
| Q / E | Strafe left / right |
| Escape | Return to menu |

## How to Play

1. Navigate through the maze from the entrance to find the exit
2. Each completed round generates a larger, more challenging maze
3. Use the 3D view to orient yourself and find your way

## Development

```bash
# Enter development environment
nix develop

# Build
make build

# Run
make run

# Test
make test

# Lint
make lint

# Format
make fmt

# Serve documentation
make docs
```

## Documentation

Full documentation is available at [GitHub Pages](https://timlinux.github.io/maze/).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
