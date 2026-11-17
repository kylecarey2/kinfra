package main

import (
	"os"

	"github.com/kylecarey2/kinfra/internal/cli"
	"github.com/kylecarey2/kinfra/internal/logger"
)

func main() {
	if err := cli.NewRootCommand().Execute(); err != nil {
		logger.Error("Command failed", err)
		os.Exit(1)
	}
}
