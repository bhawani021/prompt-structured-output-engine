package structured

import "encoding/json"

type ComplaintResult struct {
	Category   string `json:"category"`
	Department string `json:"department"`
}

func ParseComplaintResult(
	text string,
) (ComplaintResult, error) {

	var result ComplaintResult

	err := json.Unmarshal([]byte(text), &result)

	if err != nil {
		return ComplaintResult{}, err
	}

	return result, nil

}
