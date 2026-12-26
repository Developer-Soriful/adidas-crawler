package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
)

var ErrInvalidLimit = errors.New("product discovery limit must be greater than zero")

// CandidateProvider supplies product candidates from a listing source.
type CandidateProvider interface {
	Discover(ctx context.Context, limit int) ([]domain.ProductCandidate, error)
}

// DiscoverProductsUseCase orchestrates product discovery.
type DiscoverProductsUseCase struct {
	provider CandidateProvider
}

func NewDiscoverProductsUseCase(
	provider CandidateProvider,
) *DiscoverProductsUseCase {
	return &DiscoverProductsUseCase{
		provider: provider,
	}
}

// Execute discovers unique product candidates up to the requested limit.
func (uc *DiscoverProductsUseCase) Execute(
	ctx context.Context,
	limit int,
) ([]domain.ProductCandidate, error) {
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}

	if uc.provider == nil {
		return nil, errors.New("candidate provider is required")
	}

	candidates, err := uc.provider.Discover(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("discover product candidates: %w", err)
	}

	unique := make([]domain.ProductCandidate, 0, limit)
	seen := make(map[string]struct{}, limit)

	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		productURL := strings.TrimSpace(candidate.ProductURL)
		if productURL == "" {
			continue
		}

		parsedURL, err := url.ParseRequestURI(productURL)
		if err != nil ||
			parsedURL.Scheme != "https" ||
			parsedURL.Host != "www.adidas.jp" ||
			parsedURL.User != nil {
			continue
		}

		normalizedURL := strings.TrimRight(productURL, "/")

		if _, exists := seen[normalizedURL]; exists {
			continue
		}

		candidate.ProductURL = normalizedURL
		seen[normalizedURL] = struct{}{}
		unique = append(unique, candidate)

		if len(unique) == limit {
			break
		}
	}

	return unique, nil
}
