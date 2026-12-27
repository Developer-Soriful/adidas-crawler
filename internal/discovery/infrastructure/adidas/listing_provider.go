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

const defaultMenListingURL = "https://www.adidas.jp/メンズ-スニーカー"

type listingPageFetcher interface {
	FetchListingPage(ctx context.Context, pageURL string) (*ListingPage, error)
}

type ProductDiscoveryProvider struct {
	fetcher  listingPageFetcher
	startURL string
}

func NewProductDiscoveryProvider(
	fetcher listingPageFetcher,
) (*ProductDiscoveryProvider, error) {
	if fetcher == nil {
		return nil, errors.New("listing page fetcher is required")
	}

	startURL, err := validateListingURL(defaultMenListingURL)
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

			productURL := strings.TrimSpace(product.ProductURL)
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

		currentURL = strings.TrimSpace(page.NextPageURL)
	}

	return candidates, nil
}

func normalizeListingPageURL(rawURL string) (string, error) {
	return validateListingURL(rawURL)
}

func validateProductURL(rawURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", errors.New("invalid product URL")
	}

	if parsed.Scheme != "https" ||
		parsed.Host != "www.adidas.jp" ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", errors.New("product URL must belong to Adidas Japan")
	}

	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")

	if len(segments) == 2 && segments[0] == "products" {
		if segments[1] == "" {
			return "", errors.New("invalid Adidas product path")
		}
		return parsed.String(), nil
	}

	if len(segments) == 2 {
		productNumber := strings.TrimSuffix(segments[1], ".html")

		if productNumber == "" || productNumber == segments[1] {
			return "", errors.New("invalid Adidas product path")
		}

		return parsed.String(), nil
	}

	return "", errors.New("invalid Adidas product path")
}
