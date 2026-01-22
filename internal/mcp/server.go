package mcp

import (
	"mcp-loki-server/internal/loki"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type Server struct {
	mcpServer   *server.MCPServer
	toolHandler *ToolHandler
}

func NewServer(client *loki.Client, name, version, description string) (*Server, error) {
	mcpServer := server.NewMCPServer(name, version)
	toolHandler := NewToolHandler(client)

	// Tool 1: Full query
	queryTool := mcp.NewTool("query_logs",
		mcp.WithDescription("Execute a LogQL query against Loki. Supports range and instant queries."),
		mcp.WithString("query", mcp.Required(), mcp.Description("LogQL query string")),
		mcp.WithString("query_type", mcp.Description("Type: 'range' or 'instant'")),
		mcp.WithString("start", mcp.Description("Start time for range queries")),
		mcp.WithString("end", mcp.Description("End time for range queries")),
		mcp.WithString("time", mcp.Description("Time for instant queries")),
		mcp.WithNumber("limit", mcp.Description("Max entries to return")),
	)

	// Tool 2: Quick check
	quickCheckTool := mcp.NewTool("quick_check",
		mcp.WithDescription("Quick health check: count total logs, errors, and warnings in last N minutes. Fast, no deep analysis."),
		mcp.WithString("time_range", mcp.Description("Time range to check (e.g., '5m', '1h', '30m'). Default: 5m")),
	)

	mcpServer.AddTool(queryTool, toolHandler.HandleToolCall)
	mcpServer.AddTool(quickCheckTool, toolHandler.HandleQuickCheck)

	return &Server{
		mcpServer:   mcpServer,
		toolHandler: toolHandler,
	}, nil
}

func (s *Server) Start() error {
	return server.ServeStdio(s.mcpServer)
}

func (s *Server) GetServer() *server.MCPServer {
	return s.mcpServer
}
