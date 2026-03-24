package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/prashantkoirala465/luminux/internal/app"
	"github.com/prashantkoirala465/luminux/internal/config"
	"github.com/prashantkoirala465/luminux/internal/system"
)

var debug = flag.Bool("debug", false, "Enable debug logging to ~/.config/luminux/debug.log")

func main() {
	flag.Parse()

	cfg, err := config.NewManager()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	system.InitDebugLog(*debug)

	m := app.New(cfg)
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
