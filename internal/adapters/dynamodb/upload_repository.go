package dynamodb

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/y_sarthak/sanemi/internal/domain/entities"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
	apperrors "github.com/y_sarthak/sanemi/internal/errors"
)

type uploadRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewUploadRepository creates a new upload repository
func NewUploadRepository(client *dynamodb.Client) ports.UploadRepository {
	return &uploadRepository{
		client:    client,
		tableName: TableUploads,
	}
}

// GetByID retrieves an upload by its ID (uses GSI since id is not PK)
func (r *uploadRepository) GetByID(ctx context.Context, id string) (*entities.Upload, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(GSIUploadsID),
		KeyConditionExpression: aws.String(KeyConditionIDEquals),
		ExpressionAttributeNames: map[string]string{
			ExprNameID: AttrID,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			ExprValueID: &types.AttributeValueMemberS{Value: id},
		},
		Limit: aws.Int32(1),
	})
	if err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to get upload by ID", err)
	}

	if len(result.Items) == 0 {
		return nil, apperrors.ErrUploadNotFound
	}

	var upload entities.Upload
	if err := attributevalue.UnmarshalMap(result.Items[0], &upload); err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to unmarshal upload", err)
	}

	return &upload, nil
}

// GetByIdempotencyID retrieves an upload by its idempotency ID (PK lookup)
func (r *uploadRepository) GetByIdempotencyID(ctx context.Context, idempotencyID string) (*entities.Upload, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			AttrIdempotencyID: &types.AttributeValueMemberS{Value: idempotencyID},
		},
	})
	if err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to get upload by idempotency ID", err)
	}

	if result.Item == nil {
		return nil, apperrors.ErrUploadNotFound
	}

	var upload entities.Upload
	if err := attributevalue.UnmarshalMap(result.Item, &upload); err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to unmarshal upload", err)
	}

	return &upload, nil
}

// GetByTimeBucketAndExpiry retrieves uploads by time bucket with expiry before the given time
func (r *uploadRepository) GetByTimeBucketAndExpiry(ctx context.Context, timeBucket string, expiryBefore time.Time) ([]*entities.Upload, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String(GSIUploadsTimeBucket),
		KeyConditionExpression: aws.String(KeyConditionTimeBucketEquals),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			ExprValueTimeBucket: &types.AttributeValueMemberS{Value: timeBucket},
		},
	})
	if err != nil {
		return nil, apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to query uploads by time bucket", err)
	}

	log.Printf("[DEBUG] [CRON] Query returned %d raw items for bucket %s, expiryBefore=%s (Unix: %d)",
		len(result.Items), timeBucket, expiryBefore.Format(time.RFC3339), expiryBefore.Unix())

	uploads := make([]*entities.Upload, 0)
	for i, item := range result.Items {
		var upload entities.Upload
		if err := attributevalue.UnmarshalMap(item, &upload); err != nil {
			log.Printf("[WARN] [CRON] Failed to unmarshal item %d in bucket %s: %v", i, timeBucket, err)
			continue
		}

		log.Printf("[DEBUG] [CRON] Item %d: UploadID=%s, Status=%s, ExpiryAt=%s (Unix: %d), BeforeNow=%v",
			i, upload.ID, upload.Status, upload.ExpiryAt.Format(time.RFC3339),
			upload.ExpiryAt.Unix(), upload.ExpiryAt.Before(expiryBefore))

		// Filter by expiry in application code
		// Use BeforeOrEqual to catch items that expire exactly at the CRON time
		// This handles timing edge cases where CRON runs slightly before expiry
		if !upload.ExpiryAt.After(expiryBefore) {
			uploads = append(uploads, &upload)
		}
	}

	log.Printf("[DEBUG] [CRON] Filtered to %d expired uploads from bucket %s", len(uploads), timeBucket)
	return uploads, nil
}

// Create creates a new upload record
func (r *uploadRepository) Create(ctx context.Context, upload *entities.Upload) error {
	item, err := attributevalue.MarshalMap(upload)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to marshal upload", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to create upload", err)
	}

	return nil
}

// Update updates an existing upload record
func (r *uploadRepository) Update(ctx context.Context, upload *entities.Upload) error {
	item, err := attributevalue.MarshalMap(upload)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to marshal upload", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to update upload", err)
	}

	return nil
}

// CreateWithCondition creates an upload with a conditional expression
// Used to ensure idempotency_id uniqueness
func (r *uploadRepository) CreateWithCondition(ctx context.Context, upload *entities.Upload, condition string) error {
	item, err := attributevalue.MarshalMap(upload)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to marshal upload", err)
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
		return apperrors.WrapError(apperrors.ErrDBQueryFailed.Code, "Failed to create upload with condition", err)
	}

	return nil
}
