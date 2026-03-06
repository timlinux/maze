# Contributing

Thank you for your interest in contributing to Maze! This guide will help you get started.

## Getting Started

1. Fork the repository on GitHub
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/maze.git
   cd maze
   ```
3. Enter the development environment:
   ```bash
   nix develop
   ```

## Development Workflow

### Creating a Branch

```bash
git checkout -b feature/your-feature-name
```

Branch naming conventions:
- `feature/` - New features
- `fix/` - Bug fixes
- `docs/` - Documentation changes
- `refactor/` - Code refactoring

### Making Changes

1. Make your changes
2. Ensure code compiles: `make build`
3. Run tests: `make test`
4. Run linter: `make lint`
5. Format code: `make fmt`

### Commit Messages

Follow conventional commits:

```
type(scope): short description

Longer description if needed.

Closes #123
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

Example:
```
feat(maze): add difficulty settings

Allow players to choose starting maze size.

Closes #42
```

### Pull Requests

1. Push your branch:
   ```bash
   git push origin feature/your-feature-name
   ```

2. Create a Pull Request on GitHub

3. PR description should include:
   - What changes were made
   - Why the changes were made
   - How to test the changes

## Code Style

### Go Code

- Follow standard Go conventions
- Use `gofmt` for formatting
- Run `golangci-lint` before committing
- Add comments for exported functions

### Documentation

- Update SPECIFICATION.md for new features
- Update PACKAGES.md for new packages
- Add user documentation for user-facing changes

## Testing

### Writing Tests

```go
func TestMazeGeneration(t *testing.T) {
    maze := GenerateMaze(7, 7)

    // Test maze is solvable
    if !maze.IsSolvable() {
        t.Error("Maze should be solvable")
    }
}
```

### Running Tests

```bash
# All tests
make test

# Specific package
go test ./frontend/...

# With coverage
go test -cover ./...
```

## Reporting Issues

### Bug Reports

Include:
- Maze version (`maze --version`)
- Operating system
- Terminal emulator
- Steps to reproduce
- Expected vs actual behavior

### Feature Requests

Include:
- Clear description of the feature
- Use case / motivation
- Possible implementation approach

## Code of Conduct

Be respectful, inclusive, and constructive in all interactions.

## Questions?

- Open an issue for questions
- Check existing issues first
- Join discussions in pull requests

---

Made with :heart: by [Kartoza](https://kartoza.com) | [Donate!](https://github.com/sponsors/timlinux) | [GitHub](https://github.com/timlinux/maze)
