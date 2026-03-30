package database

import (
	"testing"
)

func TestESConnection(t *testing.T) {
	client, err := NewESClient()
	if err != nil {
		t.Fatalf("Failed to connect to Elasticsearch: %v", err)
	}

	if client.Client == nil {
		t.Error("ES Client was not initialized")
	}
}
