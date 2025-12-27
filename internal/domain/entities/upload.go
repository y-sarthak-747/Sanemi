package entities

import (
	"time"

	"github.com/y_sarthak/sanemi/internal/constants"
)

// Upload represents a file upload entity
type Upload struct {
	ID            string            `dynamodbav:"id"`
	FileName      string            `dynamodbav:"file_name"`
	CreatedAt     time.Time         `dynamodbav:"created_at"`
	UpdatedAt     time.Time         `dynamodbav:"updated_at"`
	FileSize      int64             `dynamodbav:"file_size"`
	ContentType   string            `dynamodbav:"content_type"`
	S3UploadID    string            `dynamodbav:"s3_upload_id"`
	ExpiryAt      time.Time         `dynamodbav:"expiry_at,unixtime"`
	Status        string            `dynamodbav:"status"`
	Metadata      map[string]string `dynamodbav:"metadata"`
	IdempotencyID string            `dynamodbav:"idempotency_id"`
	S3Key         string            `dynamodbav:"s3_key"`
	TimeBucket    string            `dynamodbav:"time_bucket"`
}

// IsExpired checks if the upload has expired
func (u *Upload) IsExpired() bool {
	return time.Now().After(u.ExpiryAt)
}

// CanRetry checks if the upload can be retried
func (u *Upload) CanRetry() bool {
	return u.Status == constants.StatusPartialFailed && !u.IsExpired()
}

// IsFinalStatus checks if the upload is in a final state
func (u *Upload) IsFinalStatus() bool {
	return u.Status == constants.StatusSuccess || u.Status == constants.StatusFailed || u.Status == constants.StatusCancelled
}

// Validate validates the upload entity
func (u *Upload) Validate() error {
	if u.ID == "" {
		return &ValidationError{Field: "ID", Message: "ID cannot be empty"}
	}
	if u.FileName == "" {
		return &ValidationError{Field: "FileName", Message: "FileName cannot be empty"}
	}
	if u.FileSize <= 0 {
		return &ValidationError{Field: "FileSize", Message: "FileSize must be greater than 0"}
	}
	if u.ContentType == "" {
		return &ValidationError{Field: "ContentType", Message: "ContentType cannot be empty"}
	}
	if !constants.IsValidStatus(u.Status) {
		return &ValidationError{Field: "Status", Message: "Invalid status"}
	}
	return nil
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
