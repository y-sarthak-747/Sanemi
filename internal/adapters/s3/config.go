package s3

// S3Config holds S3 configuration
type S3Config struct {
	BucketName    string
	Region        string
	PresignExpiry int // in minutes (used for logging/config, actual expiry passed to PresignUploadPart)
}
