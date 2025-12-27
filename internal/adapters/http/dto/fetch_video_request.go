package dto

// FetchVideoRequest represents the request to fetch a video
type FetchVideoRequest struct {
	UploadID string `json:"upload_id" binding:"required"`
}
