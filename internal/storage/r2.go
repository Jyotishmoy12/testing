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

type R2Client struct {
	S3Client *s3.Client
	Bucket   string
}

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

func (r *R2Client) UploadFile(ctx context.Context, key string, body io.Reader, contentType string) error {
	_, err := r.S3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(r.Bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	return err
}
