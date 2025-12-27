package services

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/y_sarthak/sanemi/internal/adapters/dynamodb"
	"github.com/y_sarthak/sanemi/internal/constants"
	"github.com/y_sarthak/sanemi/internal/domain/entities"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
	"github.com/y_sarthak/sanemi/internal/errors"
	"github.com/y_sarthak/sanemi/pkg/utils"
)

// uploadService implements the UploadService interface
type uploadService struct {
	uploadRepo        ports.UploadRepository
	chunkRepo         ports.ChunkRepository
	s3Service         ports.S3Service
	chunkSize         int64
	expiryDuration    time.Duration
	timeBucketMinutes int
}

// NewUploadService creates a new upload service
func NewUploadService(
	uploadRepo ports.UploadRepository,
	chunkRepo ports.ChunkRepository,
	s3Service ports.S3Service,
	chunkSize int64,
	expiryDuration time.Duration,
	timeBucketMinutes int,
) ports.UploadService {
	return &uploadService{
		uploadRepo:        uploadRepo,
		chunkRepo:         chunkRepo,
		s3Service:         s3Service,
		chunkSize:         chunkSize,
		expiryDuration:    expiryDuration,
		timeBucketMinutes: timeBucketMinutes,
	}
}

// InitUpload implements the InitUpload flow
func (s *uploadService) InitUpload(ctx context.Context, req ports.InitUploadRequest) (*ports.InitUploadResponse, error) {
	log.Printf("[INFO] [UPLOAD] InitUpload request received: FileName=%s, FileSize=%d, ContentType=%s, IdempotencyID=%s",
		req.FileName, req.FileSize, req.ContentType, req.IdempotencyID)

	// Check if idempotency already exists (using PK lookup)
	existingUpload, err := s.uploadRepo.GetByIdempotencyID(ctx, req.IdempotencyID)
	if err == nil && existingUpload != nil {
		log.Printf("[WARN] [UPLOAD] Idempotency ID already exists: IdempotencyID=%s, ExistingUploadID=%s",
			req.IdempotencyID, existingUpload.ID)
		return nil, errors.ErrUploadIdempotencyExists
	}

	// Generate upload identifiers
	uploadID := utils.GenerateUploadID()
	s3Key := utils.GenerateS3Key(req.FileName, uploadID)
	timeBucket := utils.CalculateTimeBucket(time.Now(), s.timeBucketMinutes)

	log.Printf("[INFO] [UPLOAD] Generated upload identifiers: UploadID=%s, S3Key=%s, TimeBucket=%s",
		uploadID, s3Key, timeBucket)

	// Initiate S3 multipart upload
	s3UploadID, err := s.initiateS3Upload(ctx, s3Key, req.ContentType)
	if err != nil {
		log.Printf("[ERROR] [UPLOAD] Failed to initiate S3 multipart upload: UploadID=%s, S3Key=%s, Error=%v",
			uploadID, s3Key, err)
		return nil, err
	}

	log.Printf("[INFO] [UPLOAD] S3 multipart upload initiated: UploadID=%s, S3UploadID=%s", uploadID, s3UploadID)

	// Create and persist upload entity with conditional write to ensure idempotency uniqueness
	now := time.Now()
	expiryAt := now.Add(s.expiryDuration)
	if _, err := s.createUploadEntityWithCondition(ctx, req, uploadID, s3Key, s3UploadID, timeBucket, now, expiryAt); err != nil {
		log.Printf("[ERROR] [UPLOAD] Failed to create upload entity: UploadID=%s, Error=%v", uploadID, err)
		return nil, err
	}

	log.Printf("[INFO] [UPLOAD] Upload entity created: UploadID=%s, Status=%s, ExpiryAt=%s",
		uploadID, constants.StatusInProgress, expiryAt.Format(time.RFC3339))

	// Create chunks and generate presigned URLs
	chunks, err := s.createChunks(ctx, uploadID, s3UploadID, s3Key, req.FileSize, now, expiryAt)
	if err != nil {
		log.Printf("[ERROR] [UPLOAD] Failed to create chunks: UploadID=%s, Error=%v", uploadID, err)
		return nil, err
	}

	log.Printf("[INFO] [UPLOAD] Upload initialized successfully: UploadID=%s, Chunks=%d, ExpiryAt=%s",
		uploadID, len(chunks), expiryAt.Format(time.RFC3339))

	return &ports.InitUploadResponse{
		UploadID: uploadID,
		Chunks:   chunks,
		ExpiryAt: expiryAt,
	}, nil
}

