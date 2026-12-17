package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OpenAIClient struct {
	baseUrl    string
	apiKey     string
	httpClient *http.Client
}

func NewOpenAIClient(baseUrl, apiKey string) *OpenAIClient {
	return &OpenAIClient{
		baseUrl: strings.TrimRight(baseUrl, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *OpenAIClient) Chat(ctx context.Context, request Request) (Choice, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return Choice{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseUrl+"/chat/completions", bytes.NewReader(body))

	if err != nil {
		return Choice{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Choice{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {

		data, _ := io.ReadAll(
			io.LimitReader(resp.Body, 4096),
		)

		return Choice{}, fmt.Errorf("LLM API error: %d: %s",
			resp.StatusCode,
			data)
	}

	var result Response

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return Choice{}, err
	}

	if len(result.Choices) == 0 {
		return Choice{}, fmt.Errorf("empty LLM response")
	}

	return result.Choices[0], nil
}
