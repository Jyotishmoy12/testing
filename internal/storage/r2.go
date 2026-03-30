// Package storage provides interfaces and implementations for object storage operations.
// It currently supports Cloudflare R2 as the primary storage backend.
package storage

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/joho/godotenv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// R2Client is a wrapper around AWS S3 client configured for Cloudflare R2 storage.
// It manages connections and operations against a Cloudflare R2 bucket.
type R2Client struct {
	S3Client *s3.Client
	Bucket   string
}

// NewR2Client initializes a new R2Client by loading credentials from environment variables.
// It expects the following environment variables to be set:
//   - R2_ACCESS_KEY_ID: The Cloudflare R2 access key ID
//   - R2_SECRET_ACCESS_KEY: The Cloudflare R2 secret access key
//   - R2_BUCKET_URL: The endpoint URL for the R2 bucket
//
// Returns an error if any required environment variables are not set.
func NewR2Client() (*R2Client, error) {
	_ = godotenv.Load("../../.env")
	keyID := os.Getenv("R2_ACCESS_KEY_ID")
	secret := os.Getenv("R2_SECRET_ACCESS_KEY")
	endpoint := os.Getenv("R2_BUCKET_URL")

	if keyID == "" || secret == "" || endpoint == "" {
		return nil, fmt.Errorf("R2 credentials not set in environment variables")
	}
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("auto"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(keyID, secret, "")),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	return &R2Client{
		S3Client: client,
		Bucket:   "asset-engine-bucket",
	}, nil
}

// UploadFile uploads a file to the R2 bucket with the specified key and content type.
// It reads from the provided io.Reader and stores the data in R2 with the given key.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout handling
//   - key: The object key/path in the R2 bucket
//   - body: An io.Reader containing the file data to upload
//   - contentType: The MIME type of the file being uploaded
//
// Returns an error if the upload operation fails.
func (r *R2Client) UploadFile(ctx context.Context, key string, body io.Reader, contentType string) error {
	_, err := r.S3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(r.Bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	return err
}
