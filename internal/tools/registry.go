package tools

import (
	"ai-dev-team/internal/llm"
	"context"
	"encoding/json"
	"fmt"
)

type Handler func(
	ctx context.Context,
	args json.RawMessage,
) (any, error)

type Tool struct {
	Definition llm.ToolDefinition
	Handler    Handler
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(tool Tool) {
	name := tool.Definition.Function.Name
	r.tools[name] = tool
}

func (r *Registry) Definitions() []llm.ToolDefinition {
	result := make([]llm.ToolDefinition, 0, len(r.tools))
	for _, tool := range r.tools {
		result = append(result, tool.Definition)
	}

	return result
}

func (r *Registry) Execute(
	ctx context.Context,
	name string,
	args json.RawMessage,
) (any, error) {
	tool, exists := r.tools[name]

	if !exists {
		return nil, fmt.Errorf(
			"unknown tool: %s",
			name,
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return tool.Handler(ctx, args)
}
