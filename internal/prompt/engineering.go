package prompt

import "fmt"

type EngineeringMode string

const (
	RoleBased        EngineeringMode = "role_based"
	InstructionBased EngineeringMode = "instruction_based"
	ContextBased     EngineeringMode = "context_based"
	Combined         EngineeringMode = "combined"
)

const roleComponent = `Role:
You are an experienced banking complaint
classification specialist.

`
const instructionComponent = `Instructions:
- Bank-imposed charges belong to BILLING.
- Unauthorized purchases belong to FRAUD.
- Failed transfers belong to PAYMENTS.
- Customer service issues belong to SERVICE.

`
const contextComponent = `Context:
{{.Context}}

`

func BuildEngineeredPrompt(
	mode EngineeringMode,
	complaintInput string,
	caseContext string,
) (string, error) {

	templateText := classificationInstruction

	switch mode {
	case RoleBased:
		templateText += roleComponent

	case InstructionBased:
		templateText += instructionComponent

	case ContextBased:
		templateText += contextComponent

	case Combined:
		templateText += roleComponent
		templateText += instructionComponent
		templateText += contextComponent

	default:
		return "", fmt.Errorf(
			"unsupported engineering mode: %s",
			mode,
		)
	}

	templateText += complaintInput

	variables := map[string]string{
		"Complaint": complaintInput,
		"Context":   caseContext,
	}

	engine := NewTemplateEngine()

	return engine.Render(templateText, variables)
}
