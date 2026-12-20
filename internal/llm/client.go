package llm

import "context"

type GenerationOptions struct {
	Temperature float64 `json:"temperature"`
	TopK        int     `json:"top_k"`
	TopP        float64 `json:"top_p"`
	NumPredict  int     `json:"num_predict"`
}

type Request struct {
	Prompt  string
	Options GenerationOptions
	Format  string
}

type Response struct {
	Text string
}

type Client interface {
	Generate(ctx context.Context, request Request) (Response, error)
}
