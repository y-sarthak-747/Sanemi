# Setup Guide - Video Upload Service

This guide explains how to set up and run the video upload service both locally and using Docker.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Local Setup](#local-setup)
3. [Docker Setup](#docker-setup)
4. [Verification](#verification)
5. [Troubleshooting](#troubleshooting)

---

## Prerequisites

### Required

1. **Go 1.21+** - For local development
2. **Docker & Docker Compose** - For containerized deployment
3. **AWS Account** - With DynamoDB and S3 access
4. **AWS Credentials** - Configured via `~/.aws/credentials` or environment variables

### AWS Resources

Before running the service, ensure you have:

1. **DynamoDB Tables** - Created using the provided scripts:
   ```bash
   # Create tables with on-demand billing
   ./scripts/create-dynamodb-tables-ondemand.sh
   ```

2. **S3 Bucket** - Created and CORS configured:
   ```bash
   # Configure CORS for your bucket
   ./scripts/configure-s3-cors.sh <bucket-name> <region>
   ```

---

## Local Setup

### Step 1: Clone and Navigate

```bash
cd /path/to/video_uploading
```

### Step 2: Set Environment Variables

```bash
# Copy the example environment file
cp env.example.sh env.sh

# Edit with your values
nano env.sh  # or use your preferred editor
```

**Required Variables:**
- `S3_BUCKET_NAME` - Your S3 bucket name (REQUIRED)

**Key Variables:**
- `AWS_REGION` - AWS region (default: `ap-south-1`)
- `PORT` - Server port (default: `8080`)
- `UPLOAD_EXPIRY_MINUTES` - Upload expiry time (default: `60`)
- `S3_PRESIGN_EXPIRY_MINUTES` - Should match upload expiry
- `CRON_INTERVAL_MINUTES` - Should match upload expiry

### Step 3: Source Environment Variables

```bash
# Source the environment file
source env.sh

# Verify variables are set
echo $S3_BUCKET_NAME
```

### Step 4: Create DynamoDB Tables

```bash
# Make script executable
chmod +x scripts/create-dynamodb-tables-ondemand.sh

# Run the script (defaults to ap-south-1)
./scripts/create-dynamodb-tables-ondemand.sh

# Or specify a different region
REGION=us-east-1 ./scripts/create-dynamodb-tables-ondemand.sh
```

### Step 5: Configure S3 CORS

```bash
# Make script executable
chmod +x scripts/configure-s3-cors.sh

# Configure CORS for your bucket
./scripts/configure-s3-cors.sh <your-bucket-name> <region>
```

### Step 6: Run the Service

**Option A: Using `go run` (Development)**
```bash
go run ./cmd/server
```

**Option B: Build and Run Binary**
```bash
# Build the binary
go build -o bin/server ./cmd/server

# Run the binary
./bin/server
```

### Step 7: Verify Service is Running

You should see:
1. **Startup Banner** - ASCII art banner with service name
2. **Configuration Info** - Server port, AWS region, S3 bucket, etc.
3. **Ready Message** - "Service Ready" message with cute Kanae reference
4. **Log Messages** - HTTP server and cron job initialization

Check the health endpoint:
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{"status":"ok"}
```

---

## Docker Setup

### Step 1: Create Environment File

```bash
# Copy the example file
cp .env.example .env

# Edit with your values
nano .env  # or use your preferred editor
```

**Important**: Make sure `S3_BUCKET_NAME` is set in `.env`

### Step 2: AWS Credentials Setup

The Docker setup supports two methods:

**Method 1: Mount AWS Credentials (Recommended for Local Dev)**

The `docker-compose.yml` automatically mounts your local `~/.aws` directory. Ensure you have AWS credentials configured:

```bash
aws configure
```

**Method 2: Environment Variables**

If you prefer using environment variables, add them to your `.env` file:

```bash
AWS_ACCESS_KEY_ID=your-access-key
AWS_SECRET_ACCESS_KEY=your-secret-key
AWS_SESSION_TOKEN=your-session-token  # Optional, for temporary credentials
```

And uncomment the environment section in `docker-compose.yml`.

### Step 3: Build and Run

```bash
# Build and start the container
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the container
docker-compose down
```

### Step 4: Verify Container is Running

```bash
# Check container status
docker ps

# Check health endpoint
curl http://localhost:8080/health

# View logs
docker-compose logs -f sanemi
```

---

## Verification

### 1. Health Check

```bash
curl http://localhost:8080/health
```

Expected: `{"status":"ok"}`

### 2. Test Upload Initialization

```bash
curl -X POST http://localhost:8080/api/v1/init \
  -H "Content-Type: application/json" \
  -d '{
    "fileName": "test-video.mp4",
    "fileSize": 10485760,
    "contentType": "video/mp4",
    "idempotencyId": "test-'$(date +%s)'"
  }'
```

Expected: Response with `uploadId`, `chunks` array, and `expiryAt`

### 3. Check Logs

**Local:**
- Logs are printed to stdout/stderr
- Look for `[INFO]`, `[WARN]`, `[ERROR]` messages

**Docker:**
```bash
docker-compose logs -f
```

### 4. Verify DynamoDB Tables

```bash
# List tables
aws dynamodb list-tables --region ap-south-1

# Check uploads table
aws dynamodb describe-table --table-name uploads --region ap-south-1

# Check chunks table
aws dynamodb describe-table --table-name chunks --region ap-south-1
```

---

## Troubleshooting

### Local Setup Issues

#### 1. "S3_BUCKET_NAME not set" Error

**Problem**: Service fails to start with configuration error.

**Solution**:
```bash
# Verify environment variables are sourced
echo $S3_BUCKET_NAME

# If empty, source the env file
source env.sh

# Verify again
echo $S3_BUCKET_NAME
```

#### 2. AWS Credentials Not Found

**Problem**: Service can't connect to AWS services.

**Solution**:
```bash
# Check AWS credentials
aws sts get-caller-identity

# If not configured, set up credentials
aws configure
```

#### 3. DynamoDB Tables Not Found

**Problem**: Service fails with "table not found" errors.

**Solution**:
```bash
# Create tables using the script
./scripts/create-dynamodb-tables-ondemand.sh

# Verify tables exist
aws dynamodb list-tables --region ap-south-1
```

#### 4. Port Already in Use

**Problem**: Service fails to start because port 8080 is already in use.

**Solution**:
```bash
# Find process using port 8080
lsof -i :8080

# Kill the process or change port in env.sh
export PORT=8081
```

#### 5. S3 CORS Errors (Frontend Uploads Fail)

**Problem**: Frontend can't upload chunks to S3 due to CORS errors.

**Solution**:
```bash
# Configure CORS for your bucket
./scripts/configure-s3-cors.sh <bucket-name> <region>

# Verify CORS configuration
aws s3api get-bucket-cors --bucket <bucket-name> --region <region>
```

### Docker Setup Issues

#### 1. Container Won't Start

**Problem**: Container exits immediately or fails to start.

**Solution**:
```bash
# Check logs
docker-compose logs

# Verify .env file exists and has S3_BUCKET_NAME
cat .env | grep S3_BUCKET_NAME

# Check container status
docker ps -a
```

#### 2. AWS Connection Errors

**Problem**: Container can't connect to AWS services.

**Solution**:
```bash
# Verify AWS credentials are accessible
aws sts get-caller-identity

# Check if ~/.aws is mounted (in docker-compose.yml)
docker-compose exec sanemi ls -la /root/.aws

# Or use environment variables in .env
```

#### 3. Port Already in Use

**Problem**: Can't bind to port 8080.

**Solution**:
```bash
# Change port mapping in docker-compose.yml
ports:
  - "8081:8080"  # Use 8081 on host

# Rebuild and restart
docker-compose up -d --build
```

#### 4. Rebuild After Code Changes

**Problem**: Code changes not reflected in container.

**Solution**:
```bash
# Rebuild without cache
docker-compose build --no-cache

# Restart container
docker-compose up -d
```

### Common Issues

#### 1. Service Starts But API Calls Fail

**Check**:
- DynamoDB tables exist and are accessible
- S3 bucket exists and is accessible
- AWS credentials have proper permissions
- CORS is configured for S3 bucket

#### 2. Cron Job Not Running

**Check**:
- Logs for cron job initialization: `[INFO] Cron job started`
- `CRON_INTERVAL_MINUTES` is set correctly
- Service is running (cron runs in same process)

#### 3. Uploads Expire Too Quickly

**Check**:
- `UPLOAD_EXPIRY_MINUTES` is set appropriately
- `S3_PRESIGN_EXPIRY_MINUTES` matches upload expiry
- Time zone issues (all times are UTC)

---

## Next Steps

After successful setup:

1. **Test the APIs** - Use the Postman collection (`Sanemi_API.postman_collection.json`)
2. **Read the README** - Understand architecture, design decisions, and API details
3. **Configure Monitoring** - Set up CloudWatch or other monitoring tools
4. **Production Deployment** - Review deployment section in README

---

## Quick Reference

### Local Development

```bash
# Setup
source env.sh
./scripts/create-dynamodb-tables-ondemand.sh
./scripts/configure-s3-cors.sh <bucket> <region>

# Run
go run ./cmd/server

# Build
go build -o bin/server ./cmd/server
```

### Docker

```bash
# Setup
cp .env.example .env
# Edit .env with your values

# Run
docker-compose up -d

# Logs
docker-compose logs -f

# Stop
docker-compose down
```

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `S3_BUCKET_NAME` | ✅ Yes | - | S3 bucket name |
| `AWS_REGION` | No | `ap-south-1` | AWS region |
| `PORT` | No | `8080` | Server port |
| `UPLOAD_EXPIRY_MINUTES` | No | `60` | Upload expiry time |
| `S3_PRESIGN_EXPIRY_MINUTES` | No | `60` | Presigned URL expiry |
| `CRON_INTERVAL_MINUTES` | No | `60` | Cron job interval |
| `UPLOAD_CHUNK_SIZE` | No | `5242880` | Chunk size (5MB) |
| `TIME_BUCKET_MINUTES` | No | `10` | Time bucket window |

---

For detailed information about the service architecture, API reference, and design decisions, see [README.md](./README.md).

