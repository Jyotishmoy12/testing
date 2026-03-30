package storage

import (
	"os"
	"testing"
)

func TestR2Connection(t *testing.T) {
	t.Log("Key ID from ENV:", os.Getenv("R2_ACCESS_KEY_ID"))
	t.Log("Secret from ENV:", os.Getenv("R2_SECRET_ACCESS_KEY"))
	t.Log("Bucket URL from ENV:", os.Getenv("R2_BUCKET_URL"))
	client, err := NewR2Client()
	if err != nil {
		t.Fatalf("Failed to initialize R2: %v", err)
	}

	if client.S3Client == nil {
		t.Error("S3 Client was not initialized")
	}
}
