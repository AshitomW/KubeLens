package main

import (
	"os"

	"github.com/AshitomW/KubeLens/cmd/kubelens/commands"
	"github.com/AshitomW/KubeLens/internal/cli"
)

func main() {
	root, opts := commands.NewRootCommand()
	if err := root.Execute(); err != nil {
		cli.PrintError(os.Stderr, err, opts.Debug)
		os.Exit(cli.ExitCodeForError(err))
	}
}

