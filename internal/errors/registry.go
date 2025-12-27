package errors

import "fmt"

// AppError represents an application error with a code and message
type AppError struct {
	Code    string
	Message string
	Err     error
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *AppError) Unwrap() error {
	return e.Err
}

// WrapError creates a new AppError by wrapping an existing error
func WrapError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Upload errors
var (
	ErrUploadNotFound            = &AppError{Code: "ERR_UPLOAD_001", Message: "Upload not found"}
	ErrUploadIdempotencyExists   = &AppError{Code: "ERR_UPLOAD_002", Message: "Upload with this idempotency ID already exists"}
	ErrUploadInvalidStatus       = &AppError{Code: "ERR_UPLOAD_003", Message: "Invalid upload status"}
	ErrUploadExpired             = &AppError{Code: "ERR_UPLOAD_004", Message: "Upload has expired"}
	ErrUploadAlreadyCancelled    = &AppError{Code: "ERR_UPLOAD_005", Message: "Upload is already cancelled"}
	ErrUploadExpiredCannotCancel = &AppError{Code: "ERR_UPLOAD_006", Message: "Upload has expired and cannot be cancelled. It will be cleaned up by the system."}
)

// Chunk errors
var (
	ErrChunkNotFound      = &AppError{Code: "ERR_CHUNK_001", Message: "Chunk not found"}
	ErrChunkLockFailed    = &AppError{Code: "ERR_CHUNK_002", Message: "Failed to acquire chunk lock"}
	ErrChunkInvalidStatus = &AppError{Code: "ERR_CHUNK_003", Message: "Invalid chunk status"}
	ErrChunkAlreadyExists = &AppError{Code: "ERR_CHUNK_004", Message: "Chunk already exists"}
)

// S3 errors
var (
	ErrS3InitFailed    = &AppError{Code: "ERR_S3_001", Message: "Failed to initialize S3 multipart upload"}
	ErrS3MergeFailed   = &AppError{Code: "ERR_S3_002", Message: "Failed to merge S3 parts"}
	ErrS3PresignFailed = &AppError{Code: "ERR_S3_003", Message: "Failed to generate presigned URL"}
	ErrS3AbortFailed   = &AppError{Code: "ERR_S3_004", Message: "Failed to abort S3 multipart upload. Please retry the request."}
)

// Validation errors
var (
	ErrValidationFailed     = &AppError{Code: "ERR_VAL_001", Message: "Validation failed"}
	ErrInvalidFileSize      = &AppError{Code: "ERR_VAL_002", Message: "Invalid file size"}
	ErrInvalidContentType   = &AppError{Code: "ERR_VAL_003", Message: "Invalid content type"}
	ErrInvalidIdempotencyID = &AppError{Code: "ERR_VAL_004", Message: "Invalid idempotency ID"}
)

// Database errors
var (
	ErrDBConnectionFailed = &AppError{Code: "ERR_DB_001", Message: "Database connection failed"}
	ErrDBConditionFailed  = &AppError{Code: "ERR_DB_002", Message: "Database condition check failed"}
	ErrDBQueryFailed      = &AppError{Code: "ERR_DB_003", Message: "Database query failed"}
)