// initiateS3Upload initiates a multipart upload in S3
func (s *uploadService) initiateS3Upload(ctx context.Context, s3Key, contentType string) (string, error) {
	s3UploadID, err := s.s3Service.InitiateMultipartUpload(ctx, s3Key, contentType)
	if err != nil {
		return "", errors.WrapError(errors.ErrS3InitFailed.Code, errors.ErrS3InitFailed.Message, err)
	}
	return s3UploadID, nil
}

// createUploadEntityWithCondition creates and persists the upload entity with conditional write
// Ensures idempotency_id uniqueness at database level
func (s *uploadService) createUploadEntityWithCondition(
	ctx context.Context,
	req ports.InitUploadRequest,
	uploadID, s3Key, s3UploadID, timeBucket string,
	now time.Time,
	expiryAt time.Time,
) (*entities.Upload, error) {
	upload := &entities.Upload{
		ID:            uploadID,
		FileName:      req.FileName,
		CreatedAt:     now,
		UpdatedAt:     now,
		FileSize:      req.FileSize,
		ContentType:   req.ContentType,
		S3UploadID:    s3UploadID,
		ExpiryAt:      expiryAt,
		Status:        constants.StatusInProgress,
		IdempotencyID: req.IdempotencyID,
		S3Key:         s3Key,
		TimeBucket:    timeBucket,
		Metadata:      make(map[string]string),
	}

	if err := upload.Validate(); err != nil {
		return nil, errors.WrapError(errors.ErrValidationFailed.Code, errors.ErrValidationFailed.Message, err)
	}

	// Create upload with conditional write to ensure idempotency_id uniqueness
	if err := s.uploadRepo.CreateWithCondition(ctx, upload, dynamodb.ConditionIdempotencyNotExists); err != nil {
		if err == errors.ErrDBConditionFailed {
			return nil, errors.ErrUploadIdempotencyExists
		}
		return nil, errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to create upload", err)
	}

	return upload, nil
}

// createChunks creates all chunks for the upload and generates presigned URLs
// Simplified approach: prepare all chunks, then create them with conditional writes
func (s *uploadService) createChunks(
	ctx context.Context,
	uploadID, s3UploadID, s3Key string,
	fileSize int64,
	now time.Time,
	expiryAt time.Time,
) ([]ports.ChunkInfo, error) {
	numChunks := utils.CalculateNumChunks(fileSize, s.chunkSize)
	log.Printf("[INFO] [UPLOAD] Creating chunks: UploadID=%s, TotalChunks=%d, FileSize=%d, ChunkSize=%d",
		uploadID, numChunks, fileSize, s.chunkSize)

	// Step 1: Prepare all chunks
	chunks := make([]*entities.Chunk, 0, numChunks)
	chunkInfos := make([]ports.ChunkInfo, 0, numChunks)

	for partNumber := 1; partNumber <= numChunks; partNumber++ {
		// Generate presigned URL for this chunk
		preSignedURL, err := s.s3Service.GeneratePresignedURL(
			ctx,
			s3UploadID,
			s3Key,
			partNumber,
			s.expiryDuration,
		)
		if err != nil {
			log.Printf("[ERROR] [UPLOAD] Failed to generate presigned URL: UploadID=%s, PartNumber=%d, Error=%v",
				uploadID, partNumber, err)
			return nil, errors.WrapError(errors.ErrS3PresignFailed.Code, errors.ErrS3PresignFailed.Message, err)
		}

		// Prepare chunk
		chunkSize := utils.CalculateChunkSize(fileSize, s.chunkSize, partNumber, numChunks)
		chunk := &entities.Chunk{
			UploadID:     uploadID,
			PartNumber:   partNumber,
			CreatedAt:    now,
			UpdatedAt:    now,
			ChunkSize:    chunkSize,
			PreSignedURL: preSignedURL,
			ExpiryAt:     expiryAt,
			Status:       constants.StatusPending,
		}
		if err := chunk.Validate(); err != nil {
			log.Printf("[ERROR] [UPLOAD] Chunk validation failed: UploadID=%s, PartNumber=%d, Error=%v",
				uploadID, partNumber, err)
			return nil, errors.WrapError(errors.ErrValidationFailed.Code, errors.ErrValidationFailed.Message, err)
		}
		chunks = append(chunks, chunk)

		chunkInfos = append(chunkInfos, ports.ChunkInfo{
			PartNumber:   partNumber,
			PreSignedURL: preSignedURL,
			ExpiryAt:     expiryAt,
		})
	}

	log.Printf("[INFO] [UPLOAD] Generated presigned URLs for %d chunks: UploadID=%s", numChunks, uploadID)

	// Step 2: Create all chunks with conditional writes (enforces uploadId + partNumber uniqueness)
	for _, chunk := range chunks {
		if err := s.chunkRepo.CreateWithCondition(ctx, chunk, dynamodb.ConditionPartNumberNotExists); err != nil {
			log.Printf("[ERROR] [UPLOAD] Failed to create chunk: UploadID=%s, PartNumber=%d, Error=%v",
				uploadID, chunk.PartNumber, err)
			return nil, errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to create chunk with condition", err)
		}
	}

	log.Printf("[INFO] [UPLOAD] Successfully created %d chunks in database: UploadID=%s", numChunks, uploadID)
	return chunkInfos, nil
}

