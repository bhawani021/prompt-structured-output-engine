package app

import (
	"context"
	"strings"
	"testing"
)

const validRepairResponse = `{
	"category": "FRAUD",
	"department": "Fraud Operations"
}`

const invalidRepairResponse = `{
	"category": "FRAUD",
	"department": "Billing Operations"
}`

func TestRepairNotRequired(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			validRepairResponse,
		},
	}

	result, err := GenerateRepairedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Category != "FRAUD" {
		t.Fatal("Incorrect category")
	}

	if len(client.requests) != 1 {
		t.Fatal("Expected one LLM call")
	}
}

func TestFirstRepairSuccessful(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			invalidRepairResponse,
			validRepairResponse,
		},
	}

	result, err := GenerateRepairedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Department != "Fraud Operations" {
		t.Fatal("Incorrect corrected department")
	}

	if len(client.requests) != 2 {
		t.Fatal("Expected two LLM calls")
	}

	correctivePrompt := client.requests[1].Prompt

	if !strings.Contains(
		correctivePrompt,
		"expected department: Fraud Operations",
	) {
		t.Fatal("Validation feedback is missing")
	}

	if !strings.Contains(
		correctivePrompt,
		invalidRepairResponse,
	) {
		t.Fatal("Previous response is missing")
	}

	if !strings.Contains(
		correctivePrompt,
		"Someone used my card.",
	) {
		t.Fatal("Original complaint is missing")
	}
}

func TestSecondRepairSuccessful(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			invalidRepairResponse,
			invalidRepairResponse,
			validRepairResponse,
		},
	}

	result, err := GenerateRepairedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Department != "Fraud Operations" {
		t.Fatal("Incorrect corrected department")
	}

	if len(client.requests) != 3 {
		t.Fatal("Expected three LLM calls")
	}
}

func TestRepairRetriesExhausted(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			invalidRepairResponse,
			invalidRepairResponse,
			invalidRepairResponse,
		},
	}

	_, err := GenerateRepairedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected validation error")
	}

	if len(client.requests) != 3 {
		t.Fatal("Retry limit exceeded")
	}

	if !strings.Contains(err.Error(), "after 3 attempts") {
		t.Fatal("Incorrect retry error")
	}
}

func TestRepairInitialLLMFailure(t *testing.T) {

	client := &chainTestClient{
		failAt: 1,
	}

	_, err := GenerateRepairedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected LLM error")
	}

	if len(client.requests) != 1 {
		t.Fatal("LLM request failure should not trigger repair")
	}
}

func TestRepairLLMFailure(t *testing.T) {

	client := &chainTestClient{
		responses: []string{
			invalidRepairResponse,
		},
		failAt: 2,
	}

	_, err := GenerateRepairedComplaintResult(
		context.Background(),
		client,
		"Someone used my card.",
	)

	if err == nil {
		t.Fatal("Expected LLM error")
	}

	if len(client.requests) != 2 {
		t.Fatal("Should stop after LLM failure")
	}
}
