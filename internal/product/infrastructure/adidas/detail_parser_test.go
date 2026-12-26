package adidas

import (
	"errors"
	"os"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

func TestParseProductDetailFixture(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/product_detail_HB9386.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	product, err := ParseProductDetail(data)
	if err != nil {
		t.Fatalf("ParseProductDetail() error = %v", err)
	}

	if product.ProductNumber != "HB9386" {
		t.Errorf("ProductNumber = %q, want HB9386", product.ProductNumber)
	}

	if product.Name == "" {
		t.Error("product name should not be empty")
	}

	if product.Price == nil {
		t.Fatal("Price should not be nil")
	}

	if product.Price.Amount != 9889 {
		t.Errorf("Price.Amount = %d, want 9889", product.Price.Amount)
	}

	if product.Price.Currency != "JPY" {
		t.Errorf("Price.Currency = %q, want JPY", product.Price.Currency)
	}

	if len(product.Categories) == 0 {
		t.Error("expected product categories")
	}

	if product.CrawledAt.IsZero() {
		t.Error("CrawledAt should be populated")
	}
	if product.ModelNumber != "14245" {
		t.Errorf("ModelNumber = %q, want 14245", product.ModelNumber)
	}

	if product.Gender != "M" {
		t.Errorf("Gender = %q, want M", product.Gender)
	}

	if product.Color != "App Sky Rush" {
		t.Errorf("Color = %q, want App Sky Rush", product.Color)
	}

	if product.SizeCategory != "bottoms" {
		t.Errorf("SizeCategory = %q, want bottoms", product.SizeCategory)
	}

	if len(product.ProductTypes) == 0 {
		t.Error("expected product types")
	}

	if len(product.CareInstructions) == 0 {
		t.Error("expected care instructions")
	}

	if len(product.ExtraCareInstructions) == 0 {
		t.Error("expected extra care instructions")
	}
}

func TestParseProductDetailEmptyInput(t *testing.T) {
	_, err := ParseProductDetail(nil)

	if !errors.Is(err, ErrEmptyProductDetail) {
		t.Errorf("error = %v, want ErrEmptyProductDetail", err)
	}
}

func TestParseProductDetailInvalidJSON(t *testing.T) {
	_, err := ParseProductDetail([]byte(`{"product_id":`))

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestParseProductDetailMissingProductID(t *testing.T) {
	data := []byte(`{
		"product_name": "Test Product"
	}`)

	_, err := ParseProductDetail(data)

	if !errors.Is(err, ErrMissingProductID) {
		t.Errorf("error = %v, want ErrMissingProductID", err)
	}
}

func TestParseProductDetailMissingOptionalFields(t *testing.T) {
	data := []byte(`{
		"product_id": "TEST123",
		"product_name": "Test Product"
	}`)

	product, err := ParseProductDetail(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if product.ProductNumber != "TEST123" {
		t.Errorf("ProductNumber = %q, want TEST123", product.ProductNumber)
	}

	if product.Price == nil {
		t.Fatal("Price should not be nil")
	}

	if product.Price.Amount != 0 {
		t.Errorf("Price.Amount = %d, want 0", product.Price.Amount)
	}

	if product.Price.Currency != "" {
		t.Errorf("Price.Currency = %q, want empty string", product.Price.Currency)
	}

	if len(product.Images) != 0 {
		t.Errorf("Images length = %d, want 0", len(product.Images))
	}
}

func TestParseProductDetailDoesNotDuplicateImages(t *testing.T) {
	data := []byte(`{
		"product_id": "TEST123",
		"description": {
			"image": "https://example.com/image.jpg"
		},
		"_embedded": {
			"thumbnail_image": {
				"href": "https://example.com/image.jpg"
			}
		}
	}`)

	product, err := ParseProductDetail(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(product.Images) != 1 {
		t.Errorf("Images length = %d, want 1", len(product.Images))
	}
}

var _ domain.Product

func TestParseProductDetailWithMetadataFixture(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/product_detail_HB9386.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	result, err := ParseProductDetailWithMetadata(data)
	if err != nil {
		t.Fatalf("ParseProductDetailWithMetadata() error = %v", err)
	}

	if result.Product.ProductNumber != "HB9386" {
		t.Errorf(
			"ProductNumber = %q, want HB9386",
			result.Product.ProductNumber,
		)
	}

	wantStatisticsURL := "https://www.adidas.jp/gw/prd/reviews/HB9386/statistics/14245"
	if result.StatisticsURL != wantStatisticsURL {
		t.Errorf(
			"StatisticsURL = %q, want %q",
			result.StatisticsURL,
			wantStatisticsURL,
		)
	}

	wantReviewsURL := "https://www.adidas.jp/gw/prd/reviews/HB9386"
	if result.FirstReviewsURL != wantReviewsURL {
		t.Errorf(
			"FirstReviewsURL = %q, want %q",
			result.FirstReviewsURL,
			wantReviewsURL,
		)
	}

	if result.Product.Price == nil || result.Product.Price.Amount != 9889 {
		t.Error("product price was not preserved")
	}
}
