package services

import (
	"context"
	"log"
	"sort"
	"time"

	"github.com/y_sarthak/sanemi/internal/constants"
	"github.com/y_sarthak/sanemi/internal/domain/entities"
	"github.com/y_sarthak/sanemi/internal/domain/ports"
	"github.com/y_sarthak/sanemi/pkg/utils"
)

// CronProcessor handles processing of expired uploads
type CronProcessor struct {
	uploadRepo        ports.UploadRepository
	chunkRepo         ports.ChunkRepository
	s3Service         ports.S3Service
	timeBucketMinutes int
}

// NewCronProcessor creates a new cron processor
func NewCronProcessor(uploadRepo ports.UploadRepository, chunkRepo ports.ChunkRepository, s3Service ports.S3Service, timeBucketMinutes int) *CronProcessor {
	return &CronProcessor{
		uploadRepo:        uploadRepo,
		chunkRepo:         chunkRepo,
		s3Service:         s3Service,
		timeBucketMinutes: timeBucketMinutes,
	}
}

// ProcessExpiredUploads processes expired uploads for the current and previous time buckets
// Since time_bucket is calculated from creation time, we need to check multiple buckets back
// to catch all expired items (items can be created in bucket N but expire in bucket N+1 or later)
func (cp *CronProcessor) ProcessExpiredUploads(ctx context.Context) {
	startTime := time.Now()
	now := time.Now()
	currentBucket := utils.CalculateTimeBucket(now, cp.timeBucketMinutes)

	log.Printf("[INFO] [CRON] Starting expired uploads processing: CurrentBucket=%s, Time=%s",
		currentBucket, now.Format(time.RFC3339))

	// Calculate how many buckets back we need to check
	// Since expiry is typically 5 minutes and bucket window is 5 minutes,
	// we need to check at least 2-3 buckets back to catch all expired items
	// Formula: (expiry_duration / bucket_window) + 1 for safety
	bucketsToCheck := 3 // Check current + 2 previous buckets (covers up to 10-15 minutes back)

	for i := 0; i < bucketsToCheck; i++ {
		bucketTime := now.Add(-time.Duration(i*cp.timeBucketMinutes) * time.Minute)
		bucket := utils.CalculateTimeBucket(bucketTime, cp.timeBucketMinutes)
		log.Printf("[DEBUG] [CRON] Checking bucket %d: %s", i, bucket)
		cp.processBucket(ctx, bucket, now)
	}

	duration := time.Since(startTime)
	log.Printf("[INFO] [CRON] Completed expired uploads processing: Duration=%v", duration)
}

// processBucket processes uploads in a specific time bucket
func (cp *CronProcessor) processBucket(ctx context.Context, timeBucket string, now time.Time) {
	// Query uploads by time bucket and expiry
	uploads, err := cp.uploadRepo.GetByTimeBucketAndExpiry(ctx, timeBucket, now)
	if err != nil {
		log.Printf("[ERROR] [CRON] Failed to query uploads for bucket %s: %v", timeBucket, err)
		return
	}

	log.Printf("[INFO] [CRON] Found %d upload(s) in bucket %s", len(uploads), timeBucket)

	// Filter for IN_PROGRESS status and expired
	// Use !After (equivalent to <=) to catch items that expire exactly at CRON time
	expiredCount := 0
	for _, upload := range uploads {
		if upload.Status == constants.StatusInProgress && !upload.ExpiryAt.After(now) {
			expiredCount++
			log.Printf("[INFO] [CRON] Processing expired upload: UploadID=%s, Status=%s, ExpiryAt=%s",
				upload.ID, upload.Status, upload.ExpiryAt.Format(time.RFC3339))
			cp.processExpiredUpload(ctx, upload, now)
		}
	}

	if expiredCount > 0 {
		log.Printf("[INFO] [CRON] Processed %d expired upload(s) from bucket %s", expiredCount, timeBucket)
	}
}

