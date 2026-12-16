package app

import "testing"

func TestName(t *testing.T) {

	expected := "Prompt and Structed output Engineering platform"

	if Name() != expected {
		t.Errorf("expected %q, got %q", expected, Name())
	}
}

func TestVersion(t *testing.T) {
	expected := "1.1.0"

	if Version() != expected {
		t.Errorf("expected %q, got %q", expected, Version())
	}
}

func TestRun(t *testing.T) {
	Run()
}
