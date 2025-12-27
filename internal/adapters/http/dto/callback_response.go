package dto

// CallbackResponse represents the response from handling callback
type CallbackResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
