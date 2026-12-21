package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhawani021/prompt-structured-output-engine/internal/structured"
)

func TestOllamaSchemaFormat(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			var request map[string]any

			err := json.NewDecoder(r.Body).Decode(&request)

			if err != nil {
				http.Error(w, "Invalid request", 400)
				return
			}

			schema, exists := request["format"].(map[string]any)

			if !exists {
				t.Error("Expected JSON Schema object")
				http.Error(w, "Invalid schema", 400)
				return
			}

			if schema["type"] != "object" {
				t.Error("Expected object schema")
			}

			if schema["additionalProperties"] != false {
				t.Error("Expected additional properties to be disabled")
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			_, _ = w.Write([]byte(
				`{"response":"{\"category\":\"FRAUD\",\"department\":\"Fraud Operations\"}"}`,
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
			Format: json.RawMessage(
				structured.ComplaintSchema,
			),
		},
	)

	if err != nil {
		t.Fatal(err)
	}
}
