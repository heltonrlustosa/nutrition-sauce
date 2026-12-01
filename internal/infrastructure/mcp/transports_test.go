package mcp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRunStdioRejectsNilServerAndCanceledContext(t *testing.T) {
	require.ErrorContains(t, RunStdio(context.Background(), nil), "MCP server is required")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	require.ErrorIs(t, RunStdio(ctx, server), context.Canceled)
}

func TestRunStreamableHTTPValidatesArgumentsBeforeServing(t *testing.T) {
	require.ErrorContains(t, RunStreamableHTTP(context.Background(), nil, "127.0.0.1:8080"), "MCP server is required")

	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	require.ErrorContains(t, RunStreamableHTTP(context.Background(), server, ""), "HTTP listen address is required")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, RunStreamableHTTP(ctx, server, "127.0.0.1:0"), context.Canceled)
}
