package adidas

import (
	"context"
	"fmt"
	"testing"
)

type mockListingPageFetcher struct {
	pages map[string]*ListingPage
	err   error
	calls []string
}

func (m *mockListingPageFetcher) FetchListingPage(
	ctx context.Context,
	pageURL string,
) (*ListingPage, error) {
	m.calls = append(m.calls, pageURL)

	if m.err != nil {
		return nil, m.err
	}

	page, ok := m.pages[pageURL]
	if !ok {
		return nil, fmt.Errorf("unexpected listing URL: %q", pageURL)
	}

	return page, nil
}

func TestValidateProductURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name: "valid SEO product URL",
			url:  "https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name: "valid API product URL",
			url:  "https://www.adidas.jp/products/JQ5838/",
		},
		{
			name:    "reject external host",
			url:     "https://example.com/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject HTTP",
			url:     "http://www.adidas.jp/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject query",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html?x=1",
			wantErr: true,
		},
		{
			name:    "reject missing product number",
			url:     "https://www.adidas.jp/stan-smith/.html",
			wantErr: true,
		},
		{
			name:    "reject invalid path",
			url:     "https://www.adidas.jp/stan-smith/JQ5838",
			wantErr: true,
		},
		{
			name:    "reject extra path segment",
			url:     "https://www.adidas.jp/a/b/JQ5838.html",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateProductURL(tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateProductURL() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewProductDiscoveryProvider(t *testing.T) {
	_, err := NewProductDiscoveryProvider(nil)
	if err == nil {
		t.Fatal("expected error for nil fetcher")
	}

	fetcher := &mockListingPageFetcher{}
	provider, err := NewProductDiscoveryProvider(fetcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if provider == nil {
		t.Fatal("expected provider")
	}
}

func TestProductDiscoveryProviderDiscover(t *testing.T) {
	startURL, err := validateListingURL(defaultMenListingURL)
	if err != nil {
		t.Fatalf("validate start URL: %v", err)
	}

	nextURL := "https://www.adidas.jp/%E3%83%A1%E3%83%B3%E3%82%BA-%E3%82%B9%E3%83%8B%E3%83%BC%E3%82%AB%E3%83%BC?start=48"
	fetcher := &mockListingPageFetcher{
		pages: map[string]*ListingPage{
			startURL: {
				Category: "Men Shoes",
				Products: []ListingProduct{
					{
						ProductNumber: "JQ5838",
						ProductURL:    "https://www.adidas.jp/stan-smith/JQ5838.html",
					},
					{
						ProductNumber: "JQ5838",
						ProductURL:    "https://www.adidas.jp/stan-smith/JQ5838.html",
					},
				},
				NextPageURL: nextURL,
			},
			nextURL: {
				Category: "Men Shoes",
				Products: []ListingProduct{
					{
						ProductNumber: "HB9386",
						ProductURL:    "https://www.adidas.jp/track-pants/HB9386.html",
					},
				},
			},
		},
	}

	provider, err := NewProductDiscoveryProvider(fetcher)
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	got, err := provider.Discover(context.Background(), 2)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 unique products, got %d", len(got))
	}

	if got[0].ProductNumber != "JQ5838" {
		t.Errorf("first product = %q, want JQ5838", got[0].ProductNumber)
	}

	if got[1].ProductNumber != "HB9386" {
		t.Errorf("second product = %q, want HB9386", got[1].ProductNumber)
	}

	if len(fetcher.calls) != 2 {
		t.Errorf("expected 2 listing requests, got %d", len(fetcher.calls))
	}
}

func TestProductDiscoveryProviderRejectsInvalidLimit(t *testing.T) {
	provider, err := NewProductDiscoveryProvider(&mockListingPageFetcher{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = provider.Discover(context.Background(), 0)
	if err == nil {
		t.Fatal("expected error for zero limit")
	}
}

func TestProductDiscoveryProviderRespectsCancellation(t *testing.T) {
	provider, err := NewProductDiscoveryProvider(&mockListingPageFetcher{})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = provider.Discover(ctx, 10)
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
