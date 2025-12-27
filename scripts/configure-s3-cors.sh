#!/bin/bash

# Script to configure CORS on S3 bucket for video upload system
# Usage: ./scripts/configure-s3-cors.sh [bucket-name] [region]

BUCKET_NAME="${1:-sarthak-sample-v2}"
REGION="${2:-ap-south-1}"

echo "Configuring CORS for S3 bucket: $BUCKET_NAME in region: $REGION"

# Create CORS configuration JSON
CORS_CONFIG=$(cat <<EOF
{
  "CORSRules": [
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
}
EOF
)

# Save CORS config to temporary file
TEMP_FILE=$(mktemp)
echo "$CORS_CONFIG" > "$TEMP_FILE"

# Apply CORS configuration
aws s3api put-bucket-cors \
  --bucket "$BUCKET_NAME" \
  --region "$REGION" \
  --cors-configuration "file://$TEMP_FILE"

if [ $? -eq 0 ]; then
  echo "✓ CORS configuration applied successfully!"
  echo ""
  echo "To verify, run:"
  echo "  aws s3api get-bucket-cors --bucket $BUCKET_NAME --region $REGION"
else
  echo "✗ Failed to apply CORS configuration"
  echo "Make sure you have AWS CLI configured with appropriate permissions"
  exit 1
fi

# Cleanup
rm "$TEMP_FILE"

