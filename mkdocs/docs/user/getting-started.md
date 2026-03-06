# Getting Started

## Requirements

- A terminal emulator with Unicode support
- Terminal size of at least 80x24 characters (larger recommended)
- True color support recommended for best visual experience

## Installation

### Using Nix (Recommended)

The easiest way to run Maze is using Nix:

```bash
nix run github:timlinux/maze
```

### From Source

1. Clone the repository:
   ```bash
   git clone https://github.com/timlinux/maze.git
   cd maze
   ```

2. Enter the development environment:
   ```bash
   nix develop
   ```

3. Build and run:
   ```bash
   make run
   ```

### Binary Releases

Pre-built binaries are available on the [releases page](https://github.com/timlinux/maze/releases).

## First Run

When you start Maze, you'll see the main menu:

1. **Start Game** - Begin a new game starting at Round 1
2. **Quit** - Exit the game

Use the arrow keys to navigate and Enter to select.

## Your First Maze

1. Select "Start Game" to begin
2. You'll be placed at the entrance of a 7x7 maze
3. Use the controls to navigate toward the exit
4. The exit is marked with a distinct green/cyan color
5. When you reach the exit, you'll advance to the next round

## Tips for Beginners

- Use the minimap in the corner to orient yourself
- Walls that are further away appear darker
- The exit is always at the furthest point from the entrance
- Take your time - there's no time limit!

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
