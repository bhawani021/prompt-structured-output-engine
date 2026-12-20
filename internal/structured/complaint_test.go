package structured

import "testing"

func TestParseComplaintResult(t *testing.T) {

	text := `{
		"category": "FRAUD",
		"department": "Fraud Operations"
	}`

	result, err := ParseComplaintResult(text)

	if err != nil {
		t.Fatal(err)
	}

	if result.Category != "FRAUD" {
		t.Fatal("Incorrect category")
	}

	if result.Department != "Fraud Operations" {
		t.Fatal("Incorrect department")
	}
}

func TestParseInvalidJSON(t *testing.T) {

	text := "This is not valid JSON"

	_, err := ParseComplaintResult(text)

	if err == nil {
		t.Fatal("Expected JSON parsing error")
	}
}

func TestParseInvalidFieldType(t *testing.T) {

	text := `{
		"category": 123,
		"department": "Fraud Operations"
	}`

	_, err := ParseComplaintResult(text)

	if err == nil {
		t.Fatal("Expected JSON type error")
	}
}
