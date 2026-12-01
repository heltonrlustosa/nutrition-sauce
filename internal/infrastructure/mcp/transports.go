package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	streamableHTTPEndpoint = "/mcp"
	shutdownTimeout        = 5 * time.Second
)

// RunStdio serves the MCP server over stdin and stdout until the context ends.
func RunStdio(ctx context.Context, server *mcpsdk.Server) error {
	if server == nil {
		return errors.New("MCP server is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := server.Run(ctx, &mcpsdk.StdioTransport{}); err != nil {
		return fmt.Errorf("run MCP stdio transport: %w", err)
	}
	return nil
}

// RunStreamableHTTP serves the MCP server at /mcp until the context ends.
func RunStreamableHTTP(ctx context.Context, server *mcpsdk.Server, address string) error {
	if server == nil {
		return errors.New("MCP server is required")
	}
	if address == "" {
		return errors.New("HTTP listen address is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	handler := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server {
		return server
	}, nil)
	mux := http.NewServeMux()
	mux.Handle(streamableHTTPEndpoint, handler)

	httpServer := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve MCP Streamable HTTP on %s: %w", address, err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var shutdownErr error
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		shutdownErr = fmt.Errorf("shut down MCP Streamable HTTP server: %w", err)
		if closeErr := httpServer.Close(); closeErr != nil {
			shutdownErr = errors.Join(shutdownErr, fmt.Errorf("close MCP Streamable HTTP server: %w", closeErr))
		}
	}

	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		shutdownErr = errors.Join(shutdownErr, fmt.Errorf("serve MCP Streamable HTTP on %s: %w", address, err))
	}
	return shutdownErr
}
