package s3

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
	apperrors "github.com/y_sarthak/sanemi/internal/errors"
)

type s3Service struct {
	client    *s3.Client
	presigner *s3.PresignClient
	config    S3Config
}

// NewS3Service creates a new S3 service
func NewS3Service(client *s3.Client, config S3Config) ports.S3Service {
	presigner := s3.NewPresignClient(client)
	return &s3Service{
		client:    client,
		presigner: presigner,
		config:    config,
	}
}

// InitiateMultipartUpload initiates a multipart upload in S3
func (s *s3Service) InitiateMultipartUpload(ctx context.Context, key string, contentType string) (string, error) {
	input := &s3.CreateMultipartUploadInput{
		Bucket:      aws.String(s.config.BucketName),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}

	result, err := s.client.CreateMultipartUpload(ctx, input)
	if err != nil {
		return "", apperrors.WrapError(apperrors.ErrS3InitFailed.Code, apperrors.ErrS3InitFailed.Message, err)
	}

	return *result.UploadId, nil
}

// GeneratePresignedURL generates a presigned URL for uploading a part
func (s *s3Service) GeneratePresignedURL(ctx context.Context, uploadID string, key string, partNumber int, expiry time.Duration) (string, error) {
	input := &s3.UploadPartInput{
		Bucket:     aws.String(s.config.BucketName),
		Key:        aws.String(key),
		PartNumber: aws.Int32(int32(partNumber)),
		UploadId:   aws.String(uploadID),
	}

	presignedRequest, err := s.presigner.PresignUploadPart(ctx, input, func(opts *s3.PresignOptions) {
		opts.Expires = expiry
	})
	if err != nil {
		return "", apperrors.WrapError(apperrors.ErrS3PresignFailed.Code, apperrors.ErrS3PresignFailed.Message, err)
	}

	return presignedRequest.URL, nil
}

// CompleteMultipartUpload completes a multipart upload by merging all parts
func (s *s3Service) CompleteMultipartUpload(ctx context.Context, uploadID string, key string, parts []ports.PartETag) error {
	completedParts := make([]types.CompletedPart, len(parts))
	for i, part := range parts {
		completedParts[i] = types.CompletedPart{
			ETag:       aws.String(part.ETag),
			PartNumber: aws.Int32(int32(part.PartNumber)),
		}
	}

	input := &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(s.config.BucketName),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: completedParts,
		},
	}

	_, err := s.client.CompleteMultipartUpload(ctx, input)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrS3MergeFailed.Code, apperrors.ErrS3MergeFailed.Message, err)
	}

	return nil
}

// GeneratePresignedDownloadURL generates a presigned URL for downloading an object from S3
func (s *s3Service) GeneratePresignedDownloadURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.config.BucketName),
		Key:    aws.String(key),
	}

	presignedRequest, err := s.presigner.PresignGetObject(ctx, input, func(opts *s3.PresignOptions) {
		opts.Expires = expiry
	})
	if err != nil {
		return "", apperrors.WrapError(apperrors.ErrS3PresignFailed.Code, apperrors.ErrS3PresignFailed.Message, err)
	}

	return presignedRequest.URL, nil
}

// AbortMultipartUpload aborts an incomplete multipart upload and deletes all uploaded parts
func (s *s3Service) AbortMultipartUpload(ctx context.Context, uploadID string, key string) error {
	input := &s3.AbortMultipartUploadInput{
		Bucket:   aws.String(s.config.BucketName),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
	}

	_, err := s.client.AbortMultipartUpload(ctx, input)
	if err != nil {
		return apperrors.WrapError(apperrors.ErrS3AbortFailed.Code, apperrors.ErrS3AbortFailed.Message, err)
	}

	return nil
}