// HandleCallback implements the callback flow
// Handles partial failures and retries gracefully through unified flow
func (s *uploadService) HandleCallback(ctx context.Context, req ports.CallbackRequest) (*ports.CallbackResponse, error) {
	log.Printf("[INFO] [CALLBACK] Callback request received: UploadID=%s, Parts=%d", req.UploadID, len(req.Parts))

	upload, err := s.uploadRepo.GetByID(ctx, req.UploadID)
	if err != nil {
		log.Printf("[ERROR] [CALLBACK] Upload not found: UploadID=%s, Error=%v", req.UploadID, err)
		return nil, errors.ErrUploadNotFound
	}

	log.Printf("[INFO] [CALLBACK] Upload found: UploadID=%s, Status=%s, FileName=%s",
		upload.ID, upload.Status, upload.FileName)

	// Check if upload is already completed
	if err := s.checkUploadAlreadyCompleted(upload); err != nil {
		log.Printf("[WARN] [CALLBACK] Upload already completed: UploadID=%s", upload.ID)
		return nil, err
	}

	// Get all chunks and organize by status
	chunkStatus, err := s.getChunksByStatus(ctx, req.UploadID)
	if err != nil {
		log.Printf("[ERROR] [CALLBACK] Failed to get chunks: UploadID=%s, Error=%v", req.UploadID, err)
		return nil, err
	}

	log.Printf("[INFO] [CALLBACK] Chunk status: UploadID=%s, Total=%d, Pending=%d, Success=%d",
		req.UploadID, len(chunkStatus.allChunks), len(chunkStatus.pendingChunks), len(chunkStatus.successChunks))

	// Validate request against chunks (works for both normal and retry scenarios)
	if err := s.validateCallbackRequestWithPartialFailures(req, chunkStatus); err != nil {
		log.Printf("[ERROR] [CALLBACK] Validation failed: UploadID=%s, Error=%v", req.UploadID, err)
		return nil, err
	}

	// Update PENDING chunks and prepare part ETags (handles retry by using existing SUCCESS ETags)
	partETags, err := s.updatePendingChunksWithETags(ctx, req.Parts, chunkStatus)
	if err != nil {
		log.Printf("[ERROR] [CALLBACK] Failed to update chunks: UploadID=%s, Error=%v", req.UploadID, err)
		return nil, err
	}

	log.Printf("[INFO] [CALLBACK] Updated chunks and prepared %d part ETags: UploadID=%s", len(partETags), req.UploadID)

	// Complete upload (S3 merge + status update)
	if err := s.completeUpload(ctx, upload, s.sortPartETags(partETags)); err != nil {
		log.Printf("[ERROR] [CALLBACK] Failed to complete upload: UploadID=%s, Error=%v", req.UploadID, err)
		return nil, err
	}

	log.Printf("[INFO] [CALLBACK] Upload completed successfully: UploadID=%s", req.UploadID)

	return &ports.CallbackResponse{
		Status:  constants.StatusSuccess,
		Message: "Upload completed successfully",
	}, nil
}

