package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mcp-loki-server/internal/loki"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// ToolHandler handles MCP tool calls
type ToolHandler struct {
	lokiClient *loki.Client
}

// NewToolHandler creates a new tool handler
func NewToolHandler(client *loki.Client) *ToolHandler {
	return &ToolHandler{
		lokiClient: client,
	}
}

// sanitizeQuery adds filters to exclude varlogs
func sanitizeQuery(query string) string {
	if strings.Contains(query, "{") {
		query = strings.TrimSpace(query)
		if strings.Contains(query, "}") {
			query = strings.Replace(query, "}", `, job!="varlogs"}`, 1)
		}
	} else {
		query = `{job!="varlogs"}` + " " + query
	}

	log.Printf("[SANITIZED] Query: %s", query)
	return query
}

// HandleToolCall processes tool call requests
func (h *ToolHandler) HandleToolCall(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Printf("[TOOL CALLED] query_logs")
	log.Printf("[ARGS] %+v", req.Params.Arguments)

	query, err := req.RequireString("query")
	if err != nil {
		log.Printf("[ERROR] Missing query: %v", err)
		return nil, fmt.Errorf("query required: %w", err)
	}

	query = sanitizeQuery(query)
	queryType := mcp.ParseString(req, "query_type", "range")
	limit := mcp.ParseInt(req, "limit", 100)

	log.Printf("[QUERY] Type=%s, Query=%s, Limit=%d", queryType, query, limit)

	var result interface{}

	if queryType == "instant" {
		queryTime := mcp.ParseString(req, "time", "now")
		queryResult, err := h.lokiClient.InstantQuery(query, queryTime, limit)
		if err != nil {
			log.Printf("[ERROR] Instant query failed: %v", err)
			return mcp.NewToolResultText(fmt.Sprintf("Error: %v", err)), nil
		}

		log.Printf("[SUCCESS] Instant query: %d results", len(queryResult.Data.Result))
		result = map[string]interface{}{
			"status":      queryResult.Status,
			"result_type": queryResult.Data.ResultType,
			"results":     queryResult.Data.Result,
			"stats":       queryResult.Data.Stats,
		}
	} else {
		start := mcp.ParseString(req, "start", "")
		if start == "" {
			return nil, fmt.Errorf("start required for range queries")
		}

		end := mcp.ParseString(req, "end", "now")
		rangeResult, err := h.lokiClient.QueryRange(query, start, end, limit)
		if err != nil {
			log.Printf("[ERROR] Range query failed: %v", err)
			return mcp.NewToolResultText(fmt.Sprintf("Error: %v", err)), nil
		}

		log.Printf("[SUCCESS] Range query: %d results", len(rangeResult.Data.Result))
		result = map[string]interface{}{
			"status":      rangeResult.Status,
			"result_type": rangeResult.Data.ResultType,
			"results":     rangeResult.Data.Result,
			"stats":       rangeResult.Data.Stats,
		}
	}

	resultJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return mcp.NewToolResultText(fmt.Sprintf("Marshal error: %v", err)), nil
	}

	return mcp.NewToolResultText(string(resultJSON)), nil
}

// HandleQuickCheck performs a quick health check
func (h *ToolHandler) HandleQuickCheck(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Printf("[TOOL CALLED] quick_check")

	timeRange := mcp.ParseString(req, "time_range", "5m")

	// Convert time range to seconds
	var seconds int64
	switch {
	case strings.HasSuffix(timeRange, "m"):
		fmt.Sscanf(timeRange, "%dm", &seconds)
		seconds *= 60
	case strings.HasSuffix(timeRange, "h"):
		fmt.Sscanf(timeRange, "%dh", &seconds)
		seconds *= 3600
	default:
		seconds = 300 // default 5 minutes
	}

	end := "now"
	start := fmt.Sprintf("%d", seconds)

	// Quick queries
	queries := map[string]string{
		"total_logs": `{job!="varlogs"}`,
		"errors":     `{job!="varlogs"} |= "ERROR"`,
		"warnings":   `{job!="varlogs"} |= "WARN"`,
	}

	summary := make(map[string]interface{})

	for name, query := range queries {
		result, err := h.lokiClient.QueryRange(query, start, end, 1000)
		if err != nil {
			log.Printf("[WARN] Quick check query '%s' failed: %v", name, err)
			summary[name] = "unavailable"
			continue
		}

		count := 0
		for _, stream := range result.Data.Result {
			count += len(stream.Values)
		}
		summary[name] = count
	}

	summary["time_range"] = timeRange
	summary["status"] = "ok"

	resultJSON, _ := json.MarshalIndent(summary, "", "  ")
	return mcp.NewToolResultText(string(resultJSON)), nil
}
