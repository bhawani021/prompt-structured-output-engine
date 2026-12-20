package prompt

import (
	"strings"
	"testing"
)

func TestRoleBasedPrompt(t *testing.T) {

	result, err := BuildEngineeredPrompt(
		RoleBased,
		"Unknown charge",
		"Annual card fee",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Role:") {
		t.Fatal("Role component is missing")
	}

	if strings.Contains(result, "Annual card fee") {
		t.Fatal("Context should not be included")
	}
}

func TestInstructionBasedPrompt(t *testing.T) {

	result, err := BuildEngineeredPrompt(
		InstructionBased,
		"Unknown charge",
		"Annual card fee",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Instructions:") {
		t.Fatal("Instruction component is missing")
	}

	if strings.Contains(result, "Role:") {
		t.Fatal("Role should not be included")
	}
}

func TestContextBasedPrompt(t *testing.T) {

	result, err := BuildEngineeredPrompt(
		ContextBased,
		"Unknown charge",
		"Annual card fee",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(result, "Annual card fee") {
		t.Fatal("Context is missing")
	}

	if !strings.Contains(result, "Unknown charge") {
		t.Fatal("Complaint is missing")
	}
}

func TestCombinedPrompt(t *testing.T) {

	result, err := BuildEngineeredPrompt(
		Combined,
		"Unknown charge",
		"Annual card fee",
	)

	if err != nil {
		t.Fatal(err)
	}

	expectedComponents := []string{
		"Role:",
		"Instructions:",
		"Context:",
		"Annual card fee",
		"Unknown charge",
	}

	for _, component := range expectedComponents {

		if !strings.Contains(result, component) {
			t.Fatalf("Missing component: %s", component)
		}
	}
}

func TestUnsupportedEngineeringMode(t *testing.T) {

	_, err := BuildEngineeredPrompt(
		EngineeringMode("invalid"),
		"Unknown charge",
		"Annual card fee",
	)

	if err == nil {
		t.Fatal("Expected unsupported mode error")
	}
}
