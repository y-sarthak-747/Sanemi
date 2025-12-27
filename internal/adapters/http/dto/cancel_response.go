package dto

// CancelResponse represents the response from canceling an upload
type CancelResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
