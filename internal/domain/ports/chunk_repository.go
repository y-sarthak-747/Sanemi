package ports

import (
	"context"

	"github.com/y_sarthak/sanemi/internal/domain/entities"
)

// ChunkRepository defines the interface for chunk data access
type ChunkRepository interface {
	// GetByUploadID retrieves all chunks for an upload
	GetByUploadID(ctx context.Context, uploadID string) ([]*entities.Chunk, error)

	// GetByUploadIDAndStatus retrieves chunks for an upload filtered by status
	GetByUploadIDAndStatus(ctx context.Context, uploadID string, status string) ([]*entities.Chunk, error)

	// Create creates a new chunk record
	Create(ctx context.Context, chunk *entities.Chunk) error

	// Update updates an existing chunk record
	Update(ctx context.Context, chunk *entities.Chunk) error

	// CreateWithCondition creates a chunk with a conditional expression
	// This is used to ensure uniqueness when creating chunks
	CreateWithCondition(ctx context.Context, chunk *entities.Chunk, condition string) error
}
