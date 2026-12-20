package prompt

const StructuredComplaintTemplate = roleComponent + instructionComponent + `

Classify the customer complaint and recommend
the appropriate department.

Department mapping:

BILLING: Billing Operations
FRAUD: Fraud Operations
PAYMENTS: Payments Operations
SERVICE: Customer Service

Return only a JSON object with two string fields:

{
    "category": "...",
    "department": "..."
}

Complaint: {{.Complaint}}
`
