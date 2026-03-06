# Building

## Prerequisites

- Go 1.21 or higher
- Nix (recommended for reproducible builds)

## Development Environment

### Using Nix (Recommended)

```bash
# Enter development shell
nix develop

# This provides:
# - Go compiler and tools
# - gopls (language server)
# - golangci-lint
# - mkdocs with material theme
```

### Manual Setup

Install Go 1.21+ from [go.dev](https://go.dev/dl/).

## Building

### Quick Build

```bash
make build
```

### Development Build

```bash
# Build and run
make run

# Or separately
make build
./maze
```

### Release Build

```bash
# Using Nix
nix build

# Binary will be at ./result/bin/maze
```

## Testing

```bash
# Run all tests
make test

# Or with verbose output
go test -v ./...
```

## Linting

```bash
# Run linter
make lint

# Or directly
golangci-lint run
```

## Formatting

```bash
# Format code
make fmt
```

## Documentation

```bash
# Serve documentation locally
make docs

# Build static documentation
make docs-build
```

## Project Structure

```
maze/
├── main.go              # Entry point
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── Makefile             # Build automation
├── flake.nix            # Nix development environment
├── frontend/            # Game frontend package
│   ├── braille.go       # Braille rendering
│   ├── maze.go          # Maze generation
│   ├── raycaster.go     # 3D rendering
│   ├── styles.go        # Colors/styles
│   ├── types.go         # Type definitions
│   ├── ui.go            # Main UI
│   ├── ui_input.go      # Input handling
│   └── ui_screen_*.go   # Screen renderers
├── mkdocs/              # Documentation
│   ├── mkdocs.yml       # MkDocs configuration
│   └── docs/            # Documentation source
├── .github/             # GitHub configuration
│   └── workflows/       # CI/CD pipelines
├── SPECIFICATION.md     # Technical specification
├── PACKAGES.md          # Package documentation
└── README.md            # Project readme
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Compile the binary |
| `make run` | Build and run |
| `make test` | Run tests |
| `make lint` | Run linter |
| `make fmt` | Format code |
| `make clean` | Remove build artifacts |
| `make deps` | Download dependencies |
| `make docs` | Serve documentation |
| `make docs-build` | Build documentation |

## Nix Commands

| Command | Description |
|---------|-------------|
| `nix develop` | Enter development shell |
| `nix build` | Build the package |
| `nix run` | Run the game |
| `nix run .#docs` | Serve documentation |
| `nix run .#lint` | Run linter |
| `nix run .#test` | Run tests |

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
