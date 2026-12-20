package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type OllamaClient struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

type ollamaRequest struct {
	Model   string            `json:"model"`
	Prompt  string            `json:"prompt"`
	Stream  bool              `json:"stream"`
	Options GenerationOptions `json:"options"`
	Format  string            `json:"format,omitempty"`
}

type ollamaResponse struct {
	Response string `json:"response"`
}

func NewOllamaClient(baseURL string, model string) *OllamaClient {
	return &OllamaClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (c *OllamaClient) Generate(
	ctx context.Context,
	request Request,
) (Response, error) {

	payload := ollamaRequest{
		Model:   c.model,
		Prompt:  request.Prompt,
		Stream:  false,
		Options: request.Options,
		Format:  request.Format,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Response{}, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/api/generate",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return Response{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Response{}, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return Response{}, fmt.Errorf(
			"ollama returned HTTP %d", res.StatusCode)
	}

	var result ollamaResponse

	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return Response{}, err
	}

	return Response{Text: result.Response}, nil
}
