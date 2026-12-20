package prompt

const SummaryTemplate = roleComponent + `

Summarize the following customer complaint
in one sentence.

Preserve important facts.

Complaint: {{.Complaint}}

Summary:
`

const ClassificationTemplate = roleComponent +
	classificationInstruction +
	instructionComponent + `

Complaint summary: {{.Summary}}

Category:
`

const RoutingTemplate = `

Recommend a banking department based on
the complaint category.

Available departments:

BILLING: Billing Operations
FRAUD: Fraud Operations
PAYMENTS: Payments Operations
SERVICE: Customer Service

Complaint summary: {{.Summary}}
Category: {{.Category}}

Return only the department name.
Do not perform any routing action.

Department:
`
