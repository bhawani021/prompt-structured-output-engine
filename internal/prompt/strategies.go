package prompt

import "fmt"

type Strategy string

const (
	ZeroShot Strategy = "zero_shot"
	OneShot  Strategy = "one_shot"
	FewShot  Strategy = "few_shot"
)

const classificationInstruction = `Classify the customer complain.

Categories: BILLING, FRAUD, PAYMENTS, SERVICE

Return only one category
`

const billingExample = `Example 1:
Complaint: I was charged an incorrect annual fee.
Category: BILLING
`

const fraudExample = `Example 2:
Complaint: I noticed a purchase that I did not make.
Category: FRAUD
`

const paymentsExample = `Example 3:
Complaint: My bank transfer failed.
Category: PAYMENTS
`

const serviceExample = `Example 4:
Complaint: The customer service agent was unhelpful.
Category: SERVICE
`

func BuildPrompt(
	strategy Strategy,
	complaint string,
) (string, error) {

	templateText := classificationInstruction

	switch strategy {
	case OneShot:
		templateText += billingExample
	case FewShot:
		templateText += billingExample
		templateText += fraudExample
		templateText += paymentsExample
		templateText += serviceExample
	case ZeroShot:
		// No examples required
	default:
		return "", fmt.Errorf("unsupported strategy: %s", strategy)
	}

	templateText += complaint

	variables := map[string]string{
		"Complaint": complaint,
	}

	engine := NewTemplateEngine()

	return engine.Render(templateText, variables)
}
