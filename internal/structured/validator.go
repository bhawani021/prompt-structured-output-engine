package structured

import (
	"encoding/json"
	"fmt"
)

func ParseValidatedComplaintResult(
	text string,

) (ComplaintResult, error) {
	var fields map[string]json.RawMessage

	err := json.Unmarshal(
		[]byte(text),
		&fields,
	)

	if err != nil {
		return ComplaintResult{}, err
	}

	if len(fields) != 2 ||
		fields["category"] == nil ||
		fields["department"] == nil {

		return ComplaintResult{}, fmt.Errorf(
			"expected category and department fields only")
	}

	result, err := ParseComplaintResult(text)
	if err != nil {
		return ComplaintResult{}, err
	}

	err = ValidateComplaintResult(result)
	if err != nil {
		return ComplaintResult{}, err
	}

	return result, err
}

func ValidateComplaintResult(
	result ComplaintResult,
) error {

	departments := map[string]string{
		"BILLING":  "Billing Operations",
		"FRAUD":    "Fraud Operations",
		"PAYMENTS": "Payments Operations",
		"SERVICE":  "Customer Service",
	}

	expectedDepartment, exists := departments[result.Category]

	if !exists {
		return fmt.Errorf(
			"invalid category: %s",
			result.Category,
		)
	}

	if result.Department != expectedDepartment {
		return fmt.Errorf(
			"expected department: %s",
			expectedDepartment,
		)
	}

	return nil
}
