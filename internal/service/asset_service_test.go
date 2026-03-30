package service

import (
	"context"
	"strings"
	"testing"

	"github.com/jyotishmoy12/asset-engine/internal/database"
	"github.com/jyotishmoy12/asset-engine/internal/storage"
)

func setupTestDeps() (*storage.R2Client, *database.ESClient, *database.RedisClient) {
	sClient, _ := storage.NewR2Client()
	eClient, _ := database.NewESClient()
	customRedis, err := database.NewRedisClient()
	if err != nil {
		panic(err)
	}

	return sClient, eClient, customRedis
}

func TestAssetService_BasicFlow(t *testing.T) {
	s, e, r := setupTestDeps()
	svc := NewAssetService(s, e, r)

	dummyContent := strings.NewReader("this is a test file")
	// Added "test_user" argument
	asset, err := svc.UploadAndIndex(context.Background(), "test_user", "test.txt", dummyContent, 19, "text/plain")

	if err != nil {
		t.Fatalf("UploadAndIndex failed: %v", err)
	}

	if asset.ID == "" {
		t.Error("Asset ID should not be empty")
	}
}

func TestAssetService_RealUpload(t *testing.T) {
	s, e, r := setupTestDeps()
	svc := NewAssetService(s, e, r)

	content := "Hello Cloudflare R2 from Go!"
	reader := strings.NewReader(content)

	// Added "test_user" argument
	asset, err := svc.UploadAndIndex(context.Background(), "test_user", "test-file.txt", reader, int64(len(content)), "text/plain")
	if err != nil {
		t.Fatalf("Actual R2 Upload failed: %v", err)
	}

	t.Logf("Successfully uploaded asset: %s", asset.ID)
}

func TestAssetService_FullIntegraton(t *testing.T) {
	s, e, r := setupTestDeps()
	svc := NewAssetService(s, e, r)

	content := "Testing the full pipeline!"
	reader := strings.NewReader(content)

	// Added "pipeline_user" argument
	asset, err := svc.UploadAndIndex(context.Background(), "pipeline_user", "pipeline-test.txt", reader, int64(len(content)), "text/plain")

	if err != nil {
		t.Fatalf("Pipeline failed: %v", err)
	}

	t.Logf("Asset ID: %s is now in R2 and searchable in ES!", asset.ID)
}

func TestAssetService_Search(t *testing.T) {
	s, e, r := setupTestDeps()
	svc := NewAssetService(s, e, r)

	results, err := svc.Search(context.Background(), "pipeline")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) == 0 {
		t.Log("Note: No results found. Ensure FullIntegration test ran first or index is refreshed.")
	} else {
		t.Logf("Found %d results. First result: %s", len(results), results[0].FileName)
	}
}

func TestAssetService_RateLimit(t *testing.T) {
	s, e, r := setupTestDeps()
	svc := NewAssetService(s, e, r)

	userID := "test_user_jyoti"
	ctx := context.Background()
	r.Client.Del(ctx, "rate_limit:"+userID)
	for i := 1; i <= 6; i++ {
		content := strings.NewReader("test content")
		_, err := svc.UploadAndIndex(ctx, userID, "test.txt", content, 12, "text/plain")

		if i <= 5 && err != nil {
			t.Fatalf("Upload %d should have succeeded but failed: %v", i, err)
		}

		if i == 6 {
			if err == nil {
				t.Error("Upload 6 should have been rate limited but it succeeded")
			} else {
				t.Logf("Upload 6 blocked correctly: %v", err)
			}
		}
	}
}
