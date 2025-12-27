package utils

import (
	"fmt"
	"time"
)

// CalculateTimeBucket calculates the time bucket for a given time
// Time buckets are configurable minute windows
func CalculateTimeBucket(t time.Time, timeBucketMinutes int) string {
	bucket := t.Unix() / int64(timeBucketMinutes*60)
	return fmt.Sprintf("bucket_%d", bucket)
}

// GetPreviousTimeBucket calculates the previous time bucket
// Used by cron to handle clock skew
func GetPreviousTimeBucket(t time.Time, timeBucketMinutes int) string {
	previousTime := t.Add(-time.Duration(timeBucketMinutes) * time.Minute)
	return CalculateTimeBucket(previousTime, timeBucketMinutes)
}