// chunkStatusInfo holds organized chunk information
type chunkStatusInfo struct {
	allChunks          []*entities.Chunk
	pendingChunks      map[int]*entities.Chunk
	successChunks      map[int]*entities.Chunk
	allChunksByPartNum map[int]*entities.Chunk
}

// getChunksByStatus fetches all chunks and organizes them by status
func (s *uploadService) getChunksByStatus(ctx context.Context, uploadID string) (*chunkStatusInfo, error) {
	allChunks, err := s.chunkRepo.GetByUploadID(ctx, uploadID)
	if err != nil {
		return nil, errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to get chunks", err)
	}

	info := &chunkStatusInfo{
		allChunks:          allChunks,
		pendingChunks:      make(map[int]*entities.Chunk),
		successChunks:      make(map[int]*entities.Chunk),
		allChunksByPartNum: make(map[int]*entities.Chunk),
	}

	for _, chunk := range allChunks {
		info.allChunksByPartNum[chunk.PartNumber] = chunk
		switch chunk.Status {
		case constants.StatusPending:
			info.pendingChunks[chunk.PartNumber] = chunk
		case constants.StatusChunksSuccess:
			info.successChunks[chunk.PartNumber] = chunk
		}
	}

	return info, nil
}

// checkUploadAlreadyCompleted checks if upload is already completed
func (s *uploadService) checkUploadAlreadyCompleted(upload *entities.Upload) error {
	if upload.Status == constants.StatusSuccess {
		return errors.WrapError(
			errors.ErrUploadInvalidStatus.Code,
			"Upload is already completed. No action needed.",
			nil,
		)
	}
	return nil
}

// validateCallbackRequestWithPartialFailures validates request handling partial failures
// - All PENDING chunks must be present in request
// - No extra parts (parts that don't correspond to any chunk)
func (s *uploadService) validateCallbackRequestWithPartialFailures(
	req ports.CallbackRequest,
	chunkStatus *chunkStatusInfo,
) error {
	receivedPartNumbers := make(map[int]bool)
	for _, part := range req.Parts {
		receivedPartNumbers[part.PartNumber] = true
	}

	missingPendingParts := s.findMissingPendingParts(receivedPartNumbers, chunkStatus.pendingChunks)
	extraParts := s.findExtraParts(req.Parts, chunkStatus.allChunksByPartNum)

	if len(missingPendingParts) > 0 || len(extraParts) > 0 {
		return s.buildValidationError(missingPendingParts, extraParts, chunkStatus.allChunksByPartNum)
	}

	return nil
}

// findMissingPendingParts finds PENDING chunks that are missing from the request
func (s *uploadService) findMissingPendingParts(receivedPartNumbers map[int]bool, pendingChunks map[int]*entities.Chunk) []int {
	missingParts := make([]int, 0)
	for partNum := range pendingChunks {
		if !receivedPartNumbers[partNum] {
			missingParts = append(missingParts, partNum)
		}
	}
	return missingParts
}

// findExtraParts finds parts in request that don't correspond to any chunk
func (s *uploadService) findExtraParts(parts []ports.PartData, allChunksByPartNum map[int]*entities.Chunk) []int {
	extraParts := make([]int, 0)
	for _, part := range parts {
		if _, exists := allChunksByPartNum[part.PartNumber]; !exists {
			extraParts = append(extraParts, part.PartNumber)
		}
	}
	return extraParts
}

