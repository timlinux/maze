# Installation

## System Requirements

- **OS**: Linux, macOS, or Windows
- **Terminal**: Any terminal with Unicode support
- **Go**: Version 1.21 or higher (for building from source)
- **Nix**: For reproducible builds (optional but recommended)

## Installation Methods

### Method 1: Nix (Recommended)

The simplest way to run Maze:

```bash
# Run directly
nix run github:timlinux/maze

# Or install to your profile
nix profile install github:timlinux/maze
```

### Method 2: Pre-built Binaries

Download the latest release for your platform from the [releases page](https://github.com/timlinux/maze/releases).

```bash
# Linux (x86_64)
curl -LO https://github.com/timlinux/maze/releases/latest/download/maze-linux-amd64
chmod +x maze-linux-amd64
./maze-linux-amd64

# macOS (Apple Silicon)
curl -LO https://github.com/timlinux/maze/releases/latest/download/maze-darwin-arm64
chmod +x maze-darwin-arm64
./maze-darwin-arm64

# macOS (Intel)
curl -LO https://github.com/timlinux/maze/releases/latest/download/maze-darwin-amd64
chmod +x maze-darwin-amd64
./maze-darwin-amd64
```

### Method 3: Build from Source

```bash
# Clone the repository
git clone https://github.com/timlinux/maze.git
cd maze

# Option A: Using Nix
nix develop
make build

# Option B: Using Go directly
go build -o maze .
```

## Verifying Installation

Run the version command to verify:

```bash
./maze --version
# Output: Maze v0.1.0
```

## Troubleshooting

### Unicode Characters Not Displaying

Ensure your terminal font supports Unicode braille characters (U+2800-U+28FF). Recommended fonts:

- Hack
- JetBrains Mono
- Fira Code
- DejaVu Sans Mono

### Colors Not Working

Ensure your terminal supports true color (24-bit color). Set the TERM variable if needed:

```bash
export TERM=xterm-256color
```

### Terminal Too Small

Maze requires a minimum terminal size. Resize your terminal or reduce font size.

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
