/* Package main starts the macOS TUI development preview. */
package main

import (
	"fmt"
	"os"

	"github.com/Zts0hg/vulpine/internal/tuipreview"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tui-preview:", err)
		os.Exit(1)
	}
}

func run(args []string) error { return tuipreview.Run(args) }
