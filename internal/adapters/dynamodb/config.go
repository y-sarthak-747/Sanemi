package dynamodb

// Table names
const (
	TableUploads = "uploads"
	TableChunks  = "chunks"
)

// GSI names
const (
	GSIUploadsID         = "id-index" // GSI for querying by upload ID
	GSIUploadsTimeBucket = "time-bucket-expiry-index"
	GSIChunksStatus      = "upload-id-status-index"
)

// DynamoDB attribute names
const (
	AttrID            = "id"
	AttrIdempotencyID = "idempotency_id"
	AttrTimeBucket    = "time_bucket"
	AttrUploadID      = "upload_id"
	AttrPartNumber    = "part_number"
)

// DynamoDB expression attribute names (for reserved words)
const (
	ExprNameID = "#id"
)

// DynamoDB expression attribute values
const (
	ExprValueID         = ":id"
	ExprValueTimeBucket = ":tb"
	ExprValueUploadID   = ":uid"
)

// DynamoDB key condition expressions
const (
	KeyConditionIDEquals         = "#id = :id"
	KeyConditionTimeBucketEquals = "time_bucket = :tb"
)

// DynamoDB conditional expressions
const (
	// ConditionIdempotencyNotExists ensures idempotency_id doesn't exist (for uniqueness)
	// Used when creating uploads with idempotency_id as PK
	ConditionIdempotencyNotExists = "attribute_not_exists(idempotency_id)"

	// ConditionPartNumberNotExists ensures part_number doesn't exist (for chunk uniqueness)
	// Used when creating chunks with uploadId as PK and partNumber as SK
	ConditionPartNumberNotExists = "attribute_not_exists(part_number)"
)
