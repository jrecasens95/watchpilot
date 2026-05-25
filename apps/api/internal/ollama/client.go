package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const defaultTimeout = 45 * time.Second

type Client struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Status struct {
	Available bool     `json:"available"`
	URL       string   `json:"url"`
	Model     string   `json:"model"`
	Models    []string `json:"models"`
	Error     string   `json:"error,omitempty"`
}

func NewClient(baseURL string, model string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

func (c *Client) Model() string {
	return c.model
}

func (c *Client) Generate(prompt string) (string, error) {
	var response struct {
		Response string `json:"response"`
	}
	if err := c.postJSON(context.Background(), "/api/generate", map[string]any{
		"model":  c.model,
		"prompt": prompt,
		"stream": false,
	}, &response); err != nil {
		return "", err
	}

	return strings.TrimSpace(response.Response), nil
}

func (c *Client) Chat(messages []ChatMessage) (string, error) {
	var response struct {
		Message ChatMessage `json:"message"`
	}
	if err := c.postJSON(context.Background(), "/api/chat", map[string]any{
		"model":    c.model,
		"messages": messages,
		"format":   "json",
		"stream":   false,
	}, &response); err != nil {
		return "", err
	}

	return strings.TrimSpace(response.Message.Content), nil
}

func (c *Client) Status(ctx context.Context) Status {
	status := Status{
		URL:   c.baseURL,
		Model: c.model,
	}

	var response struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := c.getJSON(ctx, "/api/tags", &response); err != nil {
		status.Error = err.Error()
		return status
	}

	for _, model := range response.Models {
		if model.Name == "" {
			continue
		}
		status.Models = append(status.Models, model.Name)
		if model.Name == c.model || strings.HasPrefix(model.Name, c.model+":") {
			status.Available = true
		}
	}

	return status
}

func (c *Client) getJSON(ctx context.Context, path string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("ollama request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("ollama returned status %d", response.StatusCode)
	}

	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("decode ollama response: %w", err)
	}

	return nil
}

func (c *Client) postJSON(ctx context.Context, path string, payload any, target any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("ollama request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("ollama returned status %d", response.StatusCode)
	}

	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("decode ollama response: %w", err)
	}

	return nil
}
