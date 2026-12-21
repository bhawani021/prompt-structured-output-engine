package structured

const ComplaintSchema = `{
    "type": "object",
    "properties": {
        "category": {
            "type": "string",
            "enum": [
                "BILLING",
                "FRAUD",
                "PAYMENTS",
                "SERVICE"
            ]
        },
        "department": {
            "type": "string",
            "enum": [
                "Billing Operations",
                "Fraud Operations",
                "Payments Operations",
                "Customer Service"
            ]
        }
    },
    "required": [
        "category",
        "department"
    ],
    "additionalProperties": false
}`
