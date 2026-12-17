package harness

import (
	"ai-dev-team/internal/agent"
	"ai-dev-team/internal/llm"
	"ai-dev-team/internal/tools"
	"context"
	"encoding/json"
	"fmt"
	"log"
)

type Harness struct {
	client   llm.Client
	registry *tools.Registry
}

func New(client llm.Client, registry *tools.Registry) *Harness {
	return &Harness{
		client:   client,
		registry: registry,
	}
}

func (h *Harness) Run(
	ctx context.Context,
	a agent.Agent,
	task string,
) (string, error) {
	messages := []llm.Message{
		{
			Role:    "system",
			Content: a.Instructions,
		},
		{
			Role:    "user",
			Content: task,
		},
	}

	definitions := h.registry.Definitions()
	for step := 0; step < a.MaxSteps; step++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		log.Printf(
			"[%s] Step %d/%d",
			a.Name,
			step+1,
			a.MaxSteps,
		)

		request := llm.Request{
			Model:    a.Model,
			Messages: messages,
			Tools:    definitions,
		}

		if len(definitions) > 0 {
			request.ToolChoice = "auto"
		}

		choice, err := h.client.Chat(ctx, request)

		if err != nil {
			return "", fmt.Errorf(
				"LLM request failed: %w",
				err,
			)
		}

		response := choice.Message

		messages = append(messages, response)

		if len(response.ToolCalls) == 0 {
			if choice.FinishReason != "stop" {
				return "", fmt.Errorf("unexpected finish reason: %s", choice.FinishReason)
			}

			return response.Content, nil
		}

		for _, call := range response.ToolCalls {
			log.Printf(
				"[%s] Tool: %s, Args: %s",
				a.Name,
				call.Function.Name,
				call.Function.Arguments,
			)

			result, err := h.registry.Execute(
				ctx,
				call.Function.Name,
				json.RawMessage(call.Function.Arguments),
			)

			if err != nil {
				result = map[string]string{
					"error": err.Error(),
				}
			}

			data, err := json.Marshal(result)

			if err != nil {
				return "", err
			}

			log.Printf("[%s] Tool result: %s",
				a.Name,
				data,
			)

			messages = append(messages, llm.Message{
				Role:       "tool",
				ToolCallID: call.ID,
				Content:    string(data),
			})
		}
	}

	return "", fmt.Errorf("agent %s exceeded maximum steps", a.Name)
}
