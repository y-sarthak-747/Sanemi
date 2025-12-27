# Sanemi Video Upload System - Environment Variables Configuration
# 
# Usage:
#   export $(cat env.sh | grep -v '^#' | xargs)
#   or use a tool like direnv, or load in your application

# =============================================================================
# Server Configuration
# =============================================================================

# HTTP server port
PORT=8080

# =============================================================================
# AWS Configuration
# =============================================================================

# AWS region for DynamoDB and S3
AWS_REGION=ap-south-1

# =============================================================================
# DynamoDB Configuration
# =============================================================================

# DynamoDB table name for uploads
DYNAMODB_TABLE_UPLOADS=uploads

# DynamoDB table name for chunks
DYNAMODB_TABLE_CHUNKS=chunks

# =============================================================================
# S3 Configuration
# =============================================================================

# S3 bucket name (REQUIRED)
S3_BUCKET_NAME=sarthak-sample-v2

# Presigned URL expiry time in minutes
# Should match UPLOAD_EXPIRY_MINUTES
S3_PRESIGN_EXPIRY_MINUTES=5

# =============================================================================
# Upload Configuration
# =============================================================================

# Chunk size in bytes (10485760 = 10MB)
UPLOAD_CHUNK_SIZE=10485760

# Upload expiry time in minutes
# This determines how long uploads remain valid before expiration
UPLOAD_EXPIRY_MINUTES=5

# =============================================================================
# Time Bucket Configuration
# =============================================================================

# Time bucket window in minutes
# Used for efficient DynamoDB queries in cron job
TIME_BUCKET_MINUTES=5

# =============================================================================
# Cron Job Configuration
# =============================================================================

# Cron job interval in minutes
# Should match UPLOAD_EXPIRY_MINUTES
# Processes expired uploads at this interval
CRON_INTERVAL_MINUTES=5
