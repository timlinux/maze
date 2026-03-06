# Configuration

## Command Line Options

```bash
maze [options]

Options:
  --version    Show version and exit
  --help       Show help message
```

## Environment Variables

Currently, Maze does not use environment variables for configuration. All settings are determined at compile time.

## Game Parameters

The following parameters are set in the code and can be modified by rebuilding:

### Movement (frontend/types.go)
```go
Speed:     0.1    // Movement speed
TurnSpeed: 0.1    // Rotation speed
```

### Maze Generation (frontend/maze.go)
```go
baseSize: 7       // Starting maze size
increment: 2      // Size increase per round
maxSize: 51       // Maximum maze size
```

### Rendering (frontend/raycaster.go)
```go
FOV:       π/3    // Field of view (60 degrees)
MaxDepth:  20.0   // Maximum render distance
```

## Future Configuration

Planned configuration options for future versions:

- [ ] Config file support (~/.config/maze/config.yaml)
- [ ] Adjustable movement speed
- [ ] Custom starting maze size
- [ ] Color theme selection
- [ ] Sound on/off toggle

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
