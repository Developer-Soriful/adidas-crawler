package infrastructure

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fixtureProductURL    = "https://www.adidas.jp/%E3%82%A2%E3%83%87%E3%82%A3%E3%82%AB%E3%83%A9%E3%83%BC-%E3%82%AF%E3%83%A9%E3%82%B7%E3%83%83%E3%82%AF%E3%82%B9-%E3%83%95%E3%82%A1%E3%82%A4%E3%83%A4%E3%83%BC%E3%83%90%E3%83%BC%E3%83%89-primeblue-%E3%83%88%E3%83%A9%E3%83%83%E3%82%AF%E3%83%91%E3%83%B3%E3%83%84%EF%BC%88%E3%82%B8%E3%83%A3%E3%83%BC%E3%82%B8%EF%BC%89/HB9386.html"
	fixtureStatisticsURL = "https://www.adidas.jp/gw/prd/reviews/HB9386/statistics/14245"
	fixtureReviewURL     = "https://www.adidas.jp/gw/prd/reviews/HB9386"
)

func newTestFixtureProvider(t *testing.T) *FixtureProvider {
	t.Helper()

	fixtureDir := filepath.Join("..", "..", "..", "testdata")

	provider, err := NewFixtureProvider(fixtureDir)
	if err != nil {
		t.Fatalf("NewFixtureProvider() error = %v", err)
	}

	return provider
}

func TestFixtureProviderRejectsInvalidProductDetailURL(t *testing.T) {
	provider := newTestFixtureProvider(t)

	tests := []struct {
		name string
		url  string
	}{
		{name: "empty URL", url: ""},
		{name: "different product URL", url: "https://www.adidas.jp/products/OTHER.html"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := provider.FetchProductDetailWithMetadata(
				context.Background(),
				tt.url,
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if !strings.Contains(err.Error(), "fixture product URL") &&
				!strings.Contains(err.Error(), "product URL is required") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestFixtureProviderAcceptsMatchingProductDetailURL(t *testing.T) {
	provider := newTestFixtureProvider(t)

	result, err := provider.FetchProductDetailWithMetadata(
		context.Background(),
		fixtureProductURL,
	)
	if err != nil {
		t.Fatalf("FetchProductDetailWithMetadata() error = %v", err)
	}

	if result.Product.ProductNumber != "HB9386" {
		t.Errorf("ProductNumber = %q, want HB9386", result.Product.ProductNumber)
	}

	if result.StatisticsURL != fixtureStatisticsURL {
		t.Errorf("StatisticsURL = %q, want %q", result.StatisticsURL, fixtureStatisticsURL)
	}

	if result.FirstReviewsURL != fixtureReviewURL {
		t.Errorf("FirstReviewsURL = %q, want %q", result.FirstReviewsURL, fixtureReviewURL)
	}
}

func TestFixtureProviderRejectsInvalidReviewStatisticsURL(t *testing.T) {
	provider := newTestFixtureProvider(t)

	_, err := provider.FetchReviewStatistics(
		context.Background(),
		"https://www.adidas.jp/gw/prd/reviews/OTHER/statistics/123",
	)

	if err == nil {
		t.Fatal("expected URL mismatch error, got nil")
	}
}

func TestFixtureProviderAcceptsMatchingReviewStatisticsURL(t *testing.T) {
	provider := newTestFixtureProvider(t)

	_, err := provider.FetchReviewStatistics(
		context.Background(),
		fixtureStatisticsURL,
	)

	if err != nil {
		t.Fatalf("FetchReviewStatistics() error = %v", err)
	}
}

func TestFixtureProviderRejectsInvalidReviewPageURL(t *testing.T) {
	provider := newTestFixtureProvider(t)

	_, err := provider.FetchReviewPage(
		context.Background(),
		"https://www.adidas.jp/gw/prd/reviews/OTHER",
	)

	if err == nil {
		t.Fatal("expected URL mismatch error, got nil")
	}
}

func TestFixtureProviderAcceptsMatchingReviewPageURL(t *testing.T) {
	provider := newTestFixtureProvider(t)

	_, err := provider.FetchReviewPage(
		context.Background(),
		fixtureReviewURL,
	)

	if err != nil {
		t.Fatalf("FetchReviewPage() error = %v", err)
	}
}
func TestFixtureProviderFetchProductStock(t *testing.T) {
	provider := newTestFixtureProvider(t)

	stock, err := provider.FetchProductStock(
		context.Background(),
		"HB9386",
	)
	if err != nil {
		t.Fatalf("FetchProductStock() error = %v", err)
	}

	if stock.ProductNumber != "HB9386" {
		t.Errorf(
			"ProductNumber = %q, want HB9386",
			stock.ProductNumber,
		)
	}

	if stock.Status != "OUT_OF_STOCK" {
		t.Errorf(
			"Status = %q, want OUT_OF_STOCK",
			stock.Status,
		)
	}

	if len(stock.Variants) != 11 {
		t.Fatalf(
			"len(Variants) = %d, want 11",
			len(stock.Variants),
		)
	}

	expected := []struct {
		sku   string
		label string
	}{
		{"HB9386_760", "XS"},
		{"HB9386_770", "S"},
		{"HB9386_780", "M"},
		{"HB9386_790", "L"},
		{"HB9386_800", "O (XL)"},
		{"HB9386_810", "XO (2XL)"},
		{"HB9386_820", "2XO (3XL)"},
		{"HB9386_830", "3XO (4XL)"},
		{"HB9386_840", "4XO (5XL)"},
		{"HB9386_850", "5XO (6XL)"},
		{"HB9386_860", "6XO (7XL)"},
	}

	for i, variant := range stock.Variants {
		if variant.SKU != expected[i].sku {
			t.Errorf(
				"Variants[%d].SKU = %q, want %q",
				i, variant.SKU, expected[i].sku,
			)
		}

		if variant.Label != expected[i].label {
			t.Errorf(
				"Variants[%d].Label = %q, want %q",
				i, variant.Label, expected[i].label,
			)
		}

		if variant.Available {
			t.Errorf("Variants[%d].Available = true, want false", i)
		}

		if variant.StockStatus != "OUT_OF_STOCK" {
			t.Errorf(
				"Variants[%d].StockStatus = %q, want OUT_OF_STOCK",
				i, variant.StockStatus,
			)
		}

		if variant.Quantity != 0 {
			t.Errorf(
				"Variants[%d].Quantity = %d, want 0",
				i, variant.Quantity,
			)
		}
	}
}

func TestFixtureProviderRejectsUnsupportedProductStock(t *testing.T) {
	provider := newTestFixtureProvider(t)

	_, err := provider.FetchProductStock(
		context.Background(),
		"UNKNOWN123",
	)
	if err == nil {
		t.Fatal("expected error for unsupported product stock fixture")
	}

	if !strings.Contains(err.Error(), "stock fixture is unavailable") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFixtureProviderFetchProductStockRespectsContextCancellation(t *testing.T) {
	provider := newTestFixtureProvider(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.FetchProductStock(ctx, "HB9386")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want %v", err, context.Canceled)
	}
}

func TestFixtureProviderFetchReviewStatisticsRespectsContextCancellation(t *testing.T) {
	provider := newTestFixtureProvider(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.FetchReviewStatistics(
		ctx,
		fixtureStatisticsURL,
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want %v", err, context.Canceled)
	}
}

func TestFixtureProviderFetchReviewPageRespectsContextCancellation(t *testing.T) {
	provider := newTestFixtureProvider(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.FetchReviewPage(
		ctx,
		fixtureReviewURL,
	)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want %v", err, context.Canceled)
	}
}
