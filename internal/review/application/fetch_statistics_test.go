package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

type mockStatisticsProvider struct {
	summary domain.ProductReviewSummary
	err     error
	calls   int
}

func (mock *mockStatisticsProvider) FetchReviewStatistics(
	ctx context.Context,
	url string,
) (domain.ProductReviewSummary, error) {
	mock.calls++

	if err := ctx.Err(); err != nil {
		return domain.ProductReviewSummary{}, err
	}

	if mock.err != nil {
		return domain.ProductReviewSummary{}, mock.err
	}

	return mock.summary, nil
}

func TestNewFetchStatisticsUseCaseRejectsNilProvider(t *testing.T) {
	_, err := NewFetchStatisticsUseCase(nil)

	if !errors.Is(err, ErrNilStatisticsProvider) {
		t.Fatalf("expected ErrNilStatisticsProvider, got %v", err)
	}
}

func TestFetchStatisticsRejectsEmptyURL(t *testing.T) {
	provider := &mockStatisticsProvider{}

	useCase, err := NewFetchStatisticsUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(context.Background(), "")

	if !errors.Is(err, ErrEmptyStatisticsURL) {
		t.Fatalf("expected ErrEmptyStatisticsURL, got %v", err)
	}

	if provider.calls != 0 {
		t.Errorf("expected no provider calls, got %d", provider.calls)
	}
}

func TestFetchStatisticsReturnsSummary(t *testing.T) {
	recommendedCount := 634

	expected := domain.ProductReviewSummary{
		ReviewCount:      676,
		RecommendedCount: &recommendedCount,
	}

	provider := &mockStatisticsProvider{
		summary: expected,
	}

	useCase, err := NewFetchStatisticsUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	actual, err := useCase.Execute(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if actual.ReviewCount != expected.ReviewCount {
		t.Errorf("expected review count %d, got %d",
			expected.ReviewCount, actual.ReviewCount)
	}

	if actual.RecommendedCount == nil || *actual.RecommendedCount != recommendedCount {
		t.Errorf("expected recommended count %d, got %v",
			recommendedCount, actual.RecommendedCount)
	}

	if provider.calls != 1 {
		t.Errorf("expected 1 provider call, got %d", provider.calls)
	}
}

func TestFetchStatisticsReturnsProviderError(t *testing.T) {
	expectedErr := errors.New("statistics API unavailable")

	provider := &mockStatisticsProvider{
		err: expectedErr,
	}

	useCase, err := NewFetchStatisticsUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected provider error, got %v", err)
	}
}

func TestFetchStatisticsRespectsContextCancellation(t *testing.T) {
	provider := &mockStatisticsProvider{}
	useCase, err := NewFetchStatisticsUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = useCase.Execute(
		ctx,
		"/gw/prd/reviews/HB9386/statistics/14245",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if provider.calls != 0 {
		t.Errorf("expected no provider calls, got %d", provider.calls)
	}
}
