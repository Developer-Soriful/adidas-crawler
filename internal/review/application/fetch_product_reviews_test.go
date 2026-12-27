package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

type fixedReviewPageProvider struct {
	page ReviewPage
	err  error
}

func (p *fixedReviewPageProvider) FetchReviewPage(
	ctx context.Context,
	url string,
) (ReviewPage, error) {
	if err := ctx.Err(); err != nil {
		return ReviewPage{}, err
	}
	if p.err != nil {
		return ReviewPage{}, p.err
	}
	return p.page, nil
}

type fixedStatisticsProvider struct {
	summary domain.ProductReviewSummary
	err     error
}

func (p *fixedStatisticsProvider) FetchReviewStatistics(
	ctx context.Context,
	url string,
) (domain.ProductReviewSummary, error) {
	if err := ctx.Err(); err != nil {
		return domain.ProductReviewSummary{}, err
	}
	if p.err != nil {
		return domain.ProductReviewSummary{}, p.err
	}
	return p.summary, nil
}

func newTestProductReviewsUseCase(
	t *testing.T,
	reviewErr error,
	statisticsErr error,
) *FetchProductReviewsUseCase {
	t.Helper()

	reviewProvider := &fixedReviewPageProvider{
		page: ReviewPage{
			Reviews: []domain.ProductReview{
				{ReviewID: "review-1", ReviewerID: "user-1"},
			},
		},
		err: reviewErr,
	}

	reviewsUseCase, err := NewFetchReviewsUseCase(reviewProvider, 3)
	if err != nil {
		t.Fatal(err)
	}

	recommendedCount := 634

	statisticsProvider := &fixedStatisticsProvider{
		summary: domain.ProductReviewSummary{
			ReviewCount:      676,
			RecommendedCount: &recommendedCount,
		},
		err: statisticsErr,
	}

	statisticsUseCase, err := NewFetchStatisticsUseCase(statisticsProvider)
	if err != nil {
		t.Fatal(err)
	}

	useCase, err := NewFetchProductReviewsUseCase(
		reviewsUseCase,
		statisticsUseCase,
	)
	if err != nil {
		t.Fatal(err)
	}

	return useCase
}

func TestNewFetchProductReviewsUseCaseValidation(t *testing.T) {
	statisticsUseCase, err := NewFetchStatisticsUseCase(
		&fixedStatisticsProvider{},
	)
	if err != nil {
		t.Fatal(err)
	}

	reviewsUseCase, err := NewFetchReviewsUseCase(
		&fixedReviewPageProvider{},
		1,
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewFetchProductReviewsUseCase(nil, statisticsUseCase)
	if !errors.Is(err, ErrNilReviewsUseCase) {
		t.Errorf("expected ErrNilReviewsUseCase, got %v", err)
	}

	_, err = NewFetchProductReviewsUseCase(reviewsUseCase, nil)
	if !errors.Is(err, ErrNilStatsUseCase) {
		t.Errorf("expected ErrNilStatsUseCase, got %v", err)
	}
}

func TestFetchProductReviewsReturnsCombinedResult(t *testing.T) {
	useCase := newTestProductReviewsUseCase(t, nil, nil)

	result, err := useCase.Execute(
		context.Background(),
		"HB9386",
		"/gw/prd/reviews/HB9386/statistics/14245",
		"/gw/prd/reviews/HB9386",
	)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if result.ProductNumber != "HB9386" {
		t.Errorf("unexpected product number: %s", result.ProductNumber)
	}

	if result.Summary.ReviewCount != 676 {
		t.Errorf("unexpected review count: %d", result.Summary.ReviewCount)
	}

	if len(result.Reviews) != 1 || result.Reviews[0].ReviewID != "review-1" {
		t.Errorf("unexpected reviews: %+v", result.Reviews)
	}
}

func TestFetchProductReviewsRejectsEmptyProductNumber(t *testing.T) {
	useCase := newTestProductReviewsUseCase(t, nil, nil)

	_, err := useCase.Execute(
		context.Background(),
		"  ",
		"/statistics",
		"/reviews",
	)

	if !errors.Is(err, ErrEmptyProductNumber) {
		t.Fatalf("expected ErrEmptyProductNumber, got %v", err)
	}
}

func TestFetchProductReviewsReturnsStatisticsError(t *testing.T) {
	expectedErr := errors.New("statistics unavailable")
	useCase := newTestProductReviewsUseCase(t, nil, expectedErr)

	_, err := useCase.Execute(
		context.Background(),
		"HB9386",
		"/statistics",
		"/reviews",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected statistics error, got %v", err)
	}
}

func TestFetchProductReviewsReturnsReviewsError(t *testing.T) {
	expectedErr := errors.New("reviews unavailable")
	useCase := newTestProductReviewsUseCase(t, expectedErr, nil)

	_, err := useCase.Execute(
		context.Background(),
		"HB9386",
		"/statistics",
		"/reviews",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected reviews error, got %v", err)
	}
}

func TestFetchProductReviewsRespectsContextCancellation(t *testing.T) {
	useCase := newTestProductReviewsUseCase(t, nil, nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := useCase.Execute(
		ctx,
		"HB9386",
		"/statistics",
		"/reviews",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
