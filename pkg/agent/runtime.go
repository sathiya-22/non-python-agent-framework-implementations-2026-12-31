package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

type Runtime struct {
	provider LLMProvider
	tools    map[string]ToolHandler
	defs     []ToolDefinition
	maxSteps int
}

func NewRuntime(provider LLMProvider, maxSteps int) *Runtime {
	return &Runtime{
		provider: provider,
		tools:    make(map[string]ToolHandler),
		defs:     []ToolDefinition{},
		maxSteps: maxSteps,
	}
}

func (r *Runtime) RegisterTool(def ToolDefinition, handler ToolHandler) {
	r.tools[def.Name] = handler
	r.defs = append(r.defs, def)
}

func (r *Runtime) Run(ctx context.Context, initialPrompt string) (string, error) {
	messages := []Message{
		{Role: RoleSystem, Content: "You are an autonomous systems assistant capable of calling tools to diagnose and resolve tasks."},
		{Role: RoleUser, Content: initialPrompt},
	}

	for step := 0; step < r.maxSteps; step++ {
		resp, err := r.provider.Generate(ctx, messages, r.defs)
		if err != nil {
			return "", fmt.Errorf("LLM generation failed at step %d: %w", step, err)
		}

		if len(resp.ToolCalls) == 0 {
			return resp.Content, nil
		}

		// Append assistant response with tool calls
		messages = append(messages, Message{
			Role:      RoleAssistant,
			Content:   resp.Content,
			ToolCalls: resp.ToolCalls,
		})

		// Execute tool calls
		for _, tc := range resp.ToolCalls {
			handler, exists := r.tools[tc.Name]
			var resultStr string
			var execErr string

			if !exists {
				execErr = fmt.Sprintf("tool %s not found", tc.Name)
			} else {
				res, err := handler(ctx, tc.Arguments)
				if err != nil {
					execErr = err.Error()
				} else {
					resultStr = res
				}
			}

			toolResult := ToolResult{
				ToolCallID: tc.ID,
				Output:     resultStr,
				Error:      execErr,
			}

			messages = append(messages, Message{
				Role:       RoleTool,
				Content:    resultStr,
				ToolResult: &toolResult,
			})
		}
	}

	return "", fmt.Errorf("agent exceeded maximum execution steps (%d)", r.maxSteps)
}
