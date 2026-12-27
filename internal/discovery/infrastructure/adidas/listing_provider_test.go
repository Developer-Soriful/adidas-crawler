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
		wantURL string
		wantErr bool
	}{
		{
			name:    "valid SEO product URL",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html",
			wantURL: "https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name:    "valid API product URL",
			url:     "https://www.adidas.jp/products/JQ5838/",
			wantURL: "https://www.adidas.jp/products/JQ5838/",
		},
		{
			name:    "normalize shop SEO product URL",
			url:     "https://shop.adidas.jp/stan-smith/JQ5838.html",
			wantURL: "https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name:    "normalize shop API product URL",
			url:     "https://shop.adidas.jp/products/JQ5838/",
			wantURL: "https://www.adidas.jp/products/JQ5838/",
		},
		{
			name:    "valid encoded slug product URL",
			url:     "https://www.adidas.jp/%E3%82%B9%E3%82%BF%E3%83%B3%E3%82%B9%E3%83%9F%E3%82%B9/JQ5838.html",
			wantURL: "https://www.adidas.jp/%E3%82%B9%E3%82%BF%E3%83%B3%E3%82%B9%E3%83%9F%E3%82%B9/JQ5838.html",
		},
		{
			name:    "valid hyphenated product number",
			url:     "https://www.adidas.jp/stan-smith/ABC-123.html",
			wantURL: "https://www.adidas.jp/stan-smith/ABC-123.html",
		},
		{
			name:    "reject external host",
			url:     "https://example.com/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject unexpected Adidas subdomain",
			url:     "https://m.adidas.jp/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject HTTP",
			url:     "http://www.adidas.jp/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject HTTP shop",
			url:     "http://shop.adidas.jp/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject credentials",
			url:     "https://user:pass@shop.adidas.jp/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject fragment",
			url:     "https://shop.adidas.jp/products/JQ5838/#details",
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
		{
			name:    "reject products path without product number",
			url:     "https://www.adidas.jp/products/",
			wantErr: true,
		},
		{
			name:    "reject products path with empty segment",
			url:     "https://www.adidas.jp/products//",
			wantErr: true,
		},
		{
			name:    "reject products path without trailing slash",
			url:     "https://www.adidas.jp/products/JQ5838",
			wantErr: true,
		},
		{
			name:    "reject products path with extra segments",
			url:     "https://www.adidas.jp/products/JQ5838/extra/",
			wantErr: true,
		},
		{
			name:    "reject empty slug",
			url:     "https://www.adidas.jp//JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject trailing slash after html",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html/",
			wantErr: true,
		},
		{
			name:    "reject empty slug segment",
			url:     "https://www.adidas.jp/stan-smith//JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject dot slug",
			url:     "https://www.adidas.jp/./JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject dotdot slug",
			url:     "https://www.adidas.jp/../JQ5838.html",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateProductURL(tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateProductURL() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.wantURL {
				t.Fatalf("validateProductURL() = %q, want %q", got, tt.wantURL)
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

	if provider.startURL != defaultMenListingURL {
		t.Fatalf("default start URL = %q, want %q", provider.startURL, defaultMenListingURL)
	}

	if defaultMenListingURL != "https://shop.adidas.jp/men/" {
		t.Fatalf("default listing URL = %q, want assessment URL", defaultMenListingURL)
	}
}

func TestNewProductDiscoveryProviderConfiguredListingURL(t *testing.T) {
	fetcher := &mockListingPageFetcher{}

	tests := []struct {
		name    string
		url     string
		wantURL string
		wantErr bool
	}{
		{
			name:    "accept shop listing URL",
			url:     "https://shop.adidas.jp/men/",
			wantURL: "https://shop.adidas.jp/men/",
		},
		{
			name:    "accept www listing URL",
			url:     "https://www.adidas.jp/men",
			wantURL: "https://www.adidas.jp/men",
		},
		{
			name:    "accept paginated shop listing URL",
			url:     "https://shop.adidas.jp/men/?start=48",
			wantURL: "https://shop.adidas.jp/men/?start=48",
		},
		{
			name:    "reject HTTP listing URL",
			url:     "http://shop.adidas.jp/men/",
			wantErr: true,
		},
		{
			name:    "reject external listing URL",
			url:     "https://example.com/men/",
			wantErr: true,
		},
		{
			name:    "reject credentials",
			url:     "https://user:pass@shop.adidas.jp/men/",
			wantErr: true,
		},
		{
			name:    "reject fragment",
			url:     "https://shop.adidas.jp/men/#products",
			wantErr: true,
		},
		{
			name:    "reject unsupported query",
			url:     "https://shop.adidas.jp/men/?page=2",
			wantErr: true,
		},
		{
			name:    "reject unsupported path",
			url:     "https://shop.adidas.jp/women/",
			wantErr: true,
		},
		{
			name:    "reject empty URL",
			url:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProductDiscoveryProvider(fetcher, tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("NewProductDiscoveryProvider() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && provider.startURL != tt.wantURL {
				t.Fatalf("startURL = %q, want %q", provider.startURL, tt.wantURL)
			}
		})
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

func TestProductDiscoveryProviderNormalizesShopHostAndRelativePagination(t *testing.T) {
	startURL := "https://shop.adidas.jp/men/"
	nextURL := "https://shop.adidas.jp/men/?start=48"

	fetcher := &mockListingPageFetcher{
		pages: map[string]*ListingPage{
			startURL: {
				Category: "Men",
				Products: []ListingProduct{
					{
						ProductNumber: "JQ5838",
						ProductURL:    "https://shop.adidas.jp/stan-smith/JQ5838.html",
					},
				},
				NextPageURL: "?start=48",
			},
			nextURL: {
				Category: "Men",
				Products: []ListingProduct{
					{
						ProductNumber: "HB9386",
						ProductURL:    "https://shop.adidas.jp/products/HB9386/",
					},
				},
			},
		},
	}

	provider, err := NewProductDiscoveryProvider(fetcher, startURL)
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	got, err := provider.Discover(context.Background(), 2)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 products, got %d", len(got))
	}

	wantURLs := []string{
		"https://www.adidas.jp/stan-smith/JQ5838.html",
		"https://www.adidas.jp/products/HB9386/",
	}

	for i, candidate := range got {
		if candidate.ProductURL != wantURLs[i] {
			t.Errorf("candidate[%d].ProductURL = %q, want %q", i, candidate.ProductURL, wantURLs[i])
		}
	}

	if len(fetcher.calls) != 2 || fetcher.calls[0] != startURL || fetcher.calls[1] != nextURL {
		t.Fatalf("unexpected fetcher calls: %v", fetcher.calls)
	}
}

func TestProductDiscoveryProviderRejectsWhitespaceProductURLs(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "leading whitespace",
			url:  " https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name: "trailing whitespace",
			url:  "https://www.adidas.jp/stan-smith/JQ5838.html ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			startURL := "https://shop.adidas.jp/men/"
			fetcher := &mockListingPageFetcher{
				pages: map[string]*ListingPage{
					startURL: {
						Category: "Men",
						Products: []ListingProduct{
							{
								ProductNumber: "JQ5838",
								ProductURL:    tt.url,
							},
						},
					},
				},
			}

			provider, err := NewProductDiscoveryProvider(fetcher, startURL)
			if err != nil {
				t.Fatalf("create provider: %v", err)
			}

			got, err := provider.Discover(context.Background(), 10)
			if err != nil {
				t.Fatalf("Discover() error = %v", err)
			}

			if len(got) != 0 {
				t.Fatalf("expected whitespace product URL to be rejected, got %+v", got)
			}
		})
	}
}

func TestProductDiscoveryProviderRejectsInvalidPaginationURLs(t *testing.T) {
	tests := []struct {
		name    string
		nextURL string
	}{
		{
			name:    "external host",
			nextURL: "https://example.com/men/?start=48",
		},
		{
			name:    "unsupported path",
			nextURL: "https://shop.adidas.jp/women/?start=48",
		},
		{
			name:    "unsupported query",
			nextURL: "https://shop.adidas.jp/men/?page=2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			startURL := "https://shop.adidas.jp/men/"
			fetcher := &mockListingPageFetcher{
				pages: map[string]*ListingPage{
					startURL: {
						Category: "Men",
						Products: []ListingProduct{
							{
								ProductNumber: "JQ5838",
								ProductURL:    "https://www.adidas.jp/stan-smith/JQ5838.html",
							},
						},
						NextPageURL: tt.nextURL,
					},
				},
			}

			provider, err := NewProductDiscoveryProvider(fetcher, startURL)
			if err != nil {
				t.Fatalf("create provider: %v", err)
			}

			_, err = provider.Discover(context.Background(), 10)
			if err == nil {
				t.Fatal("expected invalid pagination URL error")
			}

			if len(fetcher.calls) != 1 {
				t.Fatalf("expected only initial listing request, got %v", fetcher.calls)
			}

			if fetcher.calls[0] != startURL {
				t.Fatalf("initial request = %q, want %q", fetcher.calls[0], startURL)
			}
		})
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
