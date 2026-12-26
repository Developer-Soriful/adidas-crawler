package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyProductNumber = errors.New("product number is empty")
	ErrNilReviewsUseCase  = errors.New("reviews use case is nil")
	ErrNilStatsUseCase    = errors.New("statistics use case is nil")
)

type FetchProductReviewsUseCase struct {
	reviewsUseCase    *FetchReviewsUseCase
	statisticsUseCase *FetchStatisticsUseCase
}

func NewFetchProductReviewsUseCase(
	reviewsUseCase *FetchReviewsUseCase,
	statisticsUseCase *FetchStatisticsUseCase,
) (*FetchProductReviewsUseCase, error) {
	if reviewsUseCase == nil {
		return nil, ErrNilReviewsUseCase
	}

	if statisticsUseCase == nil {
		return nil, ErrNilStatsUseCase
	}

	return &FetchProductReviewsUseCase{
		reviewsUseCase:    reviewsUseCase,
		statisticsUseCase: statisticsUseCase,
	}, nil
}

func (useCase *FetchProductReviewsUseCase) Execute(
	ctx context.Context,
	productNumber string,
	statisticsURL string,
	firstReviewsURL string,
) (ReviewResult, error) {
	productNumber = strings.TrimSpace(productNumber)

	if productNumber == "" {
		return ReviewResult{}, ErrEmptyProductNumber
	}

	if err := ctx.Err(); err != nil {
		return ReviewResult{}, err
	}

	summary, err := useCase.statisticsUseCase.Execute(ctx, statisticsURL)
	if err != nil {
		return ReviewResult{}, fmt.Errorf("fetch product review summary: %w", err)
	}

	reviews, err := useCase.reviewsUseCase.Execute(ctx, firstReviewsURL)
	if err != nil {
		return ReviewResult{}, fmt.Errorf("fetch product individual reviews: %w", err)
	}

	return ReviewResult{
		ProductNumber: productNumber,
		Summary:       summary,
		Reviews:       reviews,
	}, nil
}
