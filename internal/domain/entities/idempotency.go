package entities

import "time"

// UploadIdempotency represents an idempotency record
type UploadIdempotency struct {
	IdempotencyID string
	UploadID      string
	TTL           time.Time
}

// IsExpired checks if the idempotency record has expired
func (i *UploadIdempotency) IsExpired() bool {
	return time.Now().After(i.TTL)
}

// Validate validates the idempotency entity
func (i *UploadIdempotency) Validate() error {
	if i.IdempotencyID == "" {
		return &ValidationError{Field: "IdempotencyID", Message: "IdempotencyID cannot be empty"}
	}
	if i.UploadID == "" {
		return &ValidationError{Field: "UploadID", Message: "UploadID cannot be empty"}
	}
	return nil
}
