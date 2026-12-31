package agent

import (
	"context"
	"encoding/json"
	"testing"
)

type mockProvider struct {
	responses []LLMResponse
	callCount int
}

func (m *mockProvider) Generate(ctx context.Context, messages []Message, tools []ToolDefinition) (*LLMResponse, error) {
	if m.callCount >= len(m.responses) {
		return &LLMResponse{Content: "Done"}, nil
	}
	resp := m.responses[m.callCount]
	m.callCount++
	return &resp, nil
}

func TestRuntimeExecution(t *testing.T) {
	mockResp := []LLMResponse{
		{
			Content: "Calling test tool",
			ToolCalls: []ToolCall{
				{
					ID:        "t1",
					Name:      "echo_tool",
					Arguments: json.RawMessage(`{"msg": "hello go"}`),
				},
			},
		},
		{
			Content: "Task finished successfully.",
		},
	}

	provider := &mockProvider{responses: mockResp}
	runtime := NewRuntime(provider, 3)

	runtime.RegisterTool(
		ToolDefinition{
			Name:        "echo_tool",
			Description: "Echoes message back",
		},
		func(ctx context.Context, args json.RawMessage) (string, error) {
			var payload struct {
				Msg string `json:"msg"`
			}
			if err := json.Unmarshal(args, &payload); err != nil {
				return "", err
			}
			return "Echo: " + payload.Msg, nil
		},
	},
)

	ans, err := runtime.Run(context.Background(), "Run echo test")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if ans != "Task finished successfully." {
		t.Errorf("unexpected final answer: %s", ans)
	}
}