// processExpiredUpload processes a single expired upload
func (cp *CronProcessor) processExpiredUpload(ctx context.Context, upload *entities.Upload, now time.Time) {
	log.Printf("[INFO] [CRON] Processing expired upload: UploadID=%s, FileName=%s, FileSize=%d",
		upload.ID, upload.FileName, upload.FileSize)

	// Get all chunks for this upload
	chunks, err := cp.chunkRepo.GetByUploadID(ctx, upload.ID)
	if err != nil {
		log.Printf("[ERROR] [CRON] Failed to get chunks for upload %s: %v", upload.ID, err)
		return
	}

	log.Printf("[INFO] [CRON] Found %d chunk(s) for upload %s", len(chunks), upload.ID)

	// Check if all chunks are in CHUNKS_SUCCESS status
	allChunksSuccess := true
	pendingCount := 0
	successCount := 0
	failedCount := 0

	for _, chunk := range chunks {
		switch chunk.Status {
		case constants.StatusPending:
			pendingCount++
			allChunksSuccess = false
		case constants.StatusChunksSuccess:
			successCount++
		case constants.StatusFailed:
			failedCount++
			allChunksSuccess = false
		default:
			allChunksSuccess = false
		}
	}

	log.Printf("[INFO] [CRON] Chunk status summary for upload %s: Total=%d, Success=%d, Pending=%d, Failed=%d",
		upload.ID, len(chunks), successCount, pendingCount, failedCount)

	if allChunksSuccess && len(chunks) > 0 {
		// All chunks are successful - complete S3 merge and mark as SUCCESS
		log.Printf("[INFO] [CRON] All chunks successful for upload %s, completing S3 merge", upload.ID)
		if err := cp.completeUploadWithS3Merge(ctx, upload, chunks, now); err != nil {
			log.Printf("[ERROR] [CRON] Failed to complete upload %s: %v", upload.ID, err)
			return
		}
		log.Printf("[INFO] [CRON] Successfully marked upload %s as SUCCESS (all %d chunks completed)", upload.ID, len(chunks))
	} else {
		// Not all chunks are successful - mark as FAILED
		log.Printf("[WARN] [CRON] Not all chunks successful for upload %s, marking as FAILED", upload.ID)
		if err := cp.markUploadAsFailed(ctx, upload, chunks, now); err != nil {
			log.Printf("[ERROR] [CRON] Failed to mark upload %s as failed: %v", upload.ID, err)
			return
		}
		log.Printf("[INFO] [CRON] Marked upload %s as FAILED (%d pending, %d failed chunks)", upload.ID, pendingCount, failedCount)
	}
}

// completeUploadWithS3Merge completes the S3 multipart upload and marks the upload as SUCCESS
func (cp *CronProcessor) completeUploadWithS3Merge(ctx context.Context, upload *entities.Upload, chunks []*entities.Chunk, now time.Time) error {
	log.Printf("[INFO] [CRON] Starting S3 multipart upload completion: UploadID=%s, S3UploadID=%s, S3Key=%s, Parts=%d",
		upload.ID, upload.S3UploadID, upload.S3Key, len(chunks))

	// Reconstruct partETags for S3 merge
	partETags := make([]ports.PartETag, 0, len(chunks))
	for _, chunk := range chunks {
		if chunk.ETag == "" {
			log.Printf("[WARN] [CRON] Chunk part %d for upload %s has empty ETag, skipping", chunk.PartNumber, upload.ID)
			continue
		}
		partETags = append(partETags, ports.PartETag{
			PartNumber: chunk.PartNumber,
			ETag:       chunk.ETag,
		})
	}

	if len(partETags) != len(chunks) {
		log.Printf("[WARN] [CRON] Some chunks have empty ETags: UploadID=%s, ExpectedParts=%d, ValidParts=%d",
			upload.ID, len(chunks), len(partETags))
	}

	// Sort parts by part number for S3
	sort.Slice(partETags, func(i, j int) bool {
		return partETags[i].PartNumber < partETags[j].PartNumber
	})

	log.Printf("[INFO] [CRON] Completing S3 multipart upload: UploadID=%s, Parts=%d", upload.ID, len(partETags))

	// Complete S3 multipart upload
	if err := cp.s3Service.CompleteMultipartUpload(ctx, upload.S3UploadID, upload.S3Key, partETags); err != nil {
		log.Printf("[ERROR] [CRON] Failed to complete S3 multipart upload: UploadID=%s, Error=%v", upload.ID, err)

		// Abort the incomplete multipart upload to clean up uploaded parts
		log.Printf("[INFO] [CRON] Aborting incomplete multipart upload after merge failure: UploadID=%s, S3UploadID=%s",
			upload.ID, upload.S3UploadID)
		if abortErr := cp.s3Service.AbortMultipartUpload(ctx, upload.S3UploadID, upload.S3Key); abortErr != nil {
			log.Printf("[WARN] [CRON] Failed to abort multipart upload after merge failure (non-fatal): UploadID=%s, Error=%v",
				upload.ID, abortErr)
		} else {
			log.Printf("[INFO] [CRON] Successfully aborted multipart upload after merge failure: UploadID=%s",
				upload.ID)
		}

		upload.Status = constants.StatusFailed
		upload.UpdatedAt = now
		if updateErr := cp.uploadRepo.Update(ctx, upload); updateErr != nil {
			log.Printf("[ERROR] [CRON] Failed to update upload status after S3 merge failure: UploadID=%s, Error=%v", upload.ID, updateErr)
		}
		return err
	}

	log.Printf("[INFO] [CRON] S3 multipart upload completed successfully: UploadID=%s, S3Key=%s", upload.ID, upload.S3Key)

	// Mark upload as SUCCESS
	upload.Status = constants.StatusSuccess
	upload.UpdatedAt = now
	if err := cp.uploadRepo.Update(ctx, upload); err != nil {
		log.Printf("[ERROR] [CRON] Failed to update upload status to SUCCESS: UploadID=%s, Error=%v", upload.ID, err)
		return err
	}

	log.Printf("[INFO] [CRON] Upload marked as SUCCESS: UploadID=%s", upload.ID)
	return nil
}

