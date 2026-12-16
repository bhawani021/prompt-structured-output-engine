package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateSuccess(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}

			if r.URL.Path != "/api/generate" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("expected JSON content type")
			}

			var request ollamaRequest

			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			if request.Model != "llama3.2:3b" {
				t.Error("unexpected model")
			}

			if request.Prompt != "Hello" {
				t.Error("unexpected prompt")
			}

			if request.Stream {
				t.Error("stream should be false")
			}

			expectedOptions := GenerationOptions{
				Temperature: 0.2,
				TopK:        40,
				TopP:        0.9,
				NumPredict:  150,
			}

			if request.Options != expectedOptions {
				t.Error("unexpected generation options")
			}

			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"response":"Hello from Ollama"}`))
		}),
	)
	defer server.Close()

	client := NewOllamaClient(server.URL, "llama3.2:3b")

	response, err := client.Generate(
		context.Background(),
		Request{
			Prompt: "Hello",
			Options: GenerationOptions{
				Temperature: 0.2,
				TopK:        40,
				TopP:        0.9,
				NumPredict:  150,
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if response.Text != "Hello from Ollama" {
		t.Errorf("unexpected response: %s", response.Text)
	}
}

func TestGenerateHTTPError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}),
	)
	defer server.Close()

	client := NewOllamaClient(server.URL, "llama3.2:3b")

	_, err := client.Generate(
		context.Background(),
		Request{Prompt: "Hello"},
	)

	if err == nil {
		t.Fatal("expected HTTP error")
	}
}

func TestGenerateInvalidJSON(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("invalid-json"))
		}),
	)
	defer server.Close()

	client := NewOllamaClient(server.URL, "llama3.2:3b")

	_, err := client.Generate(
		context.Background(),
		Request{Prompt: "Hello"},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestGenerateCancelledContext(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"response":"Hello"}`))
		}),
	)
	defer server.Close()

	client := NewOllamaClient(server.URL, "llama3.2:3b")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.Generate(ctx, Request{Prompt: "Hello"})

	if err == nil {
		t.Fatal("expected cancellation error")
	}
}
