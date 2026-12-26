package adidas

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseListingPageFixture(t *testing.T) {
	fixturePath := filepath.Join(
		"..", "..", "..", "..",
		"testdata",
		"men_sneakers_page1.html",
	)

	file, err := os.Open(fixturePath)
	if err != nil {
		t.Fatalf("open HTML fixture: %v", err)
	}
	defer file.Close()

	page, err := ParseListingPage(file, defaultBaseURL)
	if err != nil {
		t.Fatalf("ParseListingPage() error = %v", err)
	}

	if page.Category != "メンズ スニーカー" {
		t.Errorf("unexpected category: got %q", page.Category)
	}

	if len(page.Products) != 48 {
		t.Fatalf("expected 48 products, got %d", len(page.Products))
	}

	first := page.Products[0]

	if first.ProductNumber != "JQ5838" {
		t.Errorf("unexpected product number: got %q", first.ProductNumber)
	}

	if first.Name != "スタンスミス Freizeit / Stan Smith Freizeit" {
		t.Errorf("unexpected product name: got %q", first.Name)
	}

	if first.Price == nil || *first.Price != 19800 {
		t.Errorf("unexpected price: got %v", first.Price)
	}

	if first.Currency != "JPY" {
		t.Errorf("unexpected currency: got %q", first.Currency)
	}

	if first.Rating == nil || *first.Rating != 4 {
		t.Errorf("unexpected rating: got %v", first.Rating)
	}

	if first.ReviewCount == nil || *first.ReviewCount != 1 {
		t.Errorf("unexpected review count: got %v", first.ReviewCount)
	}

	if !strings.HasPrefix(first.ProductURL, defaultBaseURL+"/") {
		t.Errorf("unexpected product URL: %q", first.ProductURL)
	}

	if !strings.HasPrefix(first.ImageURL, "https://assets.adidas.com/") {
		t.Errorf("unexpected image URL: %q", first.ImageURL)
	}

	if first.Availability != "https://schema.org/InStock" {
		t.Errorf("unexpected availability: %q", first.Availability)
	}

	if page.NextPageURL == "" {
		t.Fatal("expected a next page URL")
	}

	if !strings.Contains(page.NextPageURL, "start=48") {
		t.Errorf("expected next page start=48, got %q", page.NextPageURL)
	}
}

func TestParseListingPageMalformedJSONLD(t *testing.T) {
	source := `
	<html>
		<head>
			<script type="application/ld+json">
				{ invalid json }
			</script>
		</head>
	</html>`

	_, err := ParseListingPage(
		strings.NewReader(source),
		defaultBaseURL,
	)

	if err == nil {
		t.Fatal("expected error for malformed JSON-LD")
	}
}

func TestParseListingPageWithoutProducts(t *testing.T) {
	source := `<html><body><h1>No products</h1></body></html>`

	_, err := ParseListingPage(
		strings.NewReader(source),
		defaultBaseURL,
	)

	if err == nil {
		t.Fatal("expected error when no products are found")
	}
}

func TestParseProductWithMissingOptionalFields(t *testing.T) {
	source := `{
		"@type": "Product",
		"name": "Test Product",
		"url": "/test-product/ABC123.html",
		"offers": null,
		"aggregateRating": null
	}`

	product, err := parseProduct(
		[]byte(source),
		mustParseURL(t, defaultBaseURL),
	)

	if err != nil {
		t.Fatalf("parseProduct() error = %v", err)
	}

	if product.ProductNumber != "ABC123" {
		t.Errorf("unexpected product number: %q", product.ProductNumber)
	}

	if product.Price != nil {
		t.Errorf("expected missing price, got %v", product.Price)
	}

	if product.Rating != nil {
		t.Errorf("expected missing rating, got %v", product.Rating)
	}

	if product.ReviewCount != nil {
		t.Errorf("expected missing review count, got %v", product.ReviewCount)
	}
}

func TestParseProductRejectsExternalURL(t *testing.T) {
	source := `{
		"@type": "Product",
		"name": "External Product",
		"url": "https://example.com/product/ABC123.html"
	}`

	_, err := parseProduct(
		[]byte(source),
		mustParseURL(t, defaultBaseURL),
	)

	if err == nil {
		t.Fatal("expected external product URL to be rejected")
	}
}

func mustParseURL(t *testing.T, rawURL string) *url.URL {
	t.Helper()

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}

	return parsed
}
