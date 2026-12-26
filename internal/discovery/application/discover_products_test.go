package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
)

type mockCandidateProvider struct {
	candidates    []domain.ProductCandidate
	err           error
	receivedLimit int
}

func (m *mockCandidateProvider) Discover(
	ctx context.Context,
	limit int,
) ([]domain.ProductCandidate, error) {
	m.receivedLimit = limit

	if m.err != nil {
		return nil, m.err
	}

	return m.candidates, nil
}

func TestDiscoverProductsExecute(t *testing.T) {
	tests := []struct {
		name          string
		candidates    []domain.ProductCandidate
		limit         int
		expectedCount int
		expectedErr   error
	}{
		{
			name: "discovers unique products",
			candidates: []domain.ProductCandidate{
				{ProductNumber: "HB9386", ProductURL: "https://www.adidas.jp/products/HB9386/"},
				{ProductNumber: "HB9387", ProductURL: "https://www.adidas.jp/products/HB9387/"},
			},
			limit:         10,
			expectedCount: 2,
		},
		{
			name: "removes duplicate URLs",
			candidates: []domain.ProductCandidate{
				{ProductNumber: "HB9386", ProductURL: "https://www.adidas.jp/products/HB9386/"},
				{ProductNumber: "HB9386", ProductURL: "https://www.adidas.jp/products/HB9386"},
			},
			limit:         10,
			expectedCount: 1,
		},
		{
			name: "ignores invalid URLs",
			candidates: []domain.ProductCandidate{
				{ProductURL: ""},
				{ProductURL: "not-a-url"},
				{ProductURL: "https://www.adidas.jp/products/HB9386/"},
			},
			limit:         10,
			expectedCount: 1,
		},
		{
			name: "respects product limit",
			candidates: []domain.ProductCandidate{
				{ProductURL: "https://www.adidas.jp/products/1/"},
				{ProductURL: "https://www.adidas.jp/products/2/"},
				{ProductURL: "https://www.adidas.jp/products/3/"},
			},
			limit:         2,
			expectedCount: 2,
		},
		{
			name:        "rejects zero limit",
			limit:       0,
			expectedErr: ErrInvalidLimit,
		},
		{
			name:        "rejects negative limit",
			limit:       -1,
			expectedErr: ErrInvalidLimit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &mockCandidateProvider{
				candidates: tt.candidates,
			}

			useCase := NewDiscoverProductsUseCase(provider)

			result, err := useCase.Execute(context.Background(), tt.limit)

			if tt.expectedErr == nil && provider.receivedLimit != tt.limit {
				t.Fatalf("expected provider limit %d, got %d", tt.limit, provider.receivedLimit)
			}
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
			}

			if len(result) != tt.expectedCount {
				t.Fatalf("expected %d products, got %d", tt.expectedCount, len(result))
			}
		})
	}
}

func TestDiscoverProductsProviderError(t *testing.T) {
	expectedErr := errors.New("listing request failed")

	provider := &mockCandidateProvider{
		err: expectedErr,
	}

	useCase := NewDiscoverProductsUseCase(provider)

	_, err := useCase.Execute(context.Background(), 10)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped provider error, got %v", err)
	}
}

func TestDiscoverProductsCanceledContext(t *testing.T) {
	provider := &mockCandidateProvider{
		candidates: []domain.ProductCandidate{
			{ProductURL: "https://www.adidas.jp/products/HB9386/"},
		},
	}

	useCase := NewDiscoverProductsUseCase(provider)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := useCase.Execute(ctx, 10)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
