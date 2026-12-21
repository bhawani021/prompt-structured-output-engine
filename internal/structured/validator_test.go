package structured

import "testing"

func TestValidComplaintResult(t *testing.T) {

	text := `{
		"category": "FRAUD",
		"department": "Fraud Operations"
	}`

	result, err := ParseValidatedComplaintResult(text)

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

func TestMissingRequiredField(t *testing.T) {

	text := `{"category": "FRAUD"}`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected missing field error")
	}
}

func TestUnexpectedField(t *testing.T) {

	text := `{
		"category": "FRAUD",
		"department": "Fraud Operations",
		"extra": "Unexpected value"
	}`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected unexpected field error")
	}
}

func TestInvalidCategory(t *testing.T) {

	text := `{
		"category": "UNKNOWN",
		"department": "Fraud Operations"
	}`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected invalid category error")
	}
}

func TestIncorrectDepartmentMapping(t *testing.T) {

	text := `{
		"category": "FRAUD",
		"department": "Billing Operations"
	}`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected incorrect department error")
	}
}

func TestNullField(t *testing.T) {

	text := `{
		"category": null,
		"department": "Fraud Operations"
	}`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected null field validation error")
	}
}

func TestValidatedMalformedJSON(t *testing.T) {

	text := `{"category": "FRAUD"`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected malformed JSON error")
	}
}

func TestValidatedInvalidFieldType(t *testing.T) {

	text := `{
		"category": 100,
		"department": "Fraud Operations"
	}`

	_, err := ParseValidatedComplaintResult(text)

	if err == nil {
		t.Fatal("Expected invalid field type error")
	}
}
