# Media Storage Handler

A terminal user interface (TUI) application for scanning directories, managing file metadata, and backing up files to local storage devices.

## Features

- **Full-screen TUI** with three-pane layout (Profiles, Files, Details)
- **Profile Management** - Create and manage scan profiles
- **File Browser** - Navigate directories with detailed metadata
- **Backup Support** - Copy files to local/external drives and network directories
- **80s-style Interface** - Glimmer color palette with vibrant, retro aesthetics

## Requirements

- Go 1.21 or higher
- Linux terminal or SSH session
- Terminal with full-screen support

## Installation

```bash
cd src/media-storage-handler
make deps
make build
```

## Usage

```bash
make run
```

### Keybindings

- **F1** - Focus Profiles pane
- **F2** - Focus Files pane
- **F3** - Focus Details pane
- **↑/↓ or k/j** - Navigate lists
- **Space** - Select/deselect items
- **Tab** - Sort columns (in file view)
- **Enter** - Confirm/open
- **ESC** - Quit application

## Project Structure

```
src/media-storage-handler/
├── main.go                # Entry point
├── ui/
│   └── ui.go              # TUI implementation
├── scanner/
│   └── scanner.go         # Directory scanning logic
├── backup/
│   └── backup.go          # File backup operations
├── models/
│   └── fileinfo.go        # Data structures
└── utils/
    └── helpers.go         # Utility functions
```

## Development

```bash
# Format code
make fmt

# Run tests
make test

# Clean build artifacts
make clean
```

## License

MIT