// buildValidationError builds a comprehensive validation error message
func (s *uploadService) buildValidationError(missingPendingParts, extraParts []int, allChunksByPartNum map[int]*entities.Chunk) error {
	errorMsg := ""

	if len(missingPendingParts) > 0 {
		errorMsg = fmt.Sprintf("Missing ETags for pending chunk part numbers: %v", missingPendingParts)
	}

	if len(extraParts) > 0 {
		if errorMsg != "" {
			errorMsg += ". "
		}
		errorMsg += fmt.Sprintf("Extra part numbers (no corresponding chunk): %v", extraParts)
	}

	// Build cumulative message showing what chunks we have
	allPartNumbers := make([]int, 0, len(allChunksByPartNum))
	for partNum := range allChunksByPartNum {
		allPartNumbers = append(allPartNumbers, partNum)
	}
	sort.Ints(allPartNumbers)

	errorMsg += fmt.Sprintf(". Expected part numbers: %v", allPartNumbers)
	errorMsg += ". Please send the correct payload with all required parts."

	return errors.WrapError(
		errors.ErrValidationFailed.Code,
		errorMsg,
		nil,
	)
}

// updatePendingChunksWithETags updates only PENDING chunks with ETags
// Also includes SUCCESS chunks' ETags for S3 merge
func (s *uploadService) updatePendingChunksWithETags(
	ctx context.Context,
	parts []ports.PartData,
	chunkStatus *chunkStatusInfo,
) ([]ports.PartETag, error) {
	partETags := make([]ports.PartETag, 0, len(chunkStatus.allChunks))
	now := time.Now()
	updatedCount := 0
	reusedCount := 0

	for _, part := range parts {
		// Update PENDING chunks
		if chunk, isPending := chunkStatus.pendingChunks[part.PartNumber]; isPending {
			if err := s.updateChunkWithETag(ctx, chunk, part.ETag, now); err != nil {
				log.Printf("[ERROR] [CALLBACK] Failed to update chunk: UploadID=%s, PartNumber=%d, Error=%v",
					chunk.UploadID, chunk.PartNumber, err)
				return nil, err
			}
			updatedCount++
			log.Printf("[INFO] [CALLBACK] Updated chunk: UploadID=%s, PartNumber=%d, Status=%s",
				chunk.UploadID, chunk.PartNumber, constants.StatusChunksSuccess)
			partETags = append(partETags, ports.PartETag{
				PartNumber: chunk.PartNumber,
				ETag:       chunk.ETag,
			})
		} else if chunk, isSuccess := chunkStatus.successChunks[part.PartNumber]; isSuccess {
			// Chunk already SUCCESS, use existing ETag
			reusedCount++
			log.Printf("[INFO] [CALLBACK] Reusing existing SUCCESS chunk: UploadID=%s, PartNumber=%d",
				chunk.UploadID, chunk.PartNumber)
			partETags = append(partETags, ports.PartETag{
				PartNumber: chunk.PartNumber,
				ETag:       chunk.ETag,
			})
		}
		// If part doesn't match any chunk, skip (shouldn't happen after validation)
	}

	log.Printf("[INFO] [CALLBACK] Chunk updates completed: Updated=%d, Reused=%d, TotalParts=%d",
		updatedCount, reusedCount, len(partETags))

	return partETags, nil
}

// updateChunkWithETag updates a chunk with ETag and marks it as SUCCESS
func (s *uploadService) updateChunkWithETag(ctx context.Context, chunk *entities.Chunk, eTag string, now time.Time) error {
	chunk.ETag = eTag
	chunk.Status = constants.StatusChunksSuccess
	chunk.UpdatedAt = now

	if err := s.chunkRepo.Update(ctx, chunk); err != nil {
		return errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to update chunk", err)
	}
	return nil
}

// sortPartETags sorts part ETags by part number (S3 requirement)
func (s *uploadService) sortPartETags(partETags []ports.PartETag) []ports.PartETag {
	sortedParts := make([]ports.PartETag, len(partETags))
	partMap := make(map[int]ports.PartETag)
	for _, part := range partETags {
		partMap[part.PartNumber] = part
	}
	for i := 1; i <= len(partETags); i++ {
		sortedParts[i-1] = partMap[i]
	}
	return sortedParts
}

