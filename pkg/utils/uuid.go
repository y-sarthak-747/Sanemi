package utils

import (
	"crypto/rand"
	"fmt"
	"time"
)

// GenerateUploadID generates a unique upload ID
func GenerateUploadID() string {
	// Using timestamp + random bytes for uniqueness
	timestamp := time.Now().UnixNano()
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	return fmt.Sprintf("upload_%d_%x", timestamp, randomBytes)
}
