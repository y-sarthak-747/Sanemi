package constants

// Upload and chunk status constants (all uppercase)
const (
	StatusPending       = "PENDING"
	StatusInProgress    = "IN_PROGRESS"
	StatusChunksSuccess = "CHUNKS_SUCCESS"
	StatusSuccess       = "SUCCESS"
	StatusPartialFailed = "PARTIAL_FAILED"
	StatusInRetry       = "IN_RETRY"
	StatusFailed        = "FAILED"
	StatusCancelled     = "CANCELLED"
)

// ValidStatuses returns a map of all valid status values
func ValidStatuses() map[string]bool {
	return map[string]bool{
		StatusPending:       true,
		StatusInProgress:    true,
		StatusChunksSuccess: true,
		StatusSuccess:       true,
		StatusPartialFailed: true,
		StatusInRetry:       true,
		StatusFailed:        true,
		StatusCancelled:     true,
	}
}

// IsValidStatus checks if a status string is valid
func IsValidStatus(status string) bool {
	validStatuses := ValidStatuses()
	return validStatuses[status]
}
