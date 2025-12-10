package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	mcpserver "github.com/example/project-hub-mcp/internal/mcp"
	"github.com/example/project-hub-mcp/internal/projecthub"
)

func main() {
	projectDir := flag.String("dir", "", "Path to the project directory (default: current directory)")
	flag.Parse()

	// Determine project directory
	dir := *projectDir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			log.Fatalf("Failed to get current directory: %v", err)
		}
	}

	// Initialize project hub from the project directory
	hub, err := projecthub.NewHub(dir)
	if err != nil {
		log.Fatalf("Failed to initialize project hub: %v", err)
	}

	// Create MCP server
	server := mcpserver.NewServer(hub)

	// Setup context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	// Run the server
	if err := server.Run(ctx); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
