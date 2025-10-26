package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SearchArgs struct {
	Query string `json:"query"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	apiKey := os.Getenv("PERPLEXITY_API_KEY")
	if apiKey == "" {
		log.Fatal("PERPLEXITY_API_KEY environment variable is required")
	}

	client := NewClient(apiKey)

	server := mcp.NewServer(
		&mcp.Implementation{
			Name: "perplexity-search",
		},
		nil,
	)

	tool := &mcp.Tool{
		Name:        "perplexity_search",
		Description: "Search the web using Perplexity AI. Provide one or more search queries.",
	}

	toolHandler := func(ctx context.Context, req *mcp.CallToolRequest, args SearchArgs) (*mcp.CallToolResult, any, error) {
		if args.Query == "" {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: "A query is required."}},
			}, nil, nil
		}

		result, err := client.Search(args.Query)
		if err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Search failed: %v", err)}},
			}, nil, nil
		}

		resultJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to format result: %v", err)}},
			}, nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(resultJSON)}},
		}, result, nil
	}

	mcp.AddTool(server, tool, toolHandler)

	ctx := context.Background()
	t := &mcp.StdioTransport{}
	if _, err := server.Connect(ctx, t, nil); err != nil {
		log.Fatalf("Server connection error: %v", err)
	}

	select {}
}
