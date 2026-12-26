package adidas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

const maxStatisticsResponse = 1 << 20 // 1 MB

type StatisticsClient struct {
	httpClient *http.Client
	baseURL    *url.URL
}

func NewStatisticsClient(client *http.Client) (*StatisticsClient, error) {
	return newStatisticsClient(client, adidasBaseURL)
}

func newStatisticsClient(
	client *http.Client,
	rawBaseURL string,
) (*StatisticsClient, error) {
	if client == nil {
		return nil, ErrNilHTTPClient
	}

	baseURL, err := url.Parse(strings.TrimSpace(rawBaseURL))
	if err != nil {
		return nil, fmt.Errorf("parse statistics base URL: %w", err)
	}

	if (baseURL.Scheme != "https" && baseURL.Scheme != "http") ||
		baseURL.Host == "" ||
		baseURL.User != nil ||
		baseURL.Fragment != "" ||
		baseURL.RawQuery != "" {
		return nil, errors.New("invalid statistics base URL")
	}

	return &StatisticsClient{
		httpClient: client,
		baseURL:    baseURL,
	}, nil
}

func (client *StatisticsClient) FetchReviewStatistics(
	ctx context.Context,
	rawURL string,
) (domain.ProductReviewSummary, error) {
	if err := ctx.Err(); err != nil {
		return domain.ProductReviewSummary{}, err
	}

	requestURL, err := client.resolveURL(rawURL)
	if err != nil {
		return domain.ProductReviewSummary{}, err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		requestURL.String(),
		nil,
	)
	if err != nil {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"create statistics request: %w",
			err,
		)
	}

	request.Header.Set("Accept", "application/json")

	response, err := client.httpClient.Do(request)
	if err != nil {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"request review statistics: %w",
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"%w: %d",
			ErrUnexpectedHTTPStatus,
			response.StatusCode,
		)
	}

	body, err := io.ReadAll(
		io.LimitReader(response.Body, maxStatisticsResponse+1),
	)
	if err != nil {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"read statistics response: %w",
			err,
		)
	}

	if len(body) > maxStatisticsResponse {
		return domain.ProductReviewSummary{}, errors.New(
			"statistics response exceeds size limit",
		)
	}

	summary, err := ParseReviewStatistics(body)
	if err != nil {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"parse review statistics: %w",
			err,
		)
	}

	return summary, nil
}

func (client *StatisticsClient) resolveURL(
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
