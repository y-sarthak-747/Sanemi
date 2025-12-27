package dynamodb

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/y_sarthak/sanemi/internal/domain/entities"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
	apperrors "github.com/y_sarthak/sanemi/internal/errors"
)

type chunkRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewChunkRepository creates a new chunk repository
func NewChunkRepository(client *dynamodb.Client) ports.ChunkRepository {
	return &chunkRepository{
		client:    client,
		tableName: TableChunks,
	}
}

// GetByUploadID retrieves all chunks for an upload
func (r *chunkRepository) GetByUploadID(ctx context.Context, uploadID string) ([]*entities.Chunk, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String(AttrUploadID + " = " + ExprValueUploadID),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			ExprValueUploadID: &types.AttributeValueMemberS{Value: uploadID},
		},
	})
	if err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to query chunks by upload ID", err)
	}

	chunks := make([]*entities.Chunk, 0, len(result.Items))
	for _, item := range result.Items {
		var chunk entities.Chunk
		if err := attributevalue.UnmarshalMap(item, &chunk); err != nil {
			continue
		}
		chunks = append(chunks, &chunk)
	}

	return chunks, nil
}

// GetByUploadIDAndStatus retrieves chunks for an upload filtered by status
func (r *chunkRepository) GetByUploadIDAndStatus(ctx context.Context, uploadID string, status string) ([]*entities.Chunk, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(GSIChunksStatus),
		KeyConditionExpression: aws.String(AttrUploadID + " = " + ExprValueUploadID),
		FilterExpression:       aws.String("#status = :status"),
		ExpressionAttributeNames: map[string]string{
			"#status": "status",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			ExprValueUploadID: &types.AttributeValueMemberS{Value: uploadID},
			":status":         &types.AttributeValueMemberS{Value: status},
		},
	})
	if err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to query chunks by upload ID and status", err)
	}

	chunks := make([]*entities.Chunk, 0, len(result.Items))
	for _, item := range result.Items {
		var chunk entities.Chunk
		if err := attributevalue.UnmarshalMap(item, &chunk); err != nil {
			continue
		}
		chunks = append(chunks, &chunk)
	}

	return chunks, nil
}

// Create creates a new chunk record
func (r *chunkRepository) Create(ctx context.Context, chunk *entities.Chunk) error {
	item, err := attributevalue.MarshalMap(chunk)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to marshal chunk", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to create chunk", err)
	}

	return nil
}

// Update updates an existing chunk record
func (r *chunkRepository) Update(ctx context.Context, chunk *entities.Chunk) error {
	item, err := attributevalue.MarshalMap(chunk)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to marshal chunk", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to update chunk", err)
	}

	return nil
}

// CreateWithCondition creates a chunk with a conditional expression
func (r *chunkRepository) CreateWithCondition(ctx context.Context, chunk *entities.Chunk, condition string) error {
	item, err := attributevalue.MarshalMap(chunk)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to marshal chunk", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String(condition),
	})
	if err != nil {
		var condCheckErr *types.ConditionalCheckFailedException
		if errors.As(err, &condCheckErr) {
			return apperrors.ErrDBConditionFailed
		}
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to create chunk with condition", err)
	}

	return nil
}
