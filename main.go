package main

import (
	"ai-dev-team/internal/agent"
	"ai-dev-team/internal/harness"
	"ai-dev-team/internal/llm"
	"ai-dev-team/internal/tools"
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	log.SetFlags(0)

	apiKey := os.Getenv("OPENAI_API_KEY")
	baseURL := os.Getenv("LLM_BASE_URL")

	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	model := os.Getenv("LLM_MODEL")
	if model == "" {
		model = "gpt-4.1-mini"
	}

	if baseURL == "https://api.openai.com/v1" && apiKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Minute,
	)

	defer cancel()

	// Infrastructure
	client := llm.NewOpenAIClient(
		baseURL,
		apiKey,
	)

	// Tools
	registry := tools.NewRegistry()
	registry.Register(tools.NewGetEmployeeTool())

	// Runtime
	runtime := harness.New(client, registry)

	// Agent
	assistant := agent.Agent{
		Name:  "EmployeeAssistant",
		Model: model,
		Instructions: `
			Ты помощник по работе с сотрудниками.
			Для получения сведений о сотрудниках обязательно используй доступный инструмент get_employee.
			Вызывай инструмент через механизм tool calls, а не описывай его вызов JSON-текстом.
			Не выдумывай сведения; сравнивай данные только по результатам инструмента.
			Отвечай на русском языке.
		`,
		MaxSteps: 10,
	}

	task := `
		Получи информацию о сотрудниках с ID 1, 2 и 3.
		Сравни их должности и подразделения.
	`

	result, err := runtime.Run(
		ctx,
		assistant,
		task,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n=== RESULT ===")
	fmt.Println(result)
}
