.PHONY: build run-gui run-tui run-term watch clean

# Build the application
build:
	go build -o ./tmp/main .

# Run GUI mode (SSH server)
run-gui: build
	./tmp/main gui ../../tests/ films

# Run TUI mode (direct terminal)
run-tui: build
	./tmp/main tui ../../tests/ films

# Run terminal mode
run-term: build
	./tmp/main term ../../tests/ films

# Watch and rebuild (but don't run - for SSH server)
watch:
	~/go/bin/air

# Clean build artifacts
clean:
	rm -rf ./tmp/main

# Quick rebuild and run
dev-gui: clean build run-gui
