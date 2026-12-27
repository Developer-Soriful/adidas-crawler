package adidas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewListingClient(t *testing.T) {
	if _, err := NewListingClient(nil); err == nil {
		t.Fatal("expected error for nil HTTP client")
	}

	client, err := NewListingClient(http.DefaultClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client == nil {
		t.Fatal("expected a listing client")
	}
}

func TestValidateListingURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"valid men's listing", "https://www.adidas.jp/men/", false},
		{"valid URL without trailing slash", "https://www.adidas.jp/men", false},
		{"valid shop listing", "https://shop.adidas.jp/men/", false},
		{"valid uppercase shop listing", "https://SHOP.ADIDAS.JP/men/", false},
		{"valid uppercase www listing", "https://WWW.ADIDAS.JP/men/", false},
		{"valid shop listing with pagination", "https://shop.adidas.jp/men/?start=48", false},
		{"valid www SEO listing", "https://www.adidas.jp/%E3%83%A1%E3%83%B3%E3%82%BA-%E3%82%B9%E3%83%8B%E3%83%BC%E3%82%AB%E3%83%BC", false},
		{"reject HTTP www", "http://www.adidas.jp/men/", true},
		{"reject HTTP shop", "http://shop.adidas.jp/men/", true},
		{"reject external host", "https://example.com/men/", true},
		{"reject unexpected Adidas subdomain", "https://m.adidas.jp/men/", true},
		{"reject lookalike host", "https://shop.adidas.jp.example.com/men/", true},
		{"reject product page", "https://www.adidas.jp/products/HB9386/", true},
		{"reject shop product page", "https://shop.adidas.jp/products/HB9386/", true},
		{"reject credentials", "https://user:pass@www.adidas.jp/men/", true},
		{"reject shop credentials", "https://user:pass@shop.adidas.jp/men/", true},
		{"reject fragment", "https://www.adidas.jp/men/#products", true},
		{"reject shop fragment", "https://shop.adidas.jp/men/#products", true},
		{"reject unsupported query parameter", "https://shop.adidas.jp/men/?page=2", true},
		{"reject non-numeric pagination offset", "https://shop.adidas.jp/men/?start=abc", true},
		{"reject negative pagination offset", "https://shop.adidas.jp/men/?start=-48", true},
		{"reject misaligned pagination offset", "https://shop.adidas.jp/men/?start=1", true},
		{"reject duplicate pagination offsets", "https://shop.adidas.jp/men/?start=48&start=96", true},
		{"reject unsupported path", "https://shop.adidas.jp/women/", true},
		{"reject empty URL", "", true},
		{"reject malformed URL", "not-a-url", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateListingURL(tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateListingURL() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFetchListingPage(t *testing.T) {
	fixture := readListingFixture(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}

		if r.URL.Path != "/men/" {
			t.Errorf("unexpected request path: %s", r.URL.Path)
		}

		if got := r.Header.Get("Accept"); got != "text/html" {
			t.Errorf("unexpected Accept header: %q", got)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	// Use the test server transport while keeping the production URL validation.
	client, err := NewListingClient(server.Client())
	if err != nil {
		t.Fatal(err)
	}

	// Exercise the fetch logic against the test server by replacing the
	// validated production URL with the local test server URL.
	page, err := client.fetchValidatedListingPage(
		context.Background(),
		server.URL+"/men/",
	)
	if err != nil {
		t.Fatalf("fetch listing page: %v", err)
	}

	if len(page.Products) != 48 {
		t.Fatalf("expected 48 products, got %d", len(page.Products))
	}

	if page.Products[0].ProductNumber != "JQ5838" {
		t.Errorf("unexpected first product: %q", page.Products[0].ProductNumber)
	}
}

func TestFetchListingPageUsesRequestedURLAsParseBase(t *testing.T) {
	const listingHTML = `<html><head><script type="application/ld+json">
	{"@graph":[{"@type":"ItemList","name":"Men","itemListElement":[{"item":{"@type":"Product","name":"Stan Smith","url":"https://shop.adidas.jp/stan-smith/JQ5838.html"}}]}]}
	</script></head><body>
	<a data-testid="pagination-next-button" href="?start=48">Next</a>
	</body></html>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(listingHTML))
	}))
	defer server.Close()

	client, err := NewListingClient(server.Client())
	if err != nil {
		t.Fatal(err)
	}

	page, err := client.fetchValidatedListingPage(
		context.Background(),
		server.URL+"/men/",
	)
	if err != nil {
		t.Fatalf("fetch listing page: %v", err)
	}

	if len(page.Products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(page.Products))
	}

	if got := page.Products[0].ProductURL; got != "https://www.adidas.jp/stan-smith/JQ5838.html" {
		t.Errorf("ProductURL = %q, want normalized www URL", got)
	}

	if got, want := page.NextPageURL, server.URL+"/men/?start=48"; got != want {
		t.Errorf("NextPageURL = %q, want %q", got, want)
	}
}

func TestFetchListingPageRejectsInvalidURLBeforeRequest(t *testing.T) {
	client, err := NewListingClient(http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchListingPage(
		context.Background(),
		"https://example.com/men/",
	)
	if err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestFetchListingPageHandlesHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Forbidden", http.StatusForbidden)
	}))
	defer server.Close()

	client, err := NewListingClient(server.Client())
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.fetchValidatedListingPage(
		context.Background(),
		server.URL+"/men/",
	)
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("expected HTTP 403 error, got %v", err)
	}
}

func TestFetchListingPageRejectsNonHTML(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":"not html"}`))
	}))
	defer server.Close()

	client, err := NewListingClient(server.Client())
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.fetchValidatedListingPage(
		context.Background(),
		server.URL+"/men/",
	)
	if err == nil {
		t.Fatal("expected non-HTML response error")
	}
}

func TestFetchListingPageRespectsContextCancellation(t *testing.T) {
	client, err := NewListingClient(http.DefaultClient)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.FetchListingPage(ctx, "https://www.adidas.jp/men/")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func readListingFixture(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(
		filepath.Join("..", "..", "..", "..", "testdata", "men_sneakers_page1.html"),
	)
	if err != nil {
		t.Fatalf("read listing fixture: %v", err)
	}

	return data
}
