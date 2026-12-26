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
		{"reject HTTP", "http://www.adidas.jp/men/", true},
		{"reject external host", "https://example.com/men/", true},
		{"reject unexpected Adidas subdomain", "https://shop.adidas.jp/men/", true},
		{"reject product page", "https://www.adidas.jp/products/HB9386/", true},
		{"reject credentials", "https://user:pass@www.adidas.jp/men/", true},
		{"reject fragment", "https://www.adidas.jp/men/#products", true},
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
