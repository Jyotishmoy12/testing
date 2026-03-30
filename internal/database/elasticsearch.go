package database

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/jyotishmoy12/asset-engine/internal/models"
)

type ESClient struct {
	Client *elasticsearch.Client
}

func NewESClient() (*ESClient, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{
			"http://localhost:9200",
		},
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("error creating the es client: %s", err)
	}
	res, err := client.Info()
	if err != nil {
		return nil, fmt.Errorf("error getting response: %s", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return nil, fmt.Errorf("error: %s", res.String())
	}
	return &ESClient{Client: client}, nil
}

func (e *ESClient) IndexAsset(ctx context.Context, asset *models.AssetMetadata) error {
	data, err := json.Marshal(asset)
	if err != nil {
		return fmt.Errorf("error marshaling asset: %s", err)
	}
	res, err := e.Client.Index(
		"assets",
		bytes.NewReader(data),
		e.Client.Index.WithDocumentID(asset.ID),
		e.Client.Index.WithContext(ctx),
		e.Client.Index.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("error indexing asset: %s", err)
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("error: %s", res.String())
	}
	return nil
}

func (e *ESClient) SearchAssets(ctx context.Context, query string) ([]models.AssetMetadata, error) {
	var buf bytes.Buffer
	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"wildcard": map[string]interface{}{
				"file_name": map[string]interface{}{
					"value":            "*" + query + "*",
					"case_insensitive": true,
				},
			},
		},
	}
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return nil, fmt.Errorf("error encoding search query: %s", err)
	}
	res, err := e.Client.Search(
		e.Client.Search.WithContext(ctx),
		e.Client.Search.WithIndex("assets"),
		e.Client.Search.WithBody(&buf),
		e.Client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("error getting response: %s", err)
	}
	defer res.Body.Close()

	var r map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("error parsing the response body: %s", err)
	}
	var assets []models.AssetMetadata
	for _, hit := range r["hits"].(map[string]interface{})["hits"].([]interface{}) {
		source := hit.(map[string]interface{})["_source"]
		assetJSON, _ := json.Marshal(source)
		var asset models.AssetMetadata
		json.Unmarshal(assetJSON, &asset)
		assets = append(assets, asset)
	}
	return assets, nil
}
