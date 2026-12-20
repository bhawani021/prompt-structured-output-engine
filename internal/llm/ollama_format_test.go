package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOllamaJSONFormat(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			var request map[string]any

			err := json.NewDecoder(r.Body).Decode(&request)

			if err != nil {
				http.Error(w, "Invalid request", 400)
				return
			}

			if request["format"] != "json" {
				t.Error("Expected JSON format")
			}

			w.Header().Set("Content-Type", "application/json")

			_, _ = w.Write([]byte(
				`{"response":"{\"category\":\"FRAUD\"}"}`,
			))
		}),
	)

	defer server.Close()

	client := NewOllamaClient(
		server.URL,
		"llama3.2:3b",
	)

	response, err := client.Generate(
		context.Background(),
		Request{
			Prompt: "Classify complaint",
			Format: "json",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if response.Text != `{"category":"FRAUD"}` {
		t.Fatal("Incorrect generated response")
	}
}

func TestOllamaDefaultFormat(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			var request map[string]any

			err := json.NewDecoder(r.Body).Decode(&request)

			if err != nil {
				http.Error(w, "Invalid request", 400)
				return
			}

			_, exists := request["format"]

			if exists {
				t.Error("Empty format should be omitted")
			}

			w.Header().Set("Content-Type", "application/json")

			_, _ = w.Write([]byte(
				`{"response":"FRAUD"}`,
			))
		}),
	)

	defer server.Close()

	client := NewOllamaClient(
		server.URL,
		"llama3.2:3b",
	)

	_, err := client.Generate(
		context.Background(),
		Request{
			Prompt: "Classify complaint",
		},
	)

	if err != nil {
		t.Fatal(err)
	}
}
