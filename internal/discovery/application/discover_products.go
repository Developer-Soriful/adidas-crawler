package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
)

var ErrInvalidLimit = errors.New("product discovery limit must be greater than zero")

// CandidateProvider supplies product candidates from a listing source.
type CandidateProvider interface {
	Discover(ctx context.Context, limit int) ([]domain.ProductCandidate, error)
}

// DiscoverProductsUseCase orchestrates product discovery.
type productURLNormalizer func(string) (string, error)

type DiscoverProductsUseCase struct {
	provider            CandidateProvider
	normalizeProductURL productURLNormalizer
}

func NewDiscoverProductsUseCase(
	provider CandidateProvider,
) *DiscoverProductsUseCase {
	return newDiscoverProductsUseCase(provider, domain.NormalizeProductURL)
}

func NewFixtureDiscoverProductsUseCase(
	provider CandidateProvider,
) *DiscoverProductsUseCase {
	return newDiscoverProductsUseCase(provider, domain.NormalizeFixtureProductURL)
}

func newDiscoverProductsUseCase(
	provider CandidateProvider,
	normalizer productURLNormalizer,
) *DiscoverProductsUseCase {
	return &DiscoverProductsUseCase{
		provider:            provider,
		normalizeProductURL: normalizer,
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

		productURL := candidate.ProductURL
		if productURL == "" {
			continue
		}

		normalizedProductURL, err := uc.normalizeProductURL(productURL)
		if err != nil {
			continue
		}

		if _, exists := seen[normalizedProductURL]; exists {
			continue
		}

		candidate.ProductURL = normalizedProductURL
		seen[normalizedProductURL] = struct{}{}
		unique = append(unique, candidate)

		if len(unique) == limit {
			break
		}
	}

	return unique, nil
}
