package harness

import (
	"ai-dev-team/internal/agent"
	"ai-dev-team/internal/llm"
	"ai-dev-team/internal/tools"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"regexp"
	"strings"
)

var textToolCallBlock = regexp.MustCompile(`(?s)<function-call>\s*(.*?)\s*</function-call>`)

type textToolCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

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
			if step == 0 {
				request.ToolChoice = "required"
			}
		}

		choice, err := h.client.Chat(ctx, request)

		if err != nil {
			return "", fmt.Errorf(
				"LLM request failed: %w",
				err,
			)
		}

		response := choice.Message
		if len(response.ToolCalls) == 0 {
			response.ToolCalls = parseTextToolCalls(response.Content)
			if len(response.ToolCalls) > 0 {
				response.Content = ""
			} else if step == 0 && len(definitions) > 0 {
				return "", fmt.Errorf("model did not return a usable tool call; response: %s", response.Content)
			}
		}

		messages = append(messages, response)

		if len(response.ToolCalls) == 0 {
			if choice.FinishReason != "stop" {
				return "", fmt.Errorf("unexpected finish reason: %s", choice.FinishReason)
			}

			return response.Content, nil
		}

		for _, call := range response.ToolCalls {
			log.Printf(
				"Tool: %s\nArgs: %s",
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

			log.Printf("Result: %s",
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

func parseTextToolCalls(content string) []llm.ToolCall {
	content = html.UnescapeString(content)
	var calls []textToolCall
	for _, match := range textToolCallBlock.FindAllStringSubmatch(content, -1) {
		var call textToolCall
		if err := json.Unmarshal([]byte(match[1]), &call); err == nil && call.Name != "" && len(call.Arguments) > 0 {
			calls = append(calls, call)
		}
	}

	if len(calls) == 0 {
		start := strings.Index(content, "[")
		end := strings.LastIndex(content, "]")
		if start >= 0 && end > start {
			_ = json.Unmarshal([]byte(content[start:end+1]), &calls)
		}
	}

	result := make([]llm.ToolCall, 0, len(calls))
	for i, call := range calls {
		if call.Name == "" || len(call.Arguments) == 0 || !json.Valid(call.Arguments) {
			continue
		}
		result = append(result, llm.ToolCall{
			ID:   fmt.Sprintf("text-call-%d", i+1),
			Type: "function",
			Function: llm.FunctionCall{
				Name:      call.Name,
				Arguments: string(call.Arguments),
			},
		})
	}
	return result
}
