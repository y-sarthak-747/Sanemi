package ports

import (
	"context"
	"time"
)

// S3Service defines the interface for S3 operations
type S3Service interface {
	// InitiateMultipartUpload initiates a multipart upload in S3
	// Returns the S3 upload ID
	InitiateMultipartUpload(ctx context.Context, key string, contentType string) (string, error)

	// GeneratePresignedURL generates a presigned URL for uploading a part
	// Returns the presigned URL
	GeneratePresignedURL(ctx context.Context, uploadID string, key string, partNumber int, expiry time.Duration) (string, error)

	// CompleteMultipartUpload completes a multipart upload by merging all parts
	CompleteMultipartUpload(ctx context.Context, uploadID string, key string, parts []PartETag) error

	// GeneratePresignedDownloadURL generates a presigned URL for downloading an object from S3
	// Returns the presigned URL
	GeneratePresignedDownloadURL(ctx context.Context, key string, expiry time.Duration) (string, error)

	// AbortMultipartUpload aborts an incomplete multipart upload and deletes all uploaded parts
	AbortMultipartUpload(ctx context.Context, uploadID string, key string) error
}

// PartETag represents a part with its ETag
type PartETag struct {
	PartNumber int
	ETag       string
}
