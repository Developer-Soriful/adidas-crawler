package adidas

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
)

const (
	DefaultListingURL    = "https://shop.adidas.jp/men/"
	defaultMenListingURL = DefaultListingURL
)

func isApprovedAdidasHost(host string) bool {
	return domain.IsApprovedAdidasHost(host)
}

type listingPageFetcher interface {
	FetchListingPage(ctx context.Context, pageURL string) (*ListingPage, error)
}

type ProductDiscoveryProvider struct {
	fetcher  listingPageFetcher
	startURL string
}

func NewProductDiscoveryProvider(
	fetcher listingPageFetcher,
	listingURLs ...string,
) (*ProductDiscoveryProvider, error) {
	if fetcher == nil {
		return nil, errors.New("listing page fetcher is required")
	}

	if len(listingURLs) > 1 {
		return nil, errors.New("at most one listing URL is allowed")
	}

	listingURL := defaultMenListingURL

	if len(listingURLs) == 1 {
		listingURL = strings.TrimSpace(listingURLs[0])
		if listingURL == "" {
			return nil, errors.New("listing URL is required")
		}
	}

	startURL, err := validateListingURL(listingURL)
	if err != nil {
		return nil, fmt.Errorf("validate initial listing URL: %w", err)
	}

	return &ProductDiscoveryProvider{
		fetcher:  fetcher,
		startURL: startURL,
	}, nil
}

// Discover retrieves unique product candidates across listing pages.
func (p *ProductDiscoveryProvider) Discover(
	ctx context.Context,
	limit int,
) ([]domain.ProductCandidate, error) {
	if limit <= 0 {
		return nil, errors.New("product discovery limit must be greater than zero")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	candidates := make([]domain.ProductCandidate, 0, limit)
	seenProducts := make(map[string]struct{}, limit)
	visitedPages := make(map[string]struct{})

	currentURL := p.startURL

	for currentURL != "" && len(candidates) < limit {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		normalizedURL, err := normalizeListingPageURL(currentURL)
		if err != nil {
			return nil, fmt.Errorf("invalid pagination URL: %w", err)
		}

		if _, exists := visitedPages[normalizedURL]; exists {
			return nil, fmt.Errorf("pagination loop detected at %s", normalizedURL)
		}

		visitedPages[normalizedURL] = struct{}{}

		page, err := p.fetcher.FetchListingPage(ctx, normalizedURL)
		if err != nil {
			return nil, fmt.Errorf("fetch listing page %s: %w", normalizedURL, err)
		}

		if page == nil {
			return nil, errors.New("listing fetcher returned a nil page")
		}

		discoveredAt := time.Now().UTC()

		for _, product := range page.Products {
			if err := ctx.Err(); err != nil {
				return nil, err
			}

			productURL := product.ProductURL
			if productURL == "" || product.ProductNumber == "" {
				continue
			}

			validProductURL, err := validateProductURL(productURL)
			if err != nil {
				continue
			}

			if _, exists := seenProducts[validProductURL]; exists {
				continue
			}

			seenProducts[validProductURL] = struct{}{}

			candidates = append(candidates, domain.ProductCandidate{
				ProductNumber: product.ProductNumber,
				ProductURL:    validProductURL,
				Category:      page.Category,
				Name:          product.Name,
				ImageURL:      product.ImageURL,
				Price:         product.Price,
				Currency:      product.Currency,
				Rating:        product.Rating,
				ReviewCount:   product.ReviewCount,
				DiscoveredAt:  discoveredAt,
			})

			if len(candidates) == limit {
				break
			}
		}

		if len(candidates) >= limit {
			break
		}

		nextURL := strings.TrimSpace(page.NextPageURL)
		if nextURL == "" {
			currentURL = ""
			continue
		}

		baseURL, err := url.Parse(normalizedURL)
		if err != nil {
			return nil, fmt.Errorf("invalid pagination base URL: %w", err)
		}

		referenceURL, err := url.Parse(nextURL)
		if err != nil {
			return nil, fmt.Errorf("invalid pagination URL: %w", err)
		}

		currentURL = baseURL.ResolveReference(referenceURL).String()
	}

	return candidates, nil
}

func normalizeListingPageURL(rawURL string) (string, error) {
	return validateListingURL(rawURL)
}

func validateProductURL(rawURL string) (string, error) {
	return domain.NormalizeProductURL(rawURL)
}
