package prompt

import (
	"strings"
	"testing"
)

func TestRenderSingleVariable(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		"Hello {{.Name}}",
		map[string]string{
			"Name": "John",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result != "Hello John" {
		t.Errorf("unexpected result: %s", result)
	}
}

func TestRenderMultipleVariables(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		"{{.Name}} reported {{.Complaint}}",
		map[string]string{
			"Name":      "John",
			"Complaint": "Duplicate transaction",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := "John reported Duplicate transaction"

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestRenderMissingVariable(t *testing.T) {

	engine := NewTemplateEngine()

	_, err := engine.Render(
		"Hello {{.Name}}",
		map[string]string{},
	)

	if err == nil {
		t.Fatal("expected missing variable error")
	}
}

func TestRenderInvalidTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	_, err := engine.Render(
		"Hello {{.Name",
		map[string]string{
			"Name": "John",
		},
	)

	if err == nil {
		t.Fatal("expected template parsing error")
	}
}

func TestRenderStaticTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		"Analyze this complaint.",
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result != "Analyze this complaint." {
		t.Errorf("unexpected result: %s", result)
	}
}

func TestRenderComplaintTemplate(t *testing.T) {

	engine := NewTemplateEngine()

	result, err := engine.Render(
		ComplaintTemplate,
		map[string]string{
			"CustomerName": "John",
			"Complaint":    "Duplicate transaction",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Customer: John") {
		t.Error("customer name not rendered")
	}

	if !strings.Contains(
		result,
		"Complaint: Duplicate transaction",
	) {
		t.Error("complaint not rendered")
	}

	if strings.Contains(result, "{{") {
		t.Error("unexpected unresolved placeholder")
	}
}
