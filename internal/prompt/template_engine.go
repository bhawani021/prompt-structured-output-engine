package prompt

import (
	"bytes"
	"html/template"
)

type TemplateEngine struct{}

func NewTemplateEngine() *TemplateEngine {
	return &TemplateEngine{}
}

func (e *TemplateEngine) Render(
	templateText string,
	variables map[string]string,
) (string, error) {

	tmpl, err := template.New("prompt").
		Option("missingkey=error").
		Parse(templateText)

	if err != nil {
		return "", err
	}

	var buffer bytes.Buffer

	err = tmpl.Execute(&buffer, variables)
	if err != nil {
		return "", err
	}

	return buffer.String(), nil
}
