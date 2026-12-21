package prompt

import (
	"strings"
	"testing"
)

func TestRepairTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		RepairTemplate,
		map[string]string{
			"Complaint":       "Someone used my card.",
			"PreviousOutput":  "Incorrect response",
			"ValidationError": "Invalid category",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"Someone used my card.",
		"Incorrect response",
		"Invalid category",
	}

	for _, value := range expected {

		if !strings.Contains(result, value) {
			t.Fatalf("Missing value: %s", value)
		}
	}
}
