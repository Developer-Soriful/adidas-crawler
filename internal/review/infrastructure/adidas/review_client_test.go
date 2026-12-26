package adidas

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/application"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func newTestHTTPClient(handler roundTripFunc) *http.Client {
	return &http.Client{
		Transport: handler,
	}
}

func jsonResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestNewReviewClientRejectsNilHTTPClient(t *testing.T) {
	_, err := NewReviewClient(nil)

	if !errors.Is(err, ErrNilHTTPClient) {
		t.Fatalf("expected ErrNilHTTPClient, got %v", err)
	}
}

func TestReviewClientRejectsExternalURL(t *testing.T) {
	client, err := NewReviewClient(newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		t.Fatal("HTTP request should not be made")
		return nil, nil
	}))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(context.Background(), "https://example.com/reviews")

	if !errors.Is(err, ErrInvalidReviewURL) {
		t.Fatalf("expected ErrInvalidReviewURL, got %v", err)
	}
}

func TestReviewClientRejectsHTTPURL(t *testing.T) {
	client, err := NewReviewClient(newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		t.Fatal("HTTP request should not be made")
		return nil, nil
	}))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(context.Background(), "http://www.adidas.jp/gw/prd/reviews/HB9386")

	if !errors.Is(err, ErrInvalidReviewURL) {
		t.Fatalf("expected ErrInvalidReviewURL, got %v", err)
	}
}

func TestReviewClientReturnsHTTPStatusError(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusForbidden, `{}`), nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(context.Background(), "/gw/prd/reviews/HB9386")

	if !errors.Is(err, ErrUnexpectedHTTPStatus) {
		t.Fatalf("expected ErrUnexpectedHTTPStatus, got %v", err)
	}
}

func TestReviewClientReturnsParseError(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `invalid-json`), nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(context.Background(), "/gw/prd/reviews/HB9386")

	if err == nil {
		t.Fatal("expected parse error")
	}
}

func TestReviewClientFetchesReviewPage(t *testing.T) {
	const responseBody = `{
		"_links": {
			"next": {
				"href": "/gw/prd/reviews/HB9386?limit=10&page=2"
			}
		},
		"_embedded": {
			"reviews": [
				{
					"review_id": "review-1",
					"username": "test-user",
					"creation_date": "2026-12-20T10:00:00+09:00",
					"rating": 5,
					"title": "Great product",
					"text": "Very comfortable",
					"recommendation": true,
					"verified_buyer": true,
					"ratings": []
				}
			],
			"totalPages": 68
		}
	}`

	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet {
			t.Fatalf("expected GET, got %s", request.Method)
		}

		if request.URL.Host != "www.adidas.jp" {
			t.Fatalf("unexpected request host: %s", request.URL.Host)
		}

		if request.URL.Path != "/gw/prd/reviews/HB9386" {
			t.Fatalf("unexpected request path: %s", request.URL.Path)
		}

		return jsonResponse(http.StatusOK, responseBody), nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	page, err := client.FetchReviewPage(
		context.Background(),
		"/gw/prd/reviews/HB9386",
	)
	if err != nil {
		t.Fatalf("FetchReviewPage() error = %v", err)
	}

	if len(page.Reviews) != 1 {
		t.Fatalf("expected 1 review, got %d", len(page.Reviews))
	}

	if page.Reviews[0].ReviewID != "review-1" {
		t.Errorf("unexpected review ID: %s", page.Reviews[0].ReviewID)
	}

	if page.TotalPages != 68 {
		t.Errorf("expected 68 total pages, got %d", page.TotalPages)
	}

	expectedNextURL := "https://www.adidas.jp/gw/prd/reviews/HB9386?limit=10&page=2"

	if page.NextURL != expectedNextURL {
		t.Errorf("expected next URL %q, got %q", expectedNextURL, page.NextURL)
	}
}

func TestReviewClientRejectsExternalNextURL(t *testing.T) {
	const responseBody = `{
		"_links": {
			"next": {
				"href": "https://example.com/steal"
			}
		},
		"_embedded": {
			"reviews": [],
			"totalPages": 1
		}
	}`

	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, responseBody), nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(context.Background(), "/gw/prd/reviews/HB9386")

	if !errors.Is(err, ErrInvalidReviewURL) {
		t.Fatalf("expected ErrInvalidReviewURL, got %v", err)
	}
}

func TestReviewClientSetsAcceptHeader(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		if got := request.Header.Get("Accept"); got != "application/json" {
			t.Errorf("expected Accept application/json, got %q", got)
		}

		return jsonResponse(http.StatusOK, `{
			"_embedded": {
				"reviews": [],
				"totalPages": 1
			}
		}`), nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(
		context.Background(),
		"/gw/prd/reviews/HB9386",
	)
	if err != nil {
		t.Fatalf("FetchReviewPage() error = %v", err)
	}
}

func TestReviewClientRejectsCancelledContext(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		t.Fatal("HTTP request should not be made")
		return nil, nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.FetchReviewPage(ctx, "/gw/prd/reviews/HB9386")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestReviewClientRejectsOversizedResponse(t *testing.T) {
	httpClient := newTestHTTPClient(func(request *http.Request) (*http.Response, error) {
		return jsonResponse(
			http.StatusOK,
			strings.Repeat("a", maxReviewResponse+1),
		), nil
	})

	client, err := NewReviewClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchReviewPage(
		context.Background(),
		"/gw/prd/reviews/HB9386",
	)

	if err == nil || !strings.Contains(err.Error(), "exceeds size limit") {
		t.Fatalf("expected response size limit error, got %v", err)
	}
}

func TestNewReviewClientRejectsInvalidBaseURL(t *testing.T) {
	testCases := []string{
		"",
		"ftp://www.adidas.jp",
		"https://",
		"https://user:password@www.adidas.jp",
		"https://www.adidas.jp?unexpected=value",
	}

	for _, baseURL := range testCases {
		t.Run(baseURL, func(t *testing.T) {
			_, err := newReviewClient(
				&http.Client{},
				baseURL,
			)

			if err == nil {
				t.Fatalf("expected invalid base URL error for %q", baseURL)
			}
		})
	}
}

var _ application.ReviewPageProvider = (*ReviewClient)(nil)
