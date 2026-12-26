package adidas

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type stockRoundTripper func(*http.Request) (*http.Response, error)

func (fn stockRoundTripper) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return fn(req)
}

func newStockTestResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestNewStockClientRejectsNilHTTPClient(t *testing.T) {
	_, err := NewStockClient(nil)

	if err == nil {
		t.Fatal("expected error for nil HTTP client")
	}
}

func TestStockClientFetchesProductStock(t *testing.T) {
	fixture, err := io.ReadAll(
		io.NopCloser(strings.NewReader(
			`{"product_id":"HB9386","status":"OUT_OF_STOCK","stock":[{"sku":"HB9386_760","variation":"XS","status":"OUT_OF_STOCK","quantity":0}]}`,
		)),
	)
	if err != nil {
		t.Fatal(err)
	}

	httpClient := &http.Client{
		Transport: stockRoundTripper(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", req.Method)
			}

			expectedURL := "https://www.adidas.jp/gw/stc/inline/products/HB9386/stock"
			if req.URL.String() != expectedURL {
				t.Errorf("expected URL %q, got %q", expectedURL, req.URL.String())
			}

			if req.Header.Get("Accept") != "application/json" {
				t.Errorf("expected JSON Accept header")
			}

			return newStockTestResponse(http.StatusOK, string(fixture)), nil
		}),
	}

	client, err := NewStockClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	stock, err := client.FetchProductStock(context.Background(), " HB9386 ")
	if err != nil {
		t.Fatal(err)
	}

	if stock.ProductNumber != "HB9386" {
		t.Fatalf("expected HB9386, got %q", stock.ProductNumber)
	}

	if len(stock.Variants) != 1 || stock.Variants[0].Label != "XS" {
		t.Fatalf("unexpected variants: %+v", stock.Variants)
	}
}

func TestStockClientRejectsNonOKStatus(t *testing.T) {
	httpClient := &http.Client{
		Transport: stockRoundTripper(func(*http.Request) (*http.Response, error) {
			return newStockTestResponse(http.StatusForbidden, "Forbidden"), nil
		}),
	}

	client, err := NewStockClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchProductStock(context.Background(), "HB9386")
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("expected HTTP 403 error, got %v", err)
	}
}

func TestStockClientRejectsMismatchedProduct(t *testing.T) {
	body := `{"product_id":"OTHER123","status":"IN_STOCK","stock":[]}`

	httpClient := &http.Client{
		Transport: stockRoundTripper(func(*http.Request) (*http.Response, error) {
			return newStockTestResponse(http.StatusOK, body), nil
		}),
	}

	client, err := NewStockClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchProductStock(context.Background(), "HB9386")

	if err == nil || !strings.Contains(err.Error(), "product mismatch") {
		t.Fatalf("expected product mismatch error, got %v", err)
	}
}

func TestStockClientRejectsEmptyProductNumber(t *testing.T) {
	httpClient := &http.Client{
		Transport: stockRoundTripper(func(*http.Request) (*http.Response, error) {
			t.Fatal("HTTP request should not be made")
			return nil, errors.New("unexpected request")
		}),
	}

	client, err := NewStockClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchProductStock(context.Background(), "  ")
	if err == nil {
		t.Fatal("expected empty product number error")
	}
}

func TestStockClientRespectsContextCancellation(t *testing.T) {
	httpClient := &http.Client{
		Transport: stockRoundTripper(func(req *http.Request) (*http.Response, error) {
			if req.Context().Err() != context.Canceled {
				t.Errorf("expected canceled request context, got %v", req.Context().Err())
			}
			return nil, req.Context().Err()
		}),
	}

	client, err := NewStockClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.FetchProductStock(ctx, "HB9386")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
