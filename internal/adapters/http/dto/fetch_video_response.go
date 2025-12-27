package dto

import "time"

// FetchVideoResponse represents the response from fetching a video
type FetchVideoResponse struct {
	UploadID     string    `json:"upload_id"`
	PresignedURL string    `json:"presigned_url"`
	FileName     string    `json:"file_name"`
	ContentType  string    `json:"content_type"`
	FileSize     int64     `json:"file_size"`
	ExpiresAt    time.Time `json:"expires_at"`
}
