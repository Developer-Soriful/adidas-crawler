package adidas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/application"
)

const (
	adidasBaseURL     = "https://www.adidas.jp"
	maxReviewResponse = 5 << 20 // 5 MB
)

var (
	ErrNilHTTPClient        = errors.New("HTTP client is nil")
	ErrInvalidReviewURL     = errors.New("invalid Adidas review URL")
	ErrUnexpectedHTTPStatus = errors.New("unexpected HTTP status")
)

type ReviewClient struct {
	httpClient *http.Client
	baseURL    *url.URL
}

func NewReviewClient(client *http.Client) (*ReviewClient, error) {
	return newReviewClient(client, adidasBaseURL)
}

func newReviewClient(
	client *http.Client,
	rawBaseURL string,
) (*ReviewClient, error) {
	if client == nil {
		return nil, ErrNilHTTPClient
	}

	baseURL, err := url.Parse(strings.TrimSpace(rawBaseURL))
	if err != nil {
		return nil, fmt.Errorf("parse review base URL: %w", err)
	}

	if (baseURL.Scheme != "https" && baseURL.Scheme != "http") ||
		baseURL.Host == "" ||
		baseURL.User != nil ||
		baseURL.Fragment != "" ||
		baseURL.RawQuery != "" {
		return nil, errors.New("invalid review base URL")
	}

	return &ReviewClient{
		httpClient: client,
		baseURL:    baseURL,
	}, nil
}

func (client *ReviewClient) FetchReviewPage(
	ctx context.Context,
	rawURL string,
) (application.ReviewPage, error) {
	if err := ctx.Err(); err != nil {
		return application.ReviewPage{}, err
	}

	requestURL, err := client.resolveURL(rawURL)
	if err != nil {
		return application.ReviewPage{}, err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		requestURL.String(),
		nil,
	)
	if err != nil {
		return application.ReviewPage{}, fmt.Errorf(
			"create review request: %w",
			err,
		)
	}

	request.Header.Set("Accept", "application/json")

	response, err := client.httpClient.Do(request)
	if err != nil {
		return application.ReviewPage{}, fmt.Errorf(
			"request review page: %w",
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return application.ReviewPage{}, fmt.Errorf(
			"%w: %d",
			ErrUnexpectedHTTPStatus,
			response.StatusCode,
		)
	}

	body, err := io.ReadAll(
		io.LimitReader(response.Body, maxReviewResponse+1),
	)
	if err != nil {
		return application.ReviewPage{}, fmt.Errorf(
			"read review response: %w",
			err,
		)
	}

	if len(body) > maxReviewResponse {
		return application.ReviewPage{}, errors.New(
			"review response exceeds size limit",
		)
	}

	parsedPage, err := ParseReviews(body)
	if err != nil {
		return application.ReviewPage{}, fmt.Errorf(
			"parse review response: %w",
			err,
		)
	}

	nextURL := ""
	if strings.TrimSpace(parsedPage.NextURL) != "" {
		resolvedNextURL, err := client.resolveURL(parsedPage.NextURL)
		if err != nil {
			return application.ReviewPage{}, fmt.Errorf(
				"resolve next review URL: %w",
				err,
			)
		}

		nextURL = resolvedNextURL.String()
	}

	return application.ReviewPage{
		Reviews:    parsedPage.Reviews,
		TotalPages: parsedPage.TotalPages,
		NextURL:    nextURL,
	}, nil
}

func (client *ReviewClient) resolveURL(
	rawURL string,
) (*url.URL, error) {
	parsedURL, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf(
			"%w: %v",
			ErrInvalidReviewURL,
			err,
		)
	}

	resolvedURL := client.baseURL.ResolveReference(parsedURL)

	if resolvedURL.Scheme != client.baseURL.Scheme ||
		!strings.EqualFold(resolvedURL.Host, client.baseURL.Host) ||
		resolvedURL.User != nil ||
		resolvedURL.Fragment != "" {
		return nil, ErrInvalidReviewURL
	}

	return resolvedURL, nil
}
