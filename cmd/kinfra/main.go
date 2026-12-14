package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/kylecarey2/kinfra/internal/cli"
	"github.com/kylecarey2/kinfra/internal/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// allow a second signal to terminate if cancellation cannot unwind
	context.AfterFunc(ctx, stop)

	if cmd, err := cli.NewRootCommand().ExecuteContextC(ctx); err != nil {
		logger.Error("Command failed", err)
		logger.Info("Run '" + cmd.CommandPath() + " --help' for usage and options")
		os.Exit(1)
	}
}
