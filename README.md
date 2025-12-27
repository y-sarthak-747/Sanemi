# Video Upload System - Engineering Documentation

A production-ready multi-part file upload system built with Go, following Hexagonal Architecture principles. The system handles large file uploads by splitting them into chunks, uploading to S3 via presigned URLs, and automatically merging them. It uses DynamoDB for metadata storage and includes idempotency, retry mechanisms, and automated cleanup via cron jobs.

## Table of Contents

1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Database Schema](#database-schema)
4. [System Flows](#system-flows)
5. [Status Lifecycle](#status-lifecycle)
6. [Cron Job](#cron-job)
7. [API Reference](#api-reference)
8. [Configuration](#configuration)
9. [Design Decisions](#design-decisions)
10. [Development Guide](#development-guide)
11. [Deployment](#deployment)

---

## Overview

### Problem Statement

Uploading large files (videos, documents, etc.) directly to a server has several challenges:
- **Memory constraints**: Loading entire files into server memory
- **Network reliability**: Long uploads are prone to failures
- **Timeout issues**: HTTP timeouts for large files
- **Idempotency**: Preventing duplicate uploads on retries
- **Cost efficiency**: Direct server uploads consume bandwidth

### Solution

This system implements a **multi-part upload pattern**:
1. **Chunking**: Files are split into smaller chunks (default: 5MB)
2. **Presigned URLs**: Frontend uploads directly to S3 using presigned URLs
3. **Parallel Uploads**: Multiple chunks can be uploaded simultaneously
4. **Automatic Merging**: Backend merges chunks in S3 when all parts are uploaded
5. **Idempotency**: Prevents duplicate uploads using idempotency IDs
6. **Retry Support**: Frontend-driven retry mechanism for failed chunks
7. **Automated Cleanup**: Cron job processes expired uploads and cleans up S3 chunks
8. **User Cancellation**: Users can cancel uploads, automatically deleting chunks from S3
9. **Video Download**: Presigned URLs for downloading completed videos

### Key Features

- ✅ **Multi-part Upload**: Chunk-based uploads with configurable chunk size
- ✅ **Idempotency**: Prevents duplicate uploads using idempotency IDs
- ✅ **Frontend-driven Retry**: Frontend handles retries, backend validates completeness
- ✅ **Status Tracking**: Comprehensive status tracking throughout the lifecycle
- ✅ **Automated Cleanup**: Cron job processes expired uploads and cleans up S3 chunks
- ✅ **User Cancellation**: Cancel API allows users to cancel uploads and delete chunks
- ✅ **Video Download**: Fetch API provides presigned URLs for downloading completed videos
- ✅ **S3 Cleanup**: Automatic cleanup of orphaned chunks on failure/cancellation
- ✅ **Time-bucketed Queries**: Efficient DynamoDB queries using time buckets
- ✅ **Hexagonal Architecture**: Clean separation of concerns, testable design
- ✅ **Comprehensive Logging**: Structured logging with operation context
- ✅ **Docker Support**: Full Docker and Docker Compose support for easy deployment
- ✅ **Startup Banner**: Beautiful ASCII art banner on service startup

---

## Architecture

### Hexagonal Architecture (Ports and Adapters)

The system follows **Hexagonal Architecture** principles, ensuring strict separation between business logic and infrastructure:

```
┌─────────────────────────────────────────────────────────────┐
│                      Application Core                       │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │   Entities   │  │    Ports     │  │   Services   │    │
│  │  (Domain)    │  │ (Interfaces) │  │  (Business)  │    │
│  └──────────────┘  └──────────────┘  └──────────────┘    │
└─────────────────────────────────────────────────────────────┘
         ▲                    ▲                    ▲
         │                    │                    │
┌────────┴────────┐  ┌────────┴────────┐  ┌────────┴────────┐
│   Adapters      │  │   Adapters      │  │   Adapters      │
│  (Infrastructure)│  │  (Infrastructure)│  │  (Infrastructure)│
│                 │  │                 │  │                 │
│  DynamoDB       │  │      S3         │  │      HTTP       │
│  Repositories   │  │    Service      │  │    Handlers    │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

### Project Structure

```
.
├── cmd/
│   └── server/              # Application entry point (HTTP server + Cron)
│       └── main.go
├── internal/
│   ├── domain/              # Core business logic (no external dependencies)
│   │   ├── entities/        # Domain entities (Upload, Chunk)
│   │   ├── ports/           # Interface definitions (repositories, services)
│   │   └── services/        # Business logic implementation
│   │       ├── upload_service.go
│   │       └── cron_processor.go
│   ├── adapters/            # Infrastructure implementations
│   │   ├── dynamodb/        # DynamoDB repository implementations
│   │   ├── s3/              # S3 service implementation
│   │   └── http/            # HTTP handlers, DTOs, mappers
│   ├── constants/           # Constants (status, config)
│   ├── errors/              # Centralized error registry
│   └── config/              # Configuration management
└── pkg/
    └── utils/               # Utility functions (chunks, timebucket, UUID)
```

### Dependency Flow

```
HTTP Handler → Upload Service → Repository Port → DynamoDB Adapter
                ↓
            S3 Service Port → S3 Adapter
```

**Key Principle**: Dependencies point **inward** toward the domain. Adapters depend on ports, never the reverse.

---

## Database Schema

### DynamoDB Tables

#### 1. `uploads` Table

**Purpose**: Stores upload metadata and tracks upload lifecycle.

**Schema**:
- **Primary Key (PK)**: `idempotency_id` (String)
- **Attributes**:
  - `id` (String) - Unique upload ID
  - `idempotency_id` (String) - Idempotency key (also PK)
  - `file_name` (String) - Original file name
  - `file_size` (Number) - File size in bytes
  - `content_type` (String) - MIME type
  - `s3_upload_id` (String) - S3 multipart upload ID
  - `s3_key` (String) - S3 object key
  - `status` (String) - Current status (IN_PROGRESS, SUCCESS, FAILED)
  - `time_bucket` (String) - Time bucket for efficient querying
  - `expiry_at` (Number) - Unix timestamp for expiry
  - `created_at` (Number) - Unix timestamp
  - `updated_at` (Number) - Unix timestamp
  - `metadata` (Map) - Additional metadata

**Global Secondary Indexes (GSI)**:

1. **`id-index`** (GSI)
   - **Partition Key**: `id`
   - **Purpose**: Query uploads by upload ID (not idempotency ID)
   - **Use Case**: Callback API needs to find upload by `uploadId`

2. **`time-bucket-expiry-index`** (GSI)
   - **Partition Key**: `time_bucket`
   - **Sort Key**: `expiry_at`
   - **Purpose**: Efficiently query expired uploads for cron processing
   - **Use Case**: Cron job queries uploads by time bucket with expiry filter

**Design Decisions**:
- **`idempotency_id` as PK**: Ensures uniqueness at database level, prevents duplicate uploads
- **Time Bucketing**: Groups uploads by time windows (default: 10 minutes) for efficient querying
- **No TTL**: Uploads don't use DynamoDB TTL; expiry is handled by cron job

#### 2. `chunks` Table

**Purpose**: Stores chunk metadata and tracks chunk upload status.

**Schema**:
- **Primary Key (PK)**: `upload_id` (String)
- **Sort Key (SK)**: `part_number` (Number)
- **Attributes**:
  - `upload_id` (String) - Reference to upload
  - `part_number` (Number) - Part number (1, 2, 3, ...)
  - `chunk_size` (Number) - Size of this chunk in bytes
  - `pre_signed_url` (String) - Presigned URL for uploading (temporary)
  - `etag` (String) - ETag from S3 after upload
  - `status` (String) - Current status (PENDING, CHUNKS_SUCCESS, FAILED)
  - `expiry_at` (Number) - Unix timestamp for presigned URL expiry
  - `created_at` (Number) - Unix timestamp
  - `updated_at` (Number) - Unix timestamp

**Global Secondary Index (GSI)**:

1. **`upload-id-status-index`** (GSI)
   - **Partition Key**: `upload_id`
   - **Sort Key**: `status`
   - **Purpose**: Query chunks by status for an upload
   - **Use Case**: Finding all PENDING or SUCCESS chunks for an upload

**Design Decisions**:
- **Composite Key (PK + SK)**: `upload_id` + `part_number` ensures uniqueness
- **No Attempt Field**: Frontend-driven retry means no need to track attempt numbers
- **Conditional Writes**: Using `attribute_not_exists(part_number)` ensures chunk uniqueness

### Data Model Diagram

```mermaid
erDiagram
    UPLOADS ||--o{ CHUNKS : "has"
    
    UPLOADS {
        string idempotency_id PK
        string id
        string file_name
        number file_size
        string content_type
        string s3_upload_id
        string s3_key
        string status
        string time_bucket
        number expiry_at
        number created_at
        number updated_at
    }
    
    CHUNKS {
        string upload_id PK
        number part_number PK
        number chunk_size
        string pre_signed_url
        string etag
        string status
        number expiry_at
        number created_at
        number updated_at
    }
```

---

## System Flows

### 1. Upload Initialization Flow

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant UploadService
    participant S3Service
    participant DynamoDB

    Client->>API: POST /api/v1/init<br/>{fileName, fileSize, contentType, idempotencyId}
    API->>UploadService: InitUpload(request)
    
    UploadService->>DynamoDB: GetByIdempotencyID(idempotencyId)
    alt Idempotency ID exists
        DynamoDB-->>UploadService: Existing upload
        UploadService-->>API: Error: Idempotency exists
        API-->>Client: 409 Conflict
    else New upload
        UploadService->>UploadService: Generate uploadID, s3Key, timeBucket
        UploadService->>S3Service: InitiateMultipartUpload(s3Key, contentType)
        S3Service-->>UploadService: s3UploadID
        UploadService->>DynamoDB: CreateWithCondition(upload, condition)
        UploadService->>UploadService: Calculate numChunks
        loop For each chunk
            UploadService->>S3Service: GeneratePresignedURL(uploadID, partNumber)
            S3Service-->>UploadService: presignedURL
            UploadService->>DynamoDB: CreateWithCondition(chunk, condition)
        end
        UploadService-->>API: InitUploadResponse
        API-->>Client: 200 OK<br/>{uploadId, chunks[], expiryAt}
    end
```

**Key Steps**:
1. **Idempotency Check**: Check if `idempotency_id` already exists (PK lookup)
2. **S3 Initiation**: Initiate S3 multipart upload, get `s3UploadID`
3. **Upload Entity Creation**: Create upload record with conditional write (ensures uniqueness)
4. **Chunk Creation**: For each chunk:
   - Generate presigned URL
   - Create chunk record with conditional write (ensures `upload_id + part_number` uniqueness)
5. **Response**: Return `uploadId`, array of chunks with presigned URLs, and expiry time

### 2. Chunk Upload Flow (Frontend)

```mermaid
sequenceDiagram
    participant Frontend
    participant S3

    Note over Frontend,S3: Frontend receives presigned URLs from /init
    
    loop For each chunk
        Frontend->>S3: PUT presignedURL<br/>(chunk data)
        S3-->>Frontend: 200 OK<br/>(ETag in response header)
        Frontend->>Frontend: Store ETag for partNumber
    end
    
    Note over Frontend: All chunks uploaded,<br/>ETags collected
    Frontend->>Frontend: POST /api/v1/callback<br/>{uploadId, parts[{partNumber, etag}]}
```

**Key Points**:
- Frontend uploads directly to S3 (no server bandwidth used)
- Multiple chunks can be uploaded in parallel
- Frontend collects ETags from S3 responses
- Frontend sends all ETags in callback request

### 3. Callback Flow

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant UploadService
    participant DynamoDB
    participant S3Service

    Client->>API: POST /api/v1/callback<br/>{uploadId, parts[]}
    API->>UploadService: HandleCallback(request)
    
    UploadService->>DynamoDB: GetByID(uploadId)
    alt Upload not found
        UploadService-->>API: Error: Upload not found
        API-->>Client: 404 Not Found
    else Upload found
        alt Upload already SUCCESS
            UploadService-->>API: Error: Already completed
            API-->>Client: 400 Bad Request
        else Process callback
            UploadService->>DynamoDB: GetByUploadID(uploadId)
            UploadService->>UploadService: Validate request<br/>(check missing/extra parts)
            alt Validation fails
                UploadService-->>API: Error: Missing parts
                API-->>Client: 400 Bad Request<br/>(list of missing parts)
            else Validation passes
                loop For each part in request
                    alt Chunk is PENDING
                        UploadService->>DynamoDB: Update chunk<br/>(set ETag, status=CHUNKS_SUCCESS)
                    else Chunk already SUCCESS
                        UploadService->>UploadService: Reuse existing ETag
                    end
                end
                UploadService->>S3Service: CompleteMultipartUpload(uploadID, parts[])
                S3Service-->>UploadService: Success
                UploadService->>DynamoDB: Update upload<br/>(status=SUCCESS)
                UploadService-->>API: Success response
                API-->>Client: 200 OK<br/>{status: "SUCCESS"}
            end
        end
    end
```

**Key Steps**:
1. **Upload Validation**: Check if upload exists and is not already completed
2. **Chunk Status Check**: Fetch all chunks and organize by status (PENDING, SUCCESS)
3. **Request Validation**: 
   - Ensure all PENDING chunks have ETags in request
   - Ensure no extra parts (parts that don't correspond to chunks)
4. **Chunk Updates**: Update PENDING chunks with ETags, mark as CHUNKS_SUCCESS
5. **S3 Merge**: Complete S3 multipart upload with all part ETags
6. **Upload Completion**: Mark upload as SUCCESS

**Validation Logic**:
- **Missing Parts**: If any PENDING chunk doesn't have an ETag in the request, return error with list of missing part numbers
- **Extra Parts**: If request contains part numbers that don't correspond to any chunk, return error
- **Retry Handling**: If chunk is already SUCCESS, reuse existing ETag (allows frontend to retry callback)

### 4. Cron Job Flow

```mermaid
sequenceDiagram
    participant Cron
    participant DynamoDB
    participant S3Service

    Note over Cron: Runs every CRON_INTERVAL_MINUTES<br/>(default: 1440 = 24 hours)
    
    Cron->>Cron: Calculate current & previous time buckets
    Cron->>DynamoDB: GetByTimeBucketAndExpiry(timeBucket, now)
    
    loop For each expired upload
        alt Status == IN_PROGRESS && ExpiryAt < now
            Cron->>DynamoDB: GetByUploadID(uploadId)
            Cron->>Cron: Check chunk statuses
            
            alt All chunks == CHUNKS_SUCCESS
                Cron->>S3Service: CompleteMultipartUpload(uploadID, parts[])
                alt S3 merge succeeds
                    S3Service-->>Cron: Success
                    Cron->>DynamoDB: Update upload<br/>(status=SUCCESS)
                else S3 merge fails
                    S3Service-->>Cron: Error
                    Cron->>DynamoDB: Update upload<br/>(status=FAILED)
                end
            else Not all chunks successful
                Cron->>DynamoDB: Update upload<br/>(status=FAILED)
                loop For each PENDING chunk
                    Cron->>DynamoDB: Update chunk<br/>(status=FAILED)
                end
            end
        end
    end
```

**Key Steps**:
1. **Time Bucket Calculation**: Calculate current and previous time buckets (handles clock skew)
2. **Query Expired Uploads**: Query uploads by time bucket where `expiry_at < now` and `status == IN_PROGRESS`
3. **Chunk Status Check**: For each expired upload, check if all chunks are `CHUNKS_SUCCESS`
4. **S3 Merge**: If all chunks successful, complete S3 multipart upload
5. **Status Update**: Mark upload as SUCCESS or FAILED based on outcome
6. **Cleanup**: Mark PENDING chunks as FAILED if upload is marked as FAILED

**Why Cron is Needed**:
- Handles cases where frontend doesn't send callback (network issues, crashes)
- Processes uploads that expired before callback was received
- Ensures eventual consistency (all uploads eventually reach final state)

---

## Status Lifecycle

### Upload Status Flow

```mermaid
stateDiagram-v2
    [*] --> IN_PROGRESS: InitUpload
    
    IN_PROGRESS --> SUCCESS: All chunks uploaded<br/>& S3 merge complete
    IN_PROGRESS --> CANCELLED: User cancels upload<br/>(Cancel API)
    IN_PROGRESS --> FAILED: Expired & chunks incomplete<br/>(Cron)
    IN_PROGRESS --> FAILED: S3 merge fails<br/>(Callback/Cron)
    
    SUCCESS --> [*]
    CANCELLED --> [*]
    FAILED --> [*]
```

### Chunk Status Flow

```mermaid
stateDiagram-v2
    [*] --> PENDING: Chunk created
    
    PENDING --> CHUNKS_SUCCESS: ETag received<br/>(Callback)
    PENDING --> FAILED: Upload expired<br/>(Cron)
    
    CHUNKS_SUCCESS --> [*]: Upload completed
    FAILED --> [*]
```

### Status Definitions

| Status | Entity | Description |
|--------|--------|-------------|
| `PENDING` | Chunk | Chunk created, waiting for frontend to upload |
| `IN_PROGRESS` | Upload | Upload initialized, chunks being uploaded |
| `CHUNKS_SUCCESS` | Chunk | Chunk uploaded successfully, ETag received |
| `SUCCESS` | Upload | All chunks uploaded and S3 merge completed |
| `CANCELLED` | Upload | Upload cancelled by user (chunks deleted from S3) |
| `FAILED` | Upload/Chunk | Upload/chunk failed (expired, S3 error, etc.) |

**Note**: `PARTIAL_FAILED` and `IN_RETRY` statuses are defined but not currently used (frontend-driven retry model).

---

## Cron Job

### Overview

The cron job runs as part of the main server process and processes expired uploads that haven't been completed. It ensures eventual consistency by checking uploads that may have been abandoned or failed.

### Configuration

- **Interval**: `CRON_INTERVAL_MINUTES` (default: 1440 = 24 hours)
- **Alignment**: Should match `UPLOAD_EXPIRY_HOURS` for optimal processing
- **Time Buckets**: Uses `TIME_BUCKET_MINUTES` (default: 10 minutes) for efficient querying

### Processing Logic

1. **Time Bucket Calculation**:
   - Current bucket: `CalculateTimeBucket(now, timeBucketMinutes)`
   - Previous bucket: `GetPreviousTimeBucket(now, timeBucketMinutes)` (handles clock skew)

2. **Query Strategy**:
   - Query both current and previous buckets
   - Filter: `status == IN_PROGRESS && expiry_at < now`

3. **Decision Tree**:
   ```
   For each expired IN_PROGRESS upload:
     ├─ Get all chunks
     ├─ Check if all chunks are CHUNKS_SUCCESS
     │  ├─ YES → Complete S3 merge
     │  │        ├─ S3 merge succeeds → Mark SUCCESS
     │  │        └─ S3 merge fails → Abort S3 multipart upload + Mark FAILED
     │  └─ NO → Abort S3 multipart upload + Mark upload FAILED + Mark PENDING chunks FAILED
   ```

**S3 Cleanup**: When marking an upload as FAILED (either due to incomplete chunks or S3 merge failure), the CRON job automatically aborts the incomplete multipart upload in S3, permanently deleting all uploaded chunks. This prevents orphaned chunks from accumulating in S3.

### Why Time Buckets?

DynamoDB queries are most efficient when using partition keys. Time bucketing groups uploads by time windows, allowing efficient queries:

- **Without buckets**: Would need to scan entire table (expensive, slow)
- **With buckets**: Query specific time bucket partition (fast, cost-effective)

**Example**: With 10-minute buckets, uploads are grouped like:
- `2024-01-01-12:00` (12:00 - 12:10)
- `2024-01-01-12:10` (12:10 - 12:20)
- etc.

---

## API Reference

### Base URL

```
http://localhost:8080/api/v1
```

### Endpoints

#### 1. Initialize Upload

**Endpoint**: `POST /api/v1/init`

**Description**: Initializes a new upload, creates chunks, and generates presigned URLs.

**Request Body**:
```json
{
  "fileName": "video.mp4",
  "fileSize": 104857600,
  "contentType": "video/mp4",
  "idempotencyId": "unique-id-123"
}
```

**Response** (200 OK):
```json
{
  "uploadId": "upload_abc123",
  "chunks": [
    {
      "partNumber": 1,
      "preSignedUrl": "https://s3.amazonaws.com/bucket/key?X-Amz-Signature=...",
      "expiryAt": "2024-01-01T12:00:00Z"
    },
    {
      "partNumber": 2,
      "preSignedUrl": "https://s3.amazonaws.com/bucket/key?X-Amz-Signature=...",
      "expiryAt": "2024-01-01T12:00:00Z"
    }
  ],
  "expiryAt": "2024-01-01T12:00:00Z"
}
```

**Error Responses**:
- `409 Conflict`: Idempotency ID already exists
- `400 Bad Request`: Validation error
- `500 Internal Server Error`: Server error

#### 2. Handle Callback

**Endpoint**: `POST /api/v1/callback`

**Description**: Called after frontend uploads all chunks. Validates completeness and completes S3 merge.

**Request Body**:
```json
{
  "uploadId": "upload_abc123",
  "parts": [
    {
      "partNumber": 1,
      "etag": "\"d41d8cd98f00b204e9800998ecf8427e\""
    },
    {
      "partNumber": 2,
      "etag": "\"5d41402abc4b2a76b9719d911017c592\""
    }
  ]
}
```

**Response** (200 OK):
```json
{
  "status": "SUCCESS",
  "message": "Upload completed successfully"
}
```

**Error Responses**:
- `404 Not Found`: Upload not found
- `400 Bad Request`: Validation error (missing parts, extra parts, already completed)
- `500 Internal Server Error`: Server error

**Validation Errors**:
If validation fails, response includes detailed error message:
```json
{
  "error": "Missing ETags for pending chunk part numbers: [3, 4]. Expected part numbers: [1, 2, 3, 4]. Please send the correct payload with all required parts.",
  "code": "ERR_VAL_001"
}
```

#### 3. Fetch Video

**Endpoint**: `GET /api/v1/video/:uploadId`

**Description**: Retrieves a presigned S3 URL for downloading a completed video.

**Path Parameters**:
- `uploadId` - Upload ID from init response

**Response** (200 OK):
```json
{
  "upload_id": "upload_abc123",
  "presigned_url": "https://s3.amazonaws.com/bucket/key?X-Amz-Algorithm=...&X-Amz-Signature=...",
  "file_name": "video.mp4",
  "content_type": "video/mp4",
  "file_size": 104857600,
  "expires_at": "2024-01-01T13:00:00Z"
}
```

**Error Responses**:
- `404 Not Found`: Upload not found
- `400 Bad Request`: Upload not completed (status is not SUCCESS)
- `410 Gone`: Upload has expired
- `500 Internal Server Error`: Server error

**Important**:
- Only works for uploads with status `SUCCESS`
- Presigned URL expires after the configured duration (`S3_PRESIGN_EXPIRY_MINUTES`)
- Frontend can use this URL directly to download/play the video

#### 4. Cancel Upload

**Endpoint**: `POST /api/v1/upload/:uploadId/cancel`

**Description**: Cancels an active upload and aborts the multipart upload in S3, deleting all uploaded chunks.

**Path Parameters**:
- `uploadId` - Upload ID to cancel

**Response** (200 OK):
```json
{
  "status": "CANCELLED",
  "message": "Upload cancelled successfully"
}
```

**Error Responses**:
- `404 Not Found`: Upload not found
- `400 Bad Request`: Already cancelled or already completed/failed
- `410 Gone`: Upload expired (cannot cancel, will be cleaned up by system)
- `500 Internal Server Error`: S3 abort failed (client should retry)

**Important**:
- Only works for uploads that are not yet expired
- Only works for uploads that are not in final state (SUCCESS, FAILED, CANCELLED)
- Aborts the S3 multipart upload, permanently deleting all uploaded chunks
- Updates upload status to `CANCELLED`
- Marks all associated chunks as `FAILED`
- If S3 abort fails, returns 500 error - client should implement retry logic

#### 5. Health Check

**Endpoint**: `GET /health`

**Description**: Health check endpoint for monitoring.

**Response** (200 OK):
```json
{
  "status": "ok"
}
```

---

## Configuration

### Environment Variables

All configuration is loaded from environment variables. The system uses sensible defaults for optional values.

#### Required Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `S3_BUCKET_NAME` | S3 bucket name for storing files | `my-upload-bucket` |

#### Optional Variables

| Variable | Description | Default | Notes |
|----------|-------------|---------|-------|
| `PORT` | HTTP server port | `8080` | |
| `AWS_REGION` | AWS region for DynamoDB and S3 | `us-east-1` | |
| `DYNAMODB_TABLE_UPLOADS` | DynamoDB table name for uploads | `uploads` | |
| `DYNAMODB_TABLE_CHUNKS` | DynamoDB table name for chunks | `chunks` | |
| `S3_PRESIGN_EXPIRY_MINUTES` | Presigned URL expiry in minutes | `60` | Should match `UPLOAD_EXPIRY_MINUTES` |
| `UPLOAD_CHUNK_SIZE` | Chunk size in bytes | `5242880` (5MB) | |
| `UPLOAD_EXPIRY_MINUTES` | Upload expiry in minutes | `60` | |
| `TIME_BUCKET_MINUTES` | Time bucket window in minutes | `10` | For efficient DynamoDB queries |
| `CRON_INTERVAL_MINUTES` | Cron job interval in minutes | `60` | Should match `UPLOAD_EXPIRY_MINUTES` |

### Configuration Relationships

**Important**: Some variables should be aligned:

1. **Upload Expiry & Presigned URL Expiry**:
   - `UPLOAD_EXPIRY_MINUTES` (e.g., 60 minutes)
   - `S3_PRESIGN_EXPIRY_MINUTES` should match `UPLOAD_EXPIRY_MINUTES` (e.g., 60 minutes)
   - **Reason**: Presigned URLs should remain valid for the entire upload window

2. **Upload Expiry & Cron Interval**:
   - `UPLOAD_EXPIRY_MINUTES` (e.g., 60 minutes)
   - `CRON_INTERVAL_MINUTES` should match `UPLOAD_EXPIRY_MINUTES` (e.g., 60 minutes)
   - **Reason**: Cron should run once per expiry window to process expired uploads

3. **Time Bucket**:
   - `TIME_BUCKET_MINUTES` (default: 10 minutes)
   - **Reason**: Smaller buckets = more efficient queries, but more buckets to process
   - **Recommendation**: 10 minutes is a good balance

### Example Configuration

**env.sh**:
```bash
#!/bin/bash

# Required
export S3_BUCKET_NAME="my-upload-bucket"

# Optional (with defaults)
export PORT="8080"
export AWS_REGION="us-east-1"
export DYNAMODB_TABLE_UPLOADS="uploads"
export DYNAMODB_TABLE_CHUNKS="chunks"

# Upload configuration
export UPLOAD_CHUNK_SIZE="5242880"  # 5MB
export UPLOAD_EXPIRY_MINUTES="60"  # 60 minutes

# S3 configuration (aligned with upload expiry)
export S3_PRESIGN_EXPIRY_MINUTES="60"  # 60 minutes

# Time bucket configuration
export TIME_BUCKET_MINUTES="10"

# Cron configuration (aligned with upload expiry)
export CRON_INTERVAL_MINUTES="60"  # 60 minutes
```

---

## Design Decisions

### 1. Idempotency ID as Primary Key

**Decision**: Use `idempotency_id` as the primary key in the `uploads` table.

**Rationale**:
- **Database-level uniqueness**: DynamoDB enforces uniqueness at PK level
- **No separate table needed**: Eliminates need for `upload_idempotency` table
- **Atomic operations**: Conditional writes ensure idempotency without race conditions
- **Simpler queries**: Direct PK lookup for idempotency checks

**Trade-offs**:
- Need GSI for querying by `upload_id` (used in callback)
- Slightly more complex queries when fetching by `upload_id`

### 2. Frontend-Driven Retry

**Decision**: Frontend handles retries; backend validates completeness.

**Rationale**:
- **Simpler backend**: No need to track retry attempts, generate new presigned URLs
- **Better UX**: Frontend can show progress, handle failures gracefully
- **Reduced complexity**: No `chunk_lock` table, no attempt tracking
- **Uniqueness**: `upload_id + part_number` ensures only one chunk per part

**Trade-offs**:
- Frontend must implement retry logic
- Backend must validate all parts are present in callback

### 8. S3 Cleanup on Failure/Cancellation

**Decision**: Automatically abort incomplete multipart uploads in S3 when uploads fail or are cancelled.

**Rationale**:
- **Cost optimization**: Prevents orphaned chunks from accumulating in S3 (S3 charges for storage)
- **Resource cleanup**: Ensures incomplete uploads don't consume S3 storage indefinitely
- **Automatic cleanup**: CRON job handles cleanup for expired uploads, Cancel API handles user-initiated cancellations

**Implementation**:
- **CRON Job**: Aborts S3 multipart upload when marking upload as FAILED
- **Cancel API**: Aborts S3 multipart upload when user cancels upload
- **Error Handling**: If S3 abort fails, returns error for client retry (ensures eventual cleanup)

**Trade-offs**:
- S3 abort operations add latency to cancellation/failure paths
- Requires retry logic on client side if S3 abort fails

### 3. Time Bucketing for Cron Queries

**Decision**: Group uploads by time buckets (e.g., 10-minute windows) for efficient querying.

**Rationale**:
- **Query efficiency**: DynamoDB queries are most efficient with partition keys
- **Cost optimization**: Avoids expensive table scans
- **Scalability**: Works well with high volume of uploads

**Trade-offs**:
- Need to query multiple buckets (current + previous for clock skew)
- Slightly more complex bucket calculation logic

### 4. Conditional Writes for Uniqueness

**Decision**: Use DynamoDB conditional writes (`attribute_not_exists`) to ensure uniqueness.

**Rationale**:
- **Atomic operations**: Prevents race conditions
- **Database-level enforcement**: Uniqueness guaranteed by DynamoDB
- **No locks needed**: Eliminates need for `chunk_lock` table

**Trade-offs**:
- Conditional write failures need to be handled
- Slightly more complex error handling

### 5. Combined Server and Cron

**Decision**: Run HTTP server and cron job in the same process.

**Rationale**:
- **Simpler deployment**: Single binary, single process
- **Shared resources**: Same AWS clients, repositories
- **Easier development**: One command to run everything

**Trade-offs**:
- Less isolation: Cron failure could affect HTTP server (mitigated by goroutines)
- Can't scale independently (usually not needed for cron)

### 6. Hexagonal Architecture

**Decision**: Follow Hexagonal Architecture (Ports and Adapters) pattern.

**Rationale**:
- **Testability**: Easy to mock dependencies
- **Flexibility**: Can swap implementations (e.g., different database)
- **Clean separation**: Business logic independent of infrastructure
- **Maintainability**: Clear boundaries, easier to understand

**Trade-offs**:
- More boilerplate (interfaces, adapters)
- Slightly more complex structure

### 7. Comprehensive Logging

**Decision**: Add structured logging with operation context throughout the system.

**Rationale**:
- **Observability**: Easy to trace requests, debug issues
- **Operation context**: `[UPLOAD]`, `[CALLBACK]`, `[CRON]`, `[GET_VIDEO]`, `[CANCEL]` tags for filtering
- **Log levels**: `[INFO]`, `[WARN]`, `[ERROR]` for severity
- **Production-ready**: Essential for production debugging

**Trade-offs**:
- More log statements to maintain
- Slightly more verbose code

### 9. Upload Expiry in Minutes (Not Hours)

**Decision**: Use minutes instead of hours for upload expiry configuration.

**Rationale**:
- **Granularity**: More precise control over upload expiry times
- **Flexibility**: Easier to test with shorter expiry times (e.g., 5 minutes for testing)
- **Consistency**: Aligns with other time-based configurations (presigned URL expiry, cron interval)

**Trade-offs**:
- Requires conversion when reading configuration (minutes to duration)
- Slightly more complex configuration validation

---

## Development Guide

### Prerequisites

- **Go 1.21+**: Required for building and running
- **AWS Account**: For DynamoDB and S3
- **AWS Credentials**: Configured via `~/.aws/credentials` or environment variables
- **DynamoDB Tables**: Must be created before running (see [Deployment](#deployment))
- **S3 Bucket**: Must be created and accessible
- **Docker & Docker Compose** (Optional): For containerized development

### Local Development Setup

See [SETUP.md](./SETUP.md) for detailed setup instructions.

**Quick Start**:
1. **Set Environment Variables**:
   ```bash
   cp env.example.sh env.sh
   # Edit env.sh with your values
   source env.sh
   ```

2. **Create DynamoDB Tables**:
   ```bash
   ./scripts/create-dynamodb-tables-ondemand.sh
   ```

3. **Configure S3 CORS**:
   ```bash
   ./scripts/configure-s3-cors.sh <bucket-name> <region>
   ```

4. **Run the Server**:
   ```bash
   go run ./cmd/server
   ```

   The server will:
   - Display startup banner with ASCII art
   - Start HTTP server on configured port (default: 8080)
   - Start cron job in background goroutine
   - Display configuration info and ready message
   - Log initialization and startup messages

### Building

**Build binary**:
```bash
go build -o bin/server ./cmd/server
```

**Run binary**:
```bash
./bin/server
```

### Docker Development

See [SETUP.md](./SETUP.md) for detailed Docker setup instructions.

**Quick Start**:
```bash
# Create .env file
cp .env.example .env
# Edit .env with your values

# Build and run
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

**Dockerfile Details**:
- **Multi-stage build**: Reduces final image size (~20MB vs ~300MB)
- **Builder stage**: Compiles Go application with all dependencies
- **Final stage**: Minimal Alpine image with just the binary and CA certificates
- **Security**: Runs as non-root user, minimal attack surface

### Testing

**Run all tests**:
```bash
go test ./...
```

**Run tests with coverage**:
```bash
go test -cover ./...
```

### Project Structure Guidelines

1. **Domain Layer** (`internal/domain/`):
   - **Entities**: Pure data structures, no external dependencies
   - **Ports**: Interface definitions only
   - **Services**: Business logic, depends only on ports

2. **Adapters Layer** (`internal/adapters/`):
   - **DynamoDB**: Repository implementations
   - **S3**: S3 service implementation
   - **HTTP**: Handlers, DTOs, mappers

3. **Utilities** (`pkg/utils/`):
   - Pure functions, no dependencies on internal packages
   - Reusable across the codebase

### Code Style

- **Constants**: All status values in UPPERCASE
- **Error Handling**: Use centralized error registry (`internal/errors/registry.go`)
- **Logging**: Use structured logging with operation tags
- **Validation**: Entity validation in entity structs
- **Naming**: Clear, descriptive names; follow Go conventions

---

## Deployment

### Quick Setup

For detailed setup instructions, see [SETUP.md](./SETUP.md).

### DynamoDB Table Creation

#### 1. `uploads` Table

**AWS CLI**:
```bash
aws dynamodb create-table \
  --table-name uploads \
  --attribute-definitions \
    AttributeName=idempotency_id,AttributeType=S \
    AttributeName=id,AttributeType=S \
    AttributeName=time_bucket,AttributeType=S \
    AttributeName=expiry_at,AttributeType=N \
  --key-schema \
    AttributeName=idempotency_id,KeyType=HASH \
  --global-secondary-indexes \
    '[
      {
        "IndexName": "id-index",
        "KeySchema": [
          {"AttributeName": "id", "KeyType": "HASH"}
        ],
        "Projection": {"ProjectionType": "ALL"},
        "ProvisionedThroughput": {
          "ReadCapacityUnits": 5,
          "WriteCapacityUnits": 5
        }
      },
      {
        "IndexName": "time-bucket-expiry-index",
        "KeySchema": [
          {"AttributeName": "time_bucket", "KeyType": "HASH"},
          {"AttributeName": "expiry_at", "KeyType": "RANGE"}
        ],
        "Projection": {"ProjectionType": "ALL"},
        "ProvisionedThroughput": {
          "ReadCapacityUnits": 5,
          "WriteCapacityUnits": 5
        }
      }
    ]' \
  --provisioned-throughput \
    ReadCapacityUnits=5,WriteCapacityUnits=5
```

#### 2. `chunks` Table

**AWS CLI**:
```bash
aws dynamodb create-table \
  --table-name chunks \
  --attribute-definitions \
    AttributeName=upload_id,AttributeType=S \
    AttributeName=part_number,AttributeType=N \
    AttributeName=status,AttributeType=S \
  --key-schema \
    AttributeName=upload_id,KeyType=HASH \
    AttributeName=part_number,KeyType=RANGE \
  --global-secondary-indexes \
    '[
      {
        "IndexName": "upload-id-status-index",
        "KeySchema": [
          {"AttributeName": "upload_id", "KeyType": "HASH"},
          {"AttributeName": "status", "KeyType": "RANGE"}
        ],
        "Projection": {"ProjectionType": "ALL"},
        "ProvisionedThroughput": {
          "ReadCapacityUnits": 5,
          "WriteCapacityUnits": 5
        }
      }
    ]' \
  --provisioned-throughput \
    ReadCapacityUnits=5,WriteCapacityUnits=5
```

### S3 Bucket Setup

1. **Create Bucket**:
   ```bash
   aws s3 mb s3://my-upload-bucket --region us-east-1
   ```

2. **Configure CORS** (REQUIRED for frontend uploads):
   
   **Option A: Using the provided script** (Recommended):
   ```bash
   ./scripts/configure-s3-cors.sh sarthak-sample-v2 ap-south-1
   ```
   
   **Option B: Using AWS CLI directly**:
   ```bash
   aws s3api put-bucket-cors \
     --bucket sarthak-sample-v2 \
     --region ap-south-1 \
     --cors-configuration file://scripts/s3-cors-config.json
   ```
   
   **Option C: Via AWS Console**:
   1. Go to S3 → Your Bucket → Permissions → CORS
   2. Paste the following configuration:
   ```json
   [
     {
       "AllowedOrigins": [
         "http://localhost:5173",
         "http://localhost:3000",
         "http://localhost:8080",
         "https://*.yourdomain.com"
       ],
       "AllowedMethods": [
         "GET",
         "PUT",
         "POST",
         "HEAD"
       ],
       "AllowedHeaders": [
         "*"
       ],
       "ExposeHeaders": [
         "ETag",
         "x-amz-request-id",
         "x-amz-id-2"
       ],
       "MaxAgeSeconds": 3600
     }
   ]
   ```
   
   **Important Notes**:
   - Replace `https://*.yourdomain.com` with your production frontend domain
   - `ETag` must be in `ExposeHeaders` for multipart uploads to work
   - `AllowedHeaders: ["*"]` allows all headers required for presigned URLs
   - `PUT` method is required for `UploadPart` operations

### Environment Variables

Set environment variables in your deployment environment (ECS, EC2, Lambda, etc.):

```bash
export S3_BUCKET_NAME="my-upload-bucket"
export AWS_REGION="us-east-1"
export PORT="8080"
# ... other variables
```

### Running in Production

1. **Build binary**:
   ```bash
   go build -o server cmd/server/main.go
   ```

2. **Run with environment variables**:
   ```bash
   ./server
   ```

3. **Monitor logs**: Check structured logs for `[INFO]`, `[WARN]`, `[ERROR]` messages

### Monitoring Recommendations

- **Logs**: Monitor for `[ERROR]` level logs
- **Metrics**: Track upload success/failure rates, callback latency
- **Alerts**: Set up alerts for high error rates, S3 failures
- **Health Checks**: Use `/health` endpoint for load balancer health checks

---

## Error Codes

All errors follow the format `ERR_<CATEGORY>_<NUMBER>`:

| Code | Category | Description |
|------|----------|-------------|
| `ERR_VAL_001` | Validation | Validation failed |
| `ERR_VAL_002` | Validation | Invalid file size |
| `ERR_VAL_003` | Validation | Invalid content type |
| `ERR_VAL_004` | Validation | Invalid idempotency ID |
| `ERR_UPLOAD_001` | Upload | Upload not found |
| `ERR_UPLOAD_002` | Upload | Idempotency ID already exists |
| `ERR_UPLOAD_003` | Upload | Invalid upload status |
| `ERR_UPLOAD_004` | Upload | Upload has expired |
| `ERR_UPLOAD_005` | Upload | Upload is already cancelled |
| `ERR_UPLOAD_006` | Upload | Upload expired and cannot be cancelled |
| `ERR_CHUNK_001` | Chunk | Chunk not found |
| `ERR_CHUNK_002` | Chunk | Failed to acquire chunk lock |
| `ERR_CHUNK_003` | Chunk | Invalid chunk status |
| `ERR_CHUNK_004` | Chunk | Chunk already exists |
| `ERR_S3_001` | S3 | S3 multipart upload initiation failed |
| `ERR_S3_002` | S3 | S3 multipart upload merge failed |
| `ERR_S3_003` | S3 | S3 presigned URL generation failed |
| `ERR_S3_004` | S3 | S3 multipart upload abort failed (retry required) |
| `ERR_DB_001` | Database | Database connection failed |
| `ERR_DB_002` | Database | Database condition check failed |
| `ERR_DB_003` | Database | Database query failed |

See `internal/errors/registry.go` for complete list and definitions.

---

## License

MIT

---

## Additional Resources

- **Setup Guide**: See [SETUP.md](./SETUP.md) for detailed setup instructions (local and Docker)
- **API Collection**: Import `Sanemi_API.postman_collection.json` into Postman for API testing
- **Docker Guide**: See [SETUP.md](./SETUP.md) Docker section for containerized deployment

## Support

For questions or issues, please refer to the codebase or create an issue in the repository.
