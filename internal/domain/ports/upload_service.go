package ports

import (
	"context"
	"time"
)

// UploadService defines the interface for upload business logic
type UploadService interface {
	// InitUpload initializes a new upload
	InitUpload(ctx context.Context, req InitUploadRequest) (*InitUploadResponse, error)

	// HandleCallback handles the callback after frontend uploads chunks
	HandleCallback(ctx context.Context, req CallbackRequest) (*CallbackResponse, error)

	// GetVideo retrieves a presigned URL for downloading a video by upload ID
	GetVideo(ctx context.Context, uploadID string) (*GetVideoResponse, error)

	// CancelUpload cancels an upload and aborts the multipart upload in S3
	CancelUpload(ctx context.Context, uploadID string) (*CancelUploadResponse, error)
}

// InitUploadRequest represents the request to initialize an upload
type InitUploadRequest struct {
	FileName      string
	FileSize      int64
	ContentType   string
	IdempotencyID string
}

// InitUploadResponse represents the response from initializing an upload
type InitUploadResponse struct {
	UploadID string
	Chunks   []ChunkInfo
	ExpiryAt time.Time
}

// ChunkInfo represents information about a chunk for the frontend
type ChunkInfo struct {
	PartNumber   int
	PreSignedURL string
	ExpiryAt     time.Time
}

// CallbackRequest represents the callback request from frontend
type CallbackRequest struct {
	UploadID string
	Parts    []PartData
}

// PartData represents a part with its ETag from the frontend
type PartData struct {
	PartNumber int
	ETag       string
}

// CallbackResponse represents the response from handling callback
type CallbackResponse struct {
	Status  string
	Message string
}

// GetVideoResponse represents the response from getting a video
type GetVideoResponse struct {
	UploadID     string
	PresignedURL string
	FileName     string
	ContentType  string
	FileSize     int64
	ExpiresAt    time.Time
}

// CancelUploadResponse represents the response from canceling an upload
type CancelUploadResponse struct {
	Status  string
	Message string
}