// markUploadAsFailed marks the upload and pending chunks as FAILED
func (cp *CronProcessor) markUploadAsFailed(ctx context.Context, upload *entities.Upload, chunks []*entities.Chunk, now time.Time) error {
	log.Printf("[INFO] [CRON] Marking upload as FAILED: UploadID=%s", upload.ID)

	// Abort incomplete multipart upload in S3 to clean up uploaded parts
	if upload.S3UploadID != "" {
		log.Printf("[INFO] [CRON] Aborting incomplete multipart upload in S3: UploadID=%s, S3UploadID=%s, S3Key=%s",
			upload.ID, upload.S3UploadID, upload.S3Key)
		if err := cp.s3Service.AbortMultipartUpload(ctx, upload.S3UploadID, upload.S3Key); err != nil {
			log.Printf("[WARN] [CRON] Failed to abort multipart upload in S3 (non-fatal): UploadID=%s, S3UploadID=%s, Error=%v",
				upload.ID, upload.S3UploadID, err)
			// Continue with marking as failed even if abort fails
		} else {
			log.Printf("[INFO] [CRON] Successfully aborted multipart upload in S3: UploadID=%s, S3UploadID=%s",
				upload.ID, upload.S3UploadID)
		}
	}

	// Mark upload as FAILED
	upload.Status = constants.StatusFailed
	upload.UpdatedAt = now
	if err := cp.uploadRepo.Update(ctx, upload); err != nil {
		log.Printf("[ERROR] [CRON] Failed to update upload status to FAILED: UploadID=%s, Error=%v", upload.ID, err)
		return err
	}

	// Mark all pending chunks as failed
	pendingChunksUpdated := 0
	for _, chunk := range chunks {
		if chunk.Status == constants.StatusPending {
			chunk.Status = constants.StatusFailed
			chunk.UpdatedAt = now
			if err := cp.chunkRepo.Update(ctx, chunk); err != nil {
				log.Printf("[ERROR] [CRON] Failed to update chunk status: UploadID=%s, PartNumber=%d, Error=%v",
					upload.ID, chunk.PartNumber, err)
			} else {
				pendingChunksUpdated++
			}
		}
	}

	if pendingChunksUpdated > 0 {
		log.Printf("[INFO] [CRON] Updated %d pending chunk(s) to FAILED for upload %s", pendingChunksUpdated, upload.ID)
	}

	return nil
}
