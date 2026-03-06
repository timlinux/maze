package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/timlinux/maze/frontend"
)

const (
	version = "0.1.0"
)

func main() {
	// Command-line flags
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("Maze v%s\n", version)
		os.Exit(0)
	}

	// Run the game
	runGame()
}

// runGame runs the terminal UI game
func runGame() {
	ui, err := frontend.NewUI()
	if err != nil {
		log.Fatalf("Failed to create UI: %v", err)
	}
	defer ui.Close()

	if err := ui.Run(); err != nil {
		log.Fatalf("Error running game: %v", err)
	}
}
