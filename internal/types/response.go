package types

type LlmResponse struct {
	CommitMsg     string `json:"commit_message"`
	CommitDetails string `json:"commit_details"`
}