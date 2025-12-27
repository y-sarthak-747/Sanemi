package dto

import "time"

// InitResponse represents the response from initializing an upload
type InitResponse struct {
	UploadID string     `json:"uploadId"`
	Chunks   []ChunkDTO `json:"chunks"`
	ExpiryAt time.Time  `json:"expiryAt"`
}

// ChunkDTO represents chunk information for the frontend
type ChunkDTO struct {
	PartNumber   int       `json:"partNumber"`
	PreSignedURL string    `json:"preSignedUrl"`
	ExpiryAt     time.Time `json:"expiryAt"`
}
