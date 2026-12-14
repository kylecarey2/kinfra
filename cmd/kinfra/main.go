package main

import (
	"os"

	"github.com/kylecarey2/kinfra/internal/cli"
	"github.com/kylecarey2/kinfra/internal/logger"
)

func main() {
	if cmd, err := cli.NewRootCommand().ExecuteC(); err != nil {
		logger.Error("Command failed", err)
		logger.Info("Run '" + cmd.CommandPath() + " --help' for usage and options")
		os.Exit(1)
	}
}
