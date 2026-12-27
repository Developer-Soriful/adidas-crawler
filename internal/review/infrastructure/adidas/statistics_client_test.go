package adidas

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

func TestNewStatisticsClientRejectsNilHTTPClient(t *testing.T) {
	_, err := NewStatisticsClient(nil)

	if !errors.Is(err, ErrNilHTTPClient) {
		t.Fatalf("expected ErrNilHTTPClient, got %v", err)
	}
}

func TestStatisticsClientRejectsExternalURL(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		t.Fatal("HTTP request should not be made")
		return nil, nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewStatistics(
		context.Background(),
		"https://example.com/statistics",
	)

	if !errors.Is(err, ErrInvalidReviewURL) {
		t.Fatalf("expected ErrInvalidReviewURL, got %v", err)
	}
}

func TestStatisticsClientReturnsHTTPStatusError(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusForbidden, `{}`), nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewStatistics(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)

	if !errors.Is(err, ErrUnexpectedHTTPStatus) {
		t.Fatalf("expected ErrUnexpectedHTTPStatus, got %v", err)
	}
}

func TestStatisticsClientReturnsParseError(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `invalid-json`), nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewStatistics(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)

	if err == nil {
		t.Fatal("expected parse error")
	}
}

func TestStatisticsClientFetchesStatistics(t *testing.T) {
	const responseBody = `{
		"average_overall_rating": 4.6,
		"total_review_count": 676,
		"recommended_count": 634,
		"not_recommended_count": 42,
		"overall_rating_range": 5,
		"ratings_averages": [
			{
				"id": "Fit",
				"label": "Fit",
				"value_range": 5,
				"average_rating": 3.1
			}
		]
	}`

	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", request.Method)
		}

		if request.URL.Host != "www.adidas.jp" {
			t.Fatalf("unexpected host: %s", request.URL.Host)
		}

		return jsonResponse(http.StatusOK, responseBody), nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	summary, err := client.FetchReviewStatistics(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)
	if err != nil {
		t.Fatalf("FetchReviewStatistics() error = %v", err)
	}

	if summary.OverallRating == nil || summary.OverallRating.Value != 4.6 {
		t.Errorf("unexpected overall rating: %+v", summary.OverallRating)
	}

	if summary.ReviewCount != 676 {
		t.Errorf("expected 676 reviews, got %d", summary.ReviewCount)
	}

	if summary.RecommendedCount == nil || *summary.RecommendedCount != 634 {
		t.Errorf("expected 634 recommendations, got %v", summary.RecommendedCount)
	}

	if summary.NotRecommendedCount == nil || *summary.NotRecommendedCount != 42 {
		t.Errorf("expected 42 not recommended, got %v", summary.NotRecommendedCount)
	}

	if summary.RecommendedRate == nil || *summary.RecommendedRate < 93.78 || *summary.RecommendedRate > 93.79 {
		t.Errorf("unexpected recommendation rate: %v", summary.RecommendedRate)
	}

	if len(summary.Dimensions) != 1 {
		t.Fatalf("expected 1 rating dimension, got %d", len(summary.Dimensions))
	}

	if summary.Dimensions[0].ID != "Fit" ||
		summary.Dimensions[0].Rating.Value != 3.1 {
		t.Errorf("unexpected Fit dimension: %+v", summary.Dimensions[0])
	}
}

func TestStatisticsClientSetsAcceptHeader(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		if got := request.Header.Get("Accept"); got != "application/json" {
			t.Errorf("expected Accept application/json, got %q", got)
		}

		return jsonResponse(http.StatusOK, `{
			"average_overall_rating": 4.6,
			"total_review_count": 10,
			"recommended_count": 8,
			"not_recommended_count": 2,
			"overall_rating_range": 5,
			"ratings_averages": []
		}`), nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewStatistics(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)
	if err != nil {
		t.Fatalf("FetchReviewStatistics() error = %v", err)
	}
}

func TestStatisticsClientRejectsCancelledContext(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		t.Fatal("HTTP request should not be made")
		return nil, nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.FetchReviewStatistics(
		ctx,
		"/gw/prd/reviews/HB9386/statistics/14245",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestStatisticsClientRejectsOversizedResponse(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(
			http.StatusOK,
			strings.Repeat("a", maxStatisticsResponse+1),
		), nil
	})

	client, err := NewStatisticsClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewStatistics(
		context.Background(),
		"/gw/prd/reviews/HB9386/statistics/14245",
	)

	if err == nil || !strings.Contains(err.Error(), "exceeds size limit") {
		t.Fatalf("expected response size limit error, got %v", err)
	}
}

func TestNewStatisticsClientRejectsInvalidBaseURL(t *testing.T) {
	testCases := []string{
		"",
		"ftp://www.adidas.jp",
		"https://",
		"https://user:password@www.adidas.jp",
		"https://www.adidas.jp?unexpected=value",
	}

	for _, baseURL := range testCases {
		t.Run(baseURL, func(t *testing.T) {
			_, err := newStatisticsClient(
				&http.Client{},
				baseURL,
			)

			if err == nil {
				t.Fatalf("expected invalid base URL error for %q", baseURL)
			}
		})
	}
}

var _ interface {
	FetchReviewStatistics(context.Context, string) (domain.ProductReviewSummary, error)
} = (*StatisticsClient)(nil)
