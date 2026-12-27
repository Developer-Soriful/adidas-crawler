package infrastructure

import (
	"context"
	"path/filepath"
	"testing"
)

func TestFixtureProviderDiscovers245UniqueProducts(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata")

	provider, err := NewFixtureProvider(fixtureDir)
	if err != nil {
		t.Fatal(err)
	}

	candidates, err := provider.Discover(context.Background(), 250)
	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 245 {
		t.Fatalf("discovered %d products, want 245", len(candidates))
	}

	seen := make(map[string]struct{}, len(candidates))

	for _, candidate := range candidates {
		if candidate.ProductNumber == "" {
			t.Error("found product with empty product number")
			continue
		}

		if candidate.ProductURL == "" {
			t.Errorf("product %s has empty URL", candidate.ProductNumber)
		}

		if _, exists := seen[candidate.ProductNumber]; exists {
			t.Errorf("duplicate product number: %s", candidate.ProductNumber)
			continue
		}

		seen[candidate.ProductNumber] = struct{}{}
	}

	t.Logf("Successfully discovered %d unique products", len(candidates))
}
