package loki

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// LogEntry represents a single log entry from Loki
type LogEntry struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"` // [timestamp, log_line]
}

// QueryResult represents the result of a Loki query
type QueryResult struct {
	Status string     `json:"status"`
	Data   ResultData `json:"data"`
}

// ResultData contains the actual query data
type ResultData struct {
	ResultType string      `json:"resultType"`
	Result     []StreamSet `json:"result"`
	Stats      interface{} `json:"stats,omitempty"`
}

// StreamSet represents a set of streams from Loki
type StreamSet struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

// RangeQueryResponse represents response from range query
type RangeQueryResponse struct {
	Status string       `json:"status"`
	Data   RangeData    `json:"data"`
}

// RangeData contains range query results
type RangeData struct {
	ResultType string      `json:"resultType"`
	Result     []StreamSet `json:"result"`
	Stats      interface{} `json:"stats,omitempty"`
}

// Client handles communication with Loki API
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	MaxRetries int
}

// NewClient creates a new Loki client
func NewClient(baseURL string, timeout time.Duration, maxRetries int) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
		MaxRetries: maxRetries,
	}
}

// QueryRange executes a range query against Loki
func (c *Client) QueryRange(query, start, end string, limit int) (*RangeQueryResponse, error) {
	endpoint := fmt.Sprintf("%s/loki/api/v1/query_range", c.BaseURL)
	
	params := url.Values{}
	params.Set("query", query)
	params.Set("start", start)
	params.Set("end", end)
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}

		resp, err := c.HTTPClient.Get(fullURL)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			lastErr = fmt.Errorf("loki API error: %d - %s", resp.StatusCode, string(body))
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				// Don't retry on client errors
				break
			}
			continue
		}

		var result RangeQueryResponse
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			lastErr = err
			continue
		}

		return &result, nil
	}

	return nil, fmt.Errorf("failed after %d retries: %w", c.MaxRetries, lastErr)
}

// InstantQuery executes an instant query against Loki
func (c *Client) InstantQuery(query, queryTime string, limit int) (*QueryResult, error) {
	endpoint := fmt.Sprintf("%s/loki/api/v1/query", c.BaseURL)
	
	params := url.Values{}
	params.Set("query", query)
	if queryTime != "" {
		params.Set("time", queryTime)
	}
	if limit > 0 {
		params.Set("limit", fmt.Sprintf("%d", limit))
	}

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}

		resp, err := c.HTTPClient.Get(fullURL)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			lastErr = fmt.Errorf("loki API error: %d - %s", resp.StatusCode, string(body))
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				// Don't retry on client errors
				break
			}
			continue
		}

		var result QueryResult
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			lastErr = err
			continue
		}

		return &result, nil
	}

	return nil, fmt.Errorf("failed after %d retries: %w", c.MaxRetries, lastErr)
}

// ParseLogEntries converts StreamSet to LogEntry slice
func ParseLogEntries(streamSets []StreamSet) []LogEntry {
	var entries []LogEntry
	for _, streamSet := range streamSets {
		entry := LogEntry{
			Stream: streamSet.Stream,
			Values: streamSet.Values,
		}
		entries = append(entries, entry)
	}
	return entries
}