// completeUpload completes S3 multipart upload and updates upload status to SUCCESS
func (s *uploadService) completeUpload(ctx context.Context, upload *entities.Upload, sortedParts []ports.PartETag) error {
	log.Printf("[INFO] [CALLBACK] Starting S3 multipart upload completion: UploadID=%s, S3UploadID=%s, S3Key=%s, Parts=%d",
		upload.ID, upload.S3UploadID, upload.S3Key, len(sortedParts))

	// Complete S3 multipart upload
	if err := s.s3Service.CompleteMultipartUpload(ctx, upload.S3UploadID, upload.S3Key, sortedParts); err != nil {
		log.Printf("[ERROR] [CALLBACK] Failed to complete S3 multipart upload: UploadID=%s, Error=%v", upload.ID, err)
		return errors.WrapError(errors.ErrS3MergeFailed.Code, errors.ErrS3MergeFailed.Message, err)
	}

	log.Printf("[INFO] [CALLBACK] S3 multipart upload completed successfully: UploadID=%s, S3Key=%s", upload.ID, upload.S3Key)

	// Update upload status to SUCCESS
	upload.Status = constants.StatusSuccess
	upload.UpdatedAt = time.Now()
	if err := s.uploadRepo.Update(ctx, upload); err != nil {
		log.Printf("[ERROR] [CALLBACK] Failed to update upload status: UploadID=%s, Error=%v", upload.ID, err)
		return errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to update upload", err)
	}

	log.Printf("[INFO] [CALLBACK] Upload status updated to SUCCESS: UploadID=%s", upload.ID)
	return nil
}

// GetVideo retrieves a presigned URL for downloading a video by upload ID
func (s *uploadService) GetVideo(ctx context.Context, uploadID string) (*ports.GetVideoResponse, error) {
	log.Printf("[INFO] [GET_VIDEO] GetVideo request received: UploadID=%s", uploadID)

	// Get upload by ID
	upload, err := s.uploadRepo.GetByID(ctx, uploadID)
	if err != nil {
		log.Printf("[ERROR] [GET_VIDEO] Upload not found: UploadID=%s, Error=%v", uploadID, err)
		return nil, errors.ErrUploadNotFound
	}

	log.Printf("[INFO] [GET_VIDEO] Upload found: UploadID=%s, Status=%s, FileName=%s",
		upload.ID, upload.Status, upload.FileName)

	// Check if upload is completed (only allow download for successful uploads)
	if upload.Status != constants.StatusSuccess {
		log.Printf("[WARN] [GET_VIDEO] Upload not completed: UploadID=%s, Status=%s", upload.ID, upload.Status)
		return nil, errors.WrapError(
			errors.ErrUploadInvalidStatus.Code,
			"Video is not available for download. Upload must be completed successfully.",
			nil,
		)
	}

	// Check if upload has expired
	if upload.IsExpired() {
		log.Printf("[WARN] [GET_VIDEO] Upload expired: UploadID=%s, ExpiryAt=%s", upload.ID, upload.ExpiryAt.Format(time.RFC3339))
		return nil, errors.ErrUploadExpired
	}

	// Generate presigned download URL
	presignedURL, err := s.s3Service.GeneratePresignedDownloadURL(ctx, upload.S3Key, s.expiryDuration)
	if err != nil {
		log.Printf("[ERROR] [GET_VIDEO] Failed to generate presigned URL: UploadID=%s, S3Key=%s, Error=%v",
			upload.ID, upload.S3Key, err)
		return nil, err
	}

	expiresAt := time.Now().Add(s.expiryDuration)
	log.Printf("[INFO] [GET_VIDEO] Presigned URL generated successfully: UploadID=%s, ExpiresAt=%s",
		upload.ID, expiresAt.Format(time.RFC3339))

	return &ports.GetVideoResponse{
		UploadID:     upload.ID,
		PresignedURL: presignedURL,
		FileName:     upload.FileName,
		ContentType:  upload.ContentType,
		FileSize:     upload.FileSize,
		ExpiresAt:    expiresAt,
	}, nil
}

