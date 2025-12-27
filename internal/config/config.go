package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds application configuration loaded from environment variables
type Config struct {
	Server     ServerConfig
	DynamoDB   DynamoDBConfig
	S3         S3Config
	Upload     UploadConfig
	Cron       CronConfig
	TimeBucket TimeBucketConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string // PORT environment variable
}

// DynamoDBConfig holds DynamoDB configuration
type DynamoDBConfig struct {
	Region       string // AWS_REGION environment variable
	TableUploads string // DYNAMODB_TABLE_UPLOADS environment variable
	TableChunks  string // DYNAMODB_TABLE_CHUNKS environment variable
}

// S3Config holds S3 configuration
type S3Config struct {
	BucketName    string        // S3_BUCKET_NAME environment variable (required)
	Region        string        // AWS_REGION environment variable
	PresignExpiry time.Duration // S3_PRESIGN_EXPIRY_MINUTES environment variable
}

// UploadConfig holds upload-specific configuration
type UploadConfig struct {
	ChunkSize      int64         // UPLOAD_CHUNK_SIZE environment variable (in bytes)
	ExpiryDuration time.Duration // UPLOAD_EXPIRY_MINUTES environment variable
}

// CronConfig holds CRON job configuration
type CronConfig struct {
	IntervalMinutes int // CRON_INTERVAL_MINUTES environment variable
}

// TimeBucketConfig holds time bucket configuration
type TimeBucketConfig struct {
	Minutes int // TIME_BUCKET_MINUTES environment variable
}

// Environment variable names
const (
	// Server
	EnvPort = "PORT"

	// AWS/DynamoDB
	EnvAWSRegion            = "AWS_REGION"
	EnvDynamoDBTableUploads = "DYNAMODB_TABLE_UPLOADS"
	EnvDynamoDBTableChunks  = "DYNAMODB_TABLE_CHUNKS"

	// S3
	EnvS3BucketName           = "S3_BUCKET_NAME"
	EnvS3PresignExpiryMinutes = "S3_PRESIGN_EXPIRY_MINUTES"

	// Upload
	EnvUploadChunkSize     = "UPLOAD_CHUNK_SIZE"
	EnvUploadExpiryMinutes = "UPLOAD_EXPIRY_MINUTES"

	// Time Bucket
	EnvTimeBucketMinutes = "TIME_BUCKET_MINUTES"

	// CRON Configuration
	EnvCronIntervalMinutes = "CRON_INTERVAL_MINUTES"
)

// Default values
const (
	DefaultPort                   = "8080"
	DefaultAWSRegion              = "us-east-1"
	DefaultDynamoDBTableUploads   = "uploads"
	DefaultDynamoDBTableChunks    = "chunks"
	DefaultS3PresignExpiryMinutes = 1440 // 24 hours in minutes (should match upload expiry)
	DefaultUploadExpiryMinutes    = 1440 // 24 hours in minutes
	DefaultTimeBucketMinutes      = 10
	DefaultCronIntervalMinutes    = 1440 // 24 hours in minutes (should match upload expiry)
)

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	chunkSize := getEnvInt64(EnvUploadChunkSize, 5*1024*1024) // Default 5MB
	expiryMinutes := getEnvInt(EnvUploadExpiryMinutes, DefaultUploadExpiryMinutes)
	// Presigned URL TTL should match upload expiry
	presignExpiryMinutes := getEnvInt(EnvS3PresignExpiryMinutes, expiryMinutes)
	timeBucketMinutes := getEnvInt(EnvTimeBucketMinutes, DefaultTimeBucketMinutes)
	// CRON interval should match upload expiry
	cronIntervalMinutes := getEnvInt(EnvCronIntervalMinutes, expiryMinutes)

	return &Config{
		Server: ServerConfig{
			Port: getEnv(EnvPort, DefaultPort),
		},
		DynamoDB: DynamoDBConfig{
			Region:       getEnv(EnvAWSRegion, DefaultAWSRegion),
			TableUploads: getEnv(EnvDynamoDBTableUploads, DefaultDynamoDBTableUploads),
			TableChunks:  getEnv(EnvDynamoDBTableChunks, DefaultDynamoDBTableChunks),
		},
		S3: S3Config{
			BucketName:    getEnv(EnvS3BucketName, ""), // Required, no default
			Region:        getEnv(EnvAWSRegion, DefaultAWSRegion),
			PresignExpiry: time.Duration(presignExpiryMinutes) * time.Minute,
		},
		Upload: UploadConfig{
			ChunkSize:      chunkSize,
			ExpiryDuration: time.Duration(expiryMinutes) * time.Minute,
		},
		Cron: CronConfig{
			IntervalMinutes: cronIntervalMinutes,
		},
		TimeBucket: TimeBucketConfig{
			Minutes: timeBucketMinutes,
		},
	}
}

// ValidateConfig validates the configuration and returns errors for required fields
func ValidateConfig(cfg *Config) []string {
	var errors []string

	if cfg.S3.BucketName == "" {
		errors = append(errors, EnvS3BucketName+" is required")
	}

	return errors
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}
