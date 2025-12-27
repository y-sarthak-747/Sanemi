package dto

// CallbackRequest represents the callback request from frontend
type CallbackRequest struct {
	UploadID string    `json:"uploadId" binding:"required"`
	Parts    []PartDTO `json:"parts" binding:"required"`
}

// PartDTO represents a part with its ETag from the frontend
type PartDTO struct {
	PartNumber int    `json:"partNumber" binding:"required"`
	ETag       string `json:"etag" binding:"required"`
}
