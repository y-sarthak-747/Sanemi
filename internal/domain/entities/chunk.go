package entities

import (
	"time"

	"github.com/y_sarthak/sanemi/internal/constants"
)

// Chunk represents a chunk/part of an upload
// PK: uploadId, SK: partNumber (enforces uniqueness: uploadId + partNumber)
type Chunk struct {
	UploadID     string    `dynamodbav:"upload_id"`
	PartNumber   int       `dynamodbav:"part_number"` // Used as Sort Key (SK) in DynamoDB
	CreatedAt    time.Time `dynamodbav:"created_at"`
	UpdatedAt    time.Time `dynamodbav:"updated_at"`
	ChunkSize    int64     `dynamodbav:"chunk_size"`
	PreSignedURL string    `dynamodbav:"pre_signed_url"`
	ETag         string    `dynamodbav:"etag"`
	ExpiryAt     time.Time `dynamodbav:"expiry_at,unixtime"`
	Status       string    `dynamodbav:"status"`
}

// IsExpired checks if the chunk has expired
func (c *Chunk) IsExpired() bool {
	return time.Now().After(c.ExpiryAt)
}

// IsCompleted checks if the chunk is completed
func (c *Chunk) IsCompleted() bool {
	return c.Status == constants.StatusChunksSuccess || c.Status == constants.StatusSuccess
}

// IsFailed checks if the chunk has failed
func (c *Chunk) IsFailed() bool {
	return c.Status == constants.StatusFailed
}

// Validate validates the chunk entity
func (c *Chunk) Validate() error {
	if c.UploadID == "" {
		return &ValidationError{Field: "UploadID", Message: "UploadID cannot be empty"}
	}
	if c.PartNumber <= 0 {
		return &ValidationError{Field: "PartNumber", Message: "PartNumber must be greater than 0"}
	}
	if c.ChunkSize <= 0 {
		return &ValidationError{Field: "ChunkSize", Message: "ChunkSize must be greater than 0"}
	}
	if !constants.IsValidStatus(c.Status) {
		return &ValidationError{Field: "Status", Message: "Invalid status"}
	}
	return nil
}
