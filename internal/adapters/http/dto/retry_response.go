package dto

// RetryResponse represents the response from retrying an upload
type RetryResponse struct {
	Chunks []ChunkDTO `json:"chunks"`
	Status string     `json:"status"`
}
