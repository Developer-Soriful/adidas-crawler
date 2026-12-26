package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

var (
	ErrNilStatisticsProvider = errors.New("review statistics provider is nil")
	ErrEmptyStatisticsURL    = errors.New("review statistics URL is empty")
)

type ReviewStatisticsProvider interface {
	FetchReviewStatistics(
		ctx context.Context,
		url string,
	) (domain.ProductReviewSummary, error)
}

type FetchStatisticsUseCase struct {
	provider ReviewStatisticsProvider
}

func NewFetchStatisticsUseCase(
	provider ReviewStatisticsProvider,
) (*FetchStatisticsUseCase, error) {
	if provider == nil {
		return nil, ErrNilStatisticsProvider
	}

	return &FetchStatisticsUseCase{
		provider: provider,
	}, nil
}

func (useCase *FetchStatisticsUseCase) Execute(
	ctx context.Context,
	url string,
) (domain.ProductReviewSummary, error) {
	if url == "" {
		return domain.ProductReviewSummary{}, ErrEmptyStatisticsURL
	}

	if err := ctx.Err(); err != nil {
		return domain.ProductReviewSummary{}, err
	}

	summary, err := useCase.provider.FetchReviewStatistics(ctx, url)
	if err != nil {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"fetch review statistics: %w", err,
		)
	}

	return summary, nil
}
