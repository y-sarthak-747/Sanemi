package utils

// CalculateNumChunks calculates the number of chunks needed for a file
func CalculateNumChunks(fileSize, chunkSize int64) int {
	if fileSize <= 0 {
		return 1
	}
	num := fileSize / chunkSize
	if fileSize%chunkSize != 0 {
		num++
	}
	return int(num)
}

// CalculateChunkSize calculates the size of a specific chunk
// The last chunk may be smaller than the standard chunk size
func CalculateChunkSize(fileSize, chunkSize int64, partNumber, totalChunks int) int64 {
	if partNumber == totalChunks {
		// Last chunk
		remaining := fileSize - (int64(totalChunks-1) * chunkSize)
		return remaining
	}
	return chunkSize
}
