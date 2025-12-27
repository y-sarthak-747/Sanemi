# Sanemi Video Upload System - Environment Variables Example
# 
# Copy this file to env.sh and update with your values:
#   cp env.example.sh env.sh
#   nano env.sh
#
# Then load it:
#   export $(cat env.sh | grep -v '^#' | xargs)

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

# REQUIRED: Set your S3 bucket name
S3_BUCKET_NAME=sarthak-sample-v1

# Presigned URL expiry time in minutes
# Should match UPLOAD_EXPIRY_MINUTES
S3_PRESIGN_EXPIRY_MINUTES=60

# =============================================================================
# Upload Configuration
# =============================================================================

# Chunk size in bytes (10485760 = 10MB)
UPLOAD_CHUNK_SIZE=10485760

# Upload expiry time in minutes
# This determines how long uploads remain valid before expiration
UPLOAD_EXPIRY_MINUTES=60

# =============================================================================
# Time Bucket Configuration
# =============================================================================

# Time bucket window in minutes
# Used for efficient DynamoDB queries in cron job
TIME_BUCKET_MINUTES=15

# =============================================================================
# Cron Job Configuration
# =============================================================================

# Cron job interval in minutes
# Should match UPLOAD_EXPIRY_MINUTES
# Processes expired uploads at this interval
CRON_INTERVAL_MINUTES=60