// CancelUpload cancels an upload and aborts the multipart upload in S3
func (s *uploadService) CancelUpload(ctx context.Context, uploadID string) (*ports.CancelUploadResponse, error) {
	log.Printf("[INFO] [CANCEL] CancelUpload request received: UploadID=%s", uploadID)

	// Get upload by ID
	upload, err := s.uploadRepo.GetByID(ctx, uploadID)
	if err != nil {
		log.Printf("[ERROR] [CANCEL] Upload not found: UploadID=%s, Error=%v", uploadID, err)
		return nil, errors.ErrUploadNotFound
	}

	log.Printf("[INFO] [CANCEL] Upload found: UploadID=%s, Status=%s, FileName=%s",
		upload.ID, upload.Status, upload.FileName)

	// Check if upload is already cancelled (idempotency)
	if upload.Status == constants.StatusCancelled {
		log.Printf("[WARN] [CANCEL] Upload already cancelled: UploadID=%s", upload.ID)
		return nil, errors.ErrUploadAlreadyCancelled
	}

	// Check if upload is already in final state (SUCCESS or FAILED)
	if upload.IsFinalStatus() {
		log.Printf("[WARN] [CANCEL] Upload already in final state: UploadID=%s, Status=%s", upload.ID, upload.Status)
		return nil, errors.WrapError(
			errors.ErrUploadInvalidStatus.Code,
			fmt.Sprintf("Upload is already %s and cannot be cancelled", upload.Status),
			nil,
		)
	}

	// Check if upload has expired (only allow cancellation before expiry)
	if upload.IsExpired() {
		log.Printf("[WARN] [CANCEL] Upload expired: UploadID=%s, ExpiryAt=%s", upload.ID, upload.ExpiryAt.Format(time.RFC3339))
		return nil, errors.ErrUploadExpiredCannotCancel
	}

	// Abort multipart upload in S3 (this deletes all uploaded parts)
	if upload.S3UploadID != "" {
		log.Printf("[INFO] [CANCEL] Aborting multipart upload in S3: UploadID=%s, S3UploadID=%s, S3Key=%s",
			upload.ID, upload.S3UploadID, upload.S3Key)
		if err := s.s3Service.AbortMultipartUpload(ctx, upload.S3UploadID, upload.S3Key); err != nil {
			log.Printf("[ERROR] [CANCEL] Failed to abort multipart upload in S3: UploadID=%s, S3UploadID=%s, Error=%v",
				upload.ID, upload.S3UploadID, err)
			return nil, err // Return error so client can retry
		}
		log.Printf("[INFO] [CANCEL] Successfully aborted multipart upload in S3: UploadID=%s, S3UploadID=%s",
			upload.ID, upload.S3UploadID)
	}

	// Get all chunks to update their status
	chunks, err := s.chunkRepo.GetByUploadID(ctx, upload.ID)
	if err != nil {
		log.Printf("[ERROR] [CANCEL] Failed to get chunks: UploadID=%s, Error=%v", upload.ID, err)
		return nil, errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to get chunks", err)
	}

	// Update upload status to CANCELLED
	now := time.Now()
	upload.Status = constants.StatusCancelled
	upload.UpdatedAt = now
	if err := s.uploadRepo.Update(ctx, upload); err != nil {
		log.Printf("[ERROR] [CANCEL] Failed to update upload status to CANCELLED: UploadID=%s, Error=%v", upload.ID, err)
		return nil, errors.WrapError(errors.ErrDBQueryFailed.Code, "Failed to update upload status", err)
	}

	log.Printf("[INFO] [CANCEL] Upload status updated to CANCELLED: UploadID=%s", upload.ID)

	// Update all pending chunks to FAILED
	pendingChunksUpdated := 0
	for _, chunk := range chunks {
		if chunk.Status == constants.StatusPending {
			chunk.Status = constants.StatusFailed
			chunk.UpdatedAt = now
			if err := s.chunkRepo.Update(ctx, chunk); err != nil {
				log.Printf("[WARN] [CANCEL] Failed to update chunk status: UploadID=%s, PartNumber=%d, Error=%v",
					upload.ID, chunk.PartNumber, err)
			} else {
				pendingChunksUpdated++
			}
		}
	}

	if pendingChunksUpdated > 0 {
		log.Printf("[INFO] [CANCEL] Updated %d pending chunk(s) to FAILED for upload %s", pendingChunksUpdated, upload.ID)
	}

	log.Printf("[INFO] [CANCEL] Upload cancelled successfully: UploadID=%s", upload.ID)

	return &ports.CancelUploadResponse{
		Status:  constants.StatusCancelled,
		Message: "Upload cancelled successfully",
	}, nil
}
