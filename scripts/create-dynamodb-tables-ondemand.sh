#!/bin/bash

# Configuration
REGION="ap-south-1"
TABLE_UPLOADS="uploads"
TABLE_CHUNKS="chunks"

export AWS_DEFAULT_REGION=$REGION

echo "Creating DynamoDB tables (On-Demand) in region: $REGION"
echo "======================================================"

# Create uploads table (On-Demand)
echo ""
echo "Creating $TABLE_UPLOADS table (On-Demand)..."
aws dynamodb create-table \
  --table-name $TABLE_UPLOADS \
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
        "Projection": {"ProjectionType": "ALL"}
      },
      {
        "IndexName": "time-bucket-expiry-index",
        "KeySchema": [
          {"AttributeName": "time_bucket", "KeyType": "HASH"},
          {"AttributeName": "expiry_at", "KeyType": "RANGE"}
        ],
        "Projection": {"ProjectionType": "ALL"}
      }
    ]' \
  --billing-mode PAY_PER_REQUEST \
  --region $REGION

if [ $? -eq 0 ]; then
  echo "Waiting for $TABLE_UPLOADS table to be active..."
  aws dynamodb wait table-exists \
    --table-name $TABLE_UPLOADS \
    --region $REGION
  echo "✓ $TABLE_UPLOADS table created and active"
else
  echo "✗ Failed to create $TABLE_UPLOADS table"
  exit 1
fi

# Create chunks table (On-Demand)
echo ""
echo "Creating $TABLE_CHUNKS table (On-Demand)..."
aws dynamodb create-table \
  --table-name $TABLE_CHUNKS \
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
        "Projection": {"ProjectionType": "ALL"}
      }
    ]' \
  --billing-mode PAY_PER_REQUEST \
  --region $REGION

if [ $? -eq 0 ]; then
  echo "Waiting for $TABLE_CHUNKS table to be active..."
  aws dynamodb wait table-exists \
    --table-name $TABLE_CHUNKS \
    --region $REGION
  echo "✓ $TABLE_CHUNKS table created and active"
else
  echo "✗ Failed to create $TABLE_CHUNKS table"
  exit 1
fi

echo ""
echo "======================================================"
echo "All tables created successfully (On-Demand mode)!"
echo ""
echo "Tables:"
echo "  - $TABLE_UPLOADS"
echo "  - $TABLE_CHUNKS"
echo ""
echo "Verify tables:"
echo "  aws dynamodb describe-table --table-name $TABLE_UPLOADS --region $REGION"
echo "  aws dynamodb describe-table --table-name $TABLE_CHUNKS --region $REGION"

