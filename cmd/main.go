package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/autoscout/goagentcore/pkg/agent"
	"github.com/autoscout/goagentcore/pkg/provider"
)

func main() {
	useLive := flag.Bool("live", false, "Use live Gemini API (requires GEMINI_API_KEY)")
	flag.Parse()

	ctx := context.Background()

	var llmProvider agent.LLMProvider

	if *useLive && os.Getenv("GEMINI_API_KEY") != "" {
		fmt.Println("[Info] Initializing with live Gemini Provider...")
		llmProvider = provider.NewGeminiProvider("gemini-1.5-flash")
	} else {
		if *useLive {
			fmt.Println("[Warning] --live flag specified but GEMINI_API_KEY is missing. Falling back to fixtures.")
		}
		fmt.Println("[Info] Initializing with offline Fixture Provider (Zero API Keys required)...")
		llmProvider = provider.NewFixtureProvider(provider.LoadStandardFixtures())
	}

	runtime := agent.NewRuntime(llmProvider, 5)

	// Register tools
	runtime.RegisterTool(
		agent.ToolDefinition{
			Name:        "check_system_health",
			Description: "Returns cluster and disk health metrics",
			Parameters:  json.RawMessage(`{"type": "object", "properties": {}}`),
		},
		func(ctx context.Context, args json.RawMessage) (string, error) {
			fmt.Println("[Tool Execution] -> check_system_health()")
			return `{"status": "degraded", "disk_usage_pct": 94.5, "active_nodes": 12}`, nil
		},
	)

	runtime.RegisterTool(
		agent.ToolDefinition{
			Name:        "fetch_logs",
			Description: "Fetches recent service logs",
			Parameters: json.RawMessage(`{
				"type": "object",
				"properties": {
					"service": {"type": "string"},
					"lines": {"type": "integer"}
				},
				"required": ["service", "lines"]
			}`),
		},
		func(ctx context.Context, args json.RawMessage) (string, error) {
			fmt.Printf("[Tool Execution] -> fetch_logs(args: %s)\n", string(args))
			return `[WARN] 2023-10-25T12:00:00Z Cache partition /tmp/cache near full. Eviction stalled.`, nil
		},
	)

	prompt := "Run a complete system diagnostic, check logs if necessary, and report your final conclusion."
	fmt.Printf("\n--- Starting Agent Execution ---\nPrompt: %s\n\n", prompt)

	finalAnswer, err := runtime.Run(ctx, prompt)
	if err != nil {
		log.Fatalf("Agent execution failed: %v", err)
	}

	fmt.Printf("\n--- Agent Execution Completed ---\nFinal Answer:\n%s\n", finalAnswer)
}
