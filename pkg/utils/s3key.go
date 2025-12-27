package utils

import "fmt"

// GenerateS3Key generates an S3 key for an upload
func GenerateS3Key(fileName string, uploadID string) string {
	return fmt.Sprintf("uploads/%s/%s", uploadID, fileName)
}
