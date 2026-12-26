package adidas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const maxListingResponseSize = 10 << 20 // 10 MB

type ListingClient struct {
	httpClient *http.Client
}

func NewListingClient(client *http.Client) (*ListingClient, error) {
	if client == nil {
		return nil, errors.New("HTTP client is required")
	}

	return &ListingClient{
		httpClient: client,
	}, nil
}

func (c *ListingClient) FetchListingPage(
	ctx context.Context,
	pageURL string,
) (*ListingPage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	validatedURL, err := validateListingURL(pageURL)
	if err != nil {
		return nil, err
	}

	return c.fetchValidatedListingPage(ctx, validatedURL)
}

// fetchValidatedListingPage performs the HTTP request after URL validation.
// It is unexported so tests can exercise the HTTP behavior using httptest.
func (c *ListingClient) fetchValidatedListingPage(
	ctx context.Context,
	pageURL string,
) (*ListingPage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		pageURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create listing request: %w", err)
	}

	req.Header.Set("Accept", "text/html")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch listing page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("listing request returned HTTP %d", resp.StatusCode)
	}

	if !strings.Contains(
		strings.ToLower(resp.Header.Get("Content-Type")),
		"text/html",
	) {
		return nil, errors.New("listing response is not HTML")
	}

	body, err := io.ReadAll(
		io.LimitReader(resp.Body, maxListingResponseSize+1),
	)
	if err != nil {
		return nil, fmt.Errorf("read listing response: %w", err)
	}

	if len(body) > maxListingResponseSize {
		return nil, errors.New("listing response exceeds size limit")
	}

	page, err := ParseListingPage(
		strings.NewReader(string(body)),
		defaultBaseURL,
	)
	if err != nil {
		return nil, fmt.Errorf("parse listing page: %w", err)
	}

	return page, nil
}

func validateListingURL(rawURL string) (string, error) {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return "", errors.New("invalid listing URL")
	}

	if parsed.Scheme != "https" ||
		parsed.Host != "www.adidas.jp" ||
		parsed.User != nil ||
		parsed.Fragment != "" {
		return "", errors.New("listing URL must belong to Adidas Japan")
	}

	allowedPaths := map[string]bool{
		"/men":       true,
		"/men/":      true,
		"/メンズ-スニーカー": true,
	}

	if !allowedPaths[parsed.Path] {
		return "", errors.New("URL is not an approved Adidas men's listing page")
	}

	query := parsed.Query()

	for key, values := range query {
		if key != "start" || len(values) != 1 {
			return "", errors.New("unsupported listing query parameter")
		}

		start, err := strconv.Atoi(values[0])
		if err != nil || start < 0 || start%48 != 0 {
			return "", errors.New("invalid listing pagination offset")
		}
	}

	return parsed.String(), nil
}
