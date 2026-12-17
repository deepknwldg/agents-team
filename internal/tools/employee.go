package tools

import (
	"ai-dev-team/internal/llm"
	"context"
	"encoding/json"
	"fmt"
)

type Employee struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Position   string `json:"position"`
	Department string `json:"department"`
}

var employees = map[int]Employee{
	1: {
		ID:         1,
		Name:       "Alex",
		Position:   "Backend Developer",
		Department: "Development",
	},
	2: {
		ID:         2,
		Name:       "Max",
		Position:   "Team Lead",
		Department: "Development",
	},
	3: {
		ID:         3,
		Name:       "Anna",
		Position:   "QA Engineer",
		Department: "Testing",
	},
}

type GetEmployeeArgs struct {
	EmployeeID int `json:"employee_id"`
}

func NewGetEmployeeTool() Tool {
	return Tool{
		Definition: llm.ToolDefinition{
			Type: "function",
			Function: llm.FunctionDefinition{
				Name: "get_employee",
				Description: "Получить информацию " +
					"о сотруднике по его ID",
				Parameters: json.RawMessage(`{
					"type": "object",
					"properties": {
						"employee_id": {
							"type": "integer",
							"description": "ID сотрудника"
						}
					},
					"required": ["employee_id"],
					"additionalProperties": false
				}`),
			},
		},

		Handler: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var args GetEmployeeArgs

			if err := json.Unmarshal(raw, &args); err != nil {
				return nil, err
			}

			if args.EmployeeID <= 0 {
				return nil, fmt.Errorf("invalid employee ID")
			}

			employee, exists := employees[args.EmployeeID]

			if !exists {
				return nil, fmt.Errorf("employee %d not found", args.EmployeeID)
			}

			return employee, nil
		},
	}
}
