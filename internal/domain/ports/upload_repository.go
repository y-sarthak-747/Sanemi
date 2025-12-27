package ports

import (
	"context"
	"time"

	"github.com/y_sarthak/sanemi/internal/domain/entities"
)

// UploadRepository defines the interface for upload data access
type UploadRepository interface {
	// GetByID retrieves an upload by its ID
	GetByID(ctx context.Context, id string) (*entities.Upload, error)

	// GetByIdempotencyID retrieves an upload by its idempotency ID
	GetByIdempotencyID(ctx context.Context, idempotencyID string) (*entities.Upload, error)

	// GetByTimeBucketAndExpiry retrieves uploads by time bucket with expiry before the given time
	// This is used by the cron job to find expired uploads
	GetByTimeBucketAndExpiry(ctx context.Context, timeBucket string, expiryBefore time.Time) ([]*entities.Upload, error)

	// Create creates a new upload record
	Create(ctx context.Context, upload *entities.Upload) error

	// CreateWithCondition creates an upload with a conditional expression
	// Used to ensure idempotency_id uniqueness
	CreateWithCondition(ctx context.Context, upload *entities.Upload, condition string) error

	// Update updates an existing upload record
	Update(ctx context.Context, upload *entities.Upload) error
}
