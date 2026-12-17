package prompt

import (
	"strings"
	"testing"
)

func TestZeroShotPrompt(t *testing.T) {

	result, err := BuildPrompt(
		ZeroShot,
		"My card was stolen.",
	)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(result, "Example 1:") {
		t.Fatal("Zero-shot should not contain examples")
	}

	if !strings.Contains(result, "My card was stolen.") {
		t.Fatal("Complaint is missing")
	}
}

func TestOneShotPrompt(t *testing.T) {

	result, err := BuildPrompt(
		OneShot,
		"My card was stolen.",
	)

	if err != nil {
		t.Fatal(err)
	}

	count := strings.Count(result, "Example ")

	if count != 1 {
		t.Fatalf("Expected 1 example, got %d", count)
	}
}

func TestFewShotPrompt(t *testing.T) {

	result, err := BuildPrompt(
		FewShot,
		"My card was stolen.",
	)

	if err != nil {
		t.Fatal(err)
	}

	count := strings.Count(result, "Example ")

	if count != 4 {
		t.Fatalf("Expected 4 examples, got %d", count)
	}
}

func TestUnsupportedStrategy(t *testing.T) {

	_, err := BuildPrompt(
		Strategy("invalid"),
		"My card was stolen.",
	)

	if err == nil {
		t.Fatal("Expected unsupported strategy error")
	}
}
