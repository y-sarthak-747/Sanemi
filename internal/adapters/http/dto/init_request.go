package dto

// InitRequest represents the request to initialize an upload
type InitRequest struct {
	FileName      string `json:"fileName" binding:"required"`
	FileSize      int64  `json:"fileSize" binding:"required,min=1"`
	ContentType   string `json:"contentType" binding:"required"`
	IdempotencyID string `json:"idempotencyId" binding:"required"`
}
