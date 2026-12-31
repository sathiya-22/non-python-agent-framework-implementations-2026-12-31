package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/autoscout/goagentcore/pkg/agent"
)

type FixtureProvider struct {
	mu       sync.Mutex
	step     int
	responses []agent.LLMResponse
}

func NewFixtureProvider(responses []agent.LLMResponse) *FixtureProvider {
	return &FixtureProvider{
		responses: responses,
		step:      0,
	}
}

func (f *FixtureProvider) Generate(ctx context.Context, messages []agent.Message, tools []agent.ToolDefinition) (*agent.LLMResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.step >= len(f.responses) {
		return &agent.LLMResponse{
			Content: "Task completed based on available fixture traces.",
		}, nil
	}

	resp := f.responses[f.step]
	f.step++
	return &resp, nil
}

func LoadStandardFixtures() []agent.LLMResponse {
	return []agent.LLMResponse{
		{
			Content: "I need to check the system health status to diagnose the issue.",
			ToolCalls: []agent.ToolCall{
				{
					ID:        "call_1",
					Name:      "check_system_health",
					Arguments: json.RawMessage(`{}`),
				},
			},
		},
		{
			Content: "System health check returned a disk warning. I will now fetch the latest service logs.",
			ToolCalls: []agent.ToolCall{
				{
					ID:        "call_2",
					Name:      "fetch_logs",
					Arguments: json.RawMessage(`{"lines": 50, "service": "storage-daemon"}`),
				},
			},
		},
		{
			Content: "The logs indicate a temporary cache accumulation. I have successfully analyzed the problem. Recommendation: Clear the /tmp/cache directory to restore normal operations.",
		},
	}
}
