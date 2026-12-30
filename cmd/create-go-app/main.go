package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dre1080/create-go-app/internal/cli"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return cli.Execute(ctx)
}
