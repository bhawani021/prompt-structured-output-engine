package prompt

import "testing"

func createTestRegistry(t *testing.T) *Registry {

	t.Helper()

	registry := NewRegistry()

	err := registry.Register(PromptDefinition{
		Name:     "complaint",
		Version:  "1.0",
		Template: "Original prompt",
	})

	if err != nil {
		t.Fatal(err)
	}

	err = registry.Register(PromptDefinition{
		Name:     "complaint",
		Version:  "2.0",
		Template: "Improved prompt",
	})

	if err != nil {
		t.Fatal(err)
	}

	return registry
}

func TestRegistryRegister(t *testing.T) {

	registry := createTestRegistry(t)

	definition, err := registry.Active("complaint")

	if err != nil {
		t.Fatal(err)
	}

	if definition.Version != "1.0" {
		t.Fatal("expected active version 1.0")
	}
}

func TestRegistryGetVersion(t *testing.T) {

	registry := createTestRegistry(t)

	definition, err := registry.Get("complaint", "2.0")

	if err != nil {
		t.Fatal(err)
	}

	if definition.Template != "Improved prompt" {
		t.Fatal("incorrect template")
	}
}

func TestRegistryRejectDuplicate(t *testing.T) {

	registry := createTestRegistry(t)

	err := registry.Register(PromptDefinition{
		Name:     "complaint",
		Version:  "1.0",
		Template: "Duplicate prompt",
	})

	if err == nil {
		t.Fatal("expected duplicate version error")
	}

	definition, err := registry.Get("complaint", "1.0")

	if err != nil {
		t.Fatal(err)
	}

	if definition.Template != "Original prompt" {
		t.Fatal("original prompt should not change")
	}
}

func TestRegistryActivateAndRollback(t *testing.T) {

	registry := createTestRegistry(t)

	err := registry.Activate("complaint", "2.0")

	if err != nil {
		t.Fatal(err)
	}

	definition, err := registry.Active("complaint")

	if err != nil {
		t.Fatal(err)
	}

	if definition.Version != "2.0" {
		t.Fatal("activation failed")
	}

	err = registry.Activate("complaint", "1.0")

	if err != nil {
		t.Fatal(err)
	}

	definition, err = registry.Active("complaint")

	if err != nil {
		t.Fatal(err)
	}

	if definition.Version != "1.0" {
		t.Fatal("rollback failed")
	}
}

func TestRegistryMissingVersion(t *testing.T) {

	registry := createTestRegistry(t)

	_, err := registry.Get("complaint", "3.0")

	if err == nil {
		t.Fatal("expected missing version error")
	}

	err = registry.Activate("complaint", "3.0")

	if err == nil {
		t.Fatal("expected activation error")
	}

	definition, err := registry.Active("complaint")

	if err != nil {
		t.Fatal(err)
	}

	if definition.Version != "1.0" {
		t.Fatal("active version should remain unchanged")
	}
}

func TestRegistryRejectInvalidDefinition(t *testing.T) {

	registry := NewRegistry()

	err := registry.Register(PromptDefinition{})

	if err == nil {
		t.Fatal("expected invalid definition error")
	}
}

func TestRegistryMissingActive(t *testing.T) {

	registry := NewRegistry()

	_, err := registry.Active("unknown")

	if err == nil {
		t.Fatal("expected missing prompt error")
	}
}
