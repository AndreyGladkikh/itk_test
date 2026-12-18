package main

import (
	"aglad/itktest/internal/wallet/infra/bootstrap"
	"aglad/itktest/internal/wallet/infra/config"
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	container, cleanup, err := bootstrap.InitializeApi(config.MustLoad())
	if err != nil {
		return fmt.Errorf("init api: %w", err)
	}
	defer cleanup()

	if err := container.HttpServer.Run(ctx); err != nil {
		return fmt.Errorf("http serve: %w", err)
	}

	return nil
}
