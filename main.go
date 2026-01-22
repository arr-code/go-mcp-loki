package main

import (
	"fmt"
	"log"
	"mcp-loki-server/internal/loki"
	"mcp-loki-server/internal/mcp"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Loki struct {
		URL        string `yaml:"url"`
		Timeout    string `yaml:"timeout"`
		MaxRetries int    `yaml:"max_retries"`
	} `yaml:"loki"`
	Server struct {
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`
	} `yaml:"server"`
}

func main() {
	log.SetOutput(os.Stderr)
	log.Println("[START] Loki MCP Server")

	// Get config path from env or use default
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}
	log.Printf("[INFO] Loading config from: %s", configPath)

	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("[ERROR] Config: %v", err)
	}
	log.Printf("[OK] Config loaded: %s", config.Loki.URL)

	// Parse timeout
	timeout, err := time.ParseDuration(config.Loki.Timeout)
	if err != nil {
		log.Fatalf("[ERROR] Timeout: %v", err)
	}

	// Create Loki client
	lokiClient := loki.NewClient(config.Loki.URL, timeout, config.Loki.MaxRetries)
	log.Println("[OK] Loki client created")

	// Create MCP server
	mcpServer, err := mcp.NewServer(
		lokiClient,
		config.Server.Name,
		config.Server.Version,
		config.Server.Description,
	)
	if err != nil {
		log.Fatalf("[ERROR] MCP server: %v", err)
	}
	log.Println("[OK] MCP server ready")

	// Start
	log.Println("[READY] Waiting for MCP messages...")
	if err := mcpServer.Start(); err != nil {
		log.Fatalf("[ERROR] Server: %v", err)
	}
}

func loadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}

	// Defaults
	if config.Loki.MaxRetries == 0 {
		config.Loki.MaxRetries = 3
	}

	return &config, nil
}
