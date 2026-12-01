package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	applicationfood "nutrition-sauce-server/internal/application/food"
	"nutrition-sauce-server/internal/config"
	"nutrition-sauce-server/internal/infrastructure/data"
	mcptransport "nutrition-sauce-server/internal/infrastructure/mcp"
)

const (
	serverName    = "nutrition-sauce"
	serverVersion = "0.1.0"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", serverName, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	repository, err := data.NewJSONRepository(settings.DatasetPath)
	if err != nil {
		return fmt.Errorf("load food catalog: %w", err)
	}
	catalog := applicationfood.NewCatalog(repository)
	server := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, nil)
	mcptransport.RegisterFoodTools(server, catalog)

	if err := runTransport(ctx, server, settings); err != nil {
		if ctx.Err() != nil && errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
	return nil
}

func runTransport(ctx context.Context, server *mcp.Server, settings config.Config) error {
	switch settings.Transport {
	case config.TransportStdio:
		return mcptransport.RunStdio(ctx, server)
	case config.TransportStreamableHTTP:
		return mcptransport.RunStreamableHTTP(ctx, server, settings.HTTPAddress)
	default:
		return fmt.Errorf("unsupported MCP transport %q", settings.Transport)
	}
}
