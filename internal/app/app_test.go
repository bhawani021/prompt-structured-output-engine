package app

import (
	"context"
	"strings"
	"testing"

	"github.com/bhawani021/prompt-structured-output-engine/internal/llm"
)

func TestName(t *testing.T) {

	expected := "Prompt and Structured output Engineering platform"

	if Name() != expected {
		t.Errorf("expected %q, got %q", expected, Name())
	}
}

func TestVersion(t *testing.T) {
	expected := "1.9.0"

	if Version() != expected {
		t.Errorf("expected %q, got %q", expected, Version())
	}
}

type fakeLLMClient struct {
	request llm.Request
}

func (f *fakeLLMClient) Generate(
	ctx context.Context,
	request llm.Request,
) (llm.Response, error) {

	f.request = request

	return llm.Response{
		Text: "Duplicate transaction complaint",
	}, nil
}

func TestRunPromptTemplate(t *testing.T) {

	client := &fakeLLMClient{}

	err := RunPromptTemplate(
		context.Background(),
		client,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		client.request.Prompt,
		"Customer: John",
	) {
		t.Error("generated prompt not passed to LLM")
	}

	if !strings.Contains(
		client.request.Prompt,
		"My credit card was charged twice for INR 5,000.",
	) {
		t.Error("complaint not passed to LLM")
	}

	if client.request.Options.Temperature != 0.2 {
		t.Error("unexpected temperature")
	}
}

func TestRun(t *testing.T) {
	Run()
}
