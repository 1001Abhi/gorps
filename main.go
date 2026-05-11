// Command gorps is a small Rock-Paper-Scissors desktop app for macOS,
// Linux, and Windows. Running it with no arguments opens the game window.
package main

import (
	"fmt"
	"os"

	"github.com/1001Abhi/gorps/internal/gui"
)

// version is overridden at build time via -ldflags "-X main.version=..."
var version = "dev"

const helpText = `gorps — Rock Paper Scissors desktop app

Usage:
  gorps                Start the game (opens a window)
  gorps -h, --help     Show this help
  gorps -v, --version  Show version
`

func main() {
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-h", "--help":
			fmt.Print(helpText)
			return
		case "-v", "--version":
			fmt.Println("gorps", version)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown argument %q\n\n%s", arg, helpText)
			os.Exit(2)
		}
	}

	gui.New().Run()
}
