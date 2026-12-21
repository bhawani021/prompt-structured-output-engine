package prompt

import (
	"fmt"
)

type PromptDefinition struct {
	Name     string
	Version  string
	Template string
}

type Registry struct {
	prompts        map[string]map[string]PromptDefinition
	activeVersions map[string]string
}

func NewRegistry() *Registry {
	return &Registry{
		prompts:        make(map[string]map[string]PromptDefinition),
		activeVersions: make(map[string]string),
	}
}

func (r *Registry) Register(definition PromptDefinition) error {
	if definition.Name == "" ||
		definition.Version == "" ||
		definition.Template == "" {
		return fmt.Errorf("name, version and template are required")
	}

	if r.prompts[definition.Name] == nil {
		r.prompts[definition.Name] = make(map[string]PromptDefinition)
	}

	if _, exists := r.prompts[definition.Name][definition.Version]; exists {
		return fmt.Errorf("prompt versin already exists: %s", definition.Version)
	}

	r.prompts[definition.Name][definition.Version] = definition

	if _, exists := r.activeVersions[definition.Name]; !exists {
		r.activeVersions[definition.Name] = definition.Version
	}

	return nil
}

func (r *Registry) Get(
	name string,
	version string,
) (PromptDefinition, error) {

	definition, exists := r.prompts[name][version]

	if !exists {
		return PromptDefinition{},
			fmt.Errorf("prompt not found: %s, version %s", name, version)
	}

	return definition, nil
}

func (r *Registry) Activate(
	name string,
	version string,
) error {
	_, err := r.Get(name, version)

	if err != nil {
		return err
	}

	r.activeVersions[name] = version

	return nil
}

func (r *Registry) Active(name string) (PromptDefinition, error) {

	version, exists := r.activeVersions[name]

	if !exists {
		return PromptDefinition{},
			fmt.Errorf("no active version for prompt: %s", name)
	}

	return r.Get(name, version)
}
