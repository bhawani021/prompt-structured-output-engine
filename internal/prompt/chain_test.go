package prompt

import (
	"strings"
	"testing"
)

func TestSummaryTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		SummaryTemplate,
		map[string]string{
			"Complaint": "Someone used my card.",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Someone used my card.") {
		t.Fatal("Complaint is missing")
	}
}

func TestClassificationTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		ClassificationTemplate,
		map[string]string{
			"Summary": "Unauthorized transaction",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Unauthorized transaction") {
		t.Fatal("Summary is missing")
	}

	if !strings.Contains(result, "FRAUD") {
		t.Fatal("Classification rules are missing")
	}
}

func TestRoutingTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		RoutingTemplate,
		map[string]string{
			"Summary":  "Unauthorized transaction",
			"Category": "FRAUD",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Category: FRAUD") {
		t.Fatal("Category is missing")
	}

	if !strings.Contains(result, "Unauthorized transaction") {
		t.Fatal("Summary is missing")
	}
}
