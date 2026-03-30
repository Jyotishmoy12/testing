package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jyotishmoy12/asset-engine/internal/database"
	"github.com/jyotishmoy12/asset-engine/internal/metrics"
	"github.com/jyotishmoy12/asset-engine/internal/models"
	"github.com/jyotishmoy12/asset-engine/internal/storage"
)

type AssetService struct {
	storage *storage.R2Client
	es      *database.ESClient
	redis   *database.RedisClient
}

func NewAssetService(s *storage.R2Client, e *database.ESClient, r *database.RedisClient) *AssetService {
	return &AssetService{
		storage: s,
		es:      e,
		redis:   r,
	}
}

// SearchHandler handles the HTTP GET request for searching assets
// @Summary Search assets
// @Description Search for assets by filename in Elasticsearch
// @Tags assets
// @Produce json
// @Param q query string true "Search query (filename)"
// @Success 200 {array} models.AssetMetadata
// @Router /search [get]
func (s *AssetService) SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}
	results, err := s.Search(r.Context(), query)
	if err != nil {
		http.Error(w, fmt.Sprintf("Search failed: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// @Summary Upload an asset
// @Description Uploads a file to R2 and indexes it in Elasticsearch
// @Tags assets
// @Accept mpfd
// @Produce json
// @Param file formData file true "The file to upload"
// @Param userID formData string true "User ID for rate limiting"
// @Success 200 {object} models.AssetMetadata
// @Failure 429 {string} string "Rate limit exceeded"
// @Router /upload [post]
// UploadHandler handles the HTTP request from Swagger/Browser
func (s *AssetService) UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.ParseMultipartForm(10 << 20)
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Could not get file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	userID := r.FormValue("userID")
	asset, err := s.UploadAndIndex(r.Context(), userID, header.Filename, file, header.Size, header.Header.Get("Content-Type"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "Successfully uploaded: %s", asset.ID)
}
func (s *AssetService) UploadAndIndex(ctx context.Context, userID string, fileName string, fileContent io.Reader, size int64, contentType string) (*models.AssetMetadata, error) {
	allowed, err := s.redis.CheckRateLimit(ctx, userID, 5, time.Minute)
	if err != nil {
		return nil, fmt.Errorf("rate limit check failed: %w", err)
	}

	if !allowed {
		metrics.RateLimitHits.Inc()
		return nil, fmt.Errorf("rate limit exceeded for user %s: max 5 uploads per minute", userID)
	}
	assetID := uuid.New().String()

	err = s.storage.UploadFile(ctx, assetID, fileContent, contentType)
	if err != nil {
		return nil, fmt.Errorf("r2 upload failed: %w", err)
	}
	asset := &models.AssetMetadata{
		ID:        assetID,
		FileName:  fileName,
		FileType:  contentType,
		Size:      size,
		R2URL:     fmt.Sprintf("https://asset-engine-bucket.your-account.r2.cloudflarestorage.com/%s", assetID),
		CreatedAt: time.Now(),
	}
	err = s.es.IndexAsset(ctx, asset)
	if err != nil {
		return nil, fmt.Errorf("elasticsearch indexing failed: %w", err)
	}

	metrics.UploadsTotal.Inc()
	return asset, nil
}

func (s *AssetService) Search(ctx context.Context, fileName string) ([]models.AssetMetadata, error) {
	return s.es.SearchAssets(ctx, fileName)
}
