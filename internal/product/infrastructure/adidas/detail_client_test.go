package adidas

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type detailRoundTripper func(*http.Request) (*http.Response, error)

func (fn detailRoundTripper) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return fn(req)
}

func newDetailTestResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestNewDetailClientRejectsNilHTTPClient(t *testing.T) {
	_, err := NewDetailClient(nil)

	if err == nil {
		t.Fatal("expected error for nil HTTP client")
	}
}

func TestExtractProductNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "valid product URL",
			input: "https://www.adidas.jp/products/HB9386/",
			want:  "HB9386",
		},
		{
			name:  "valid URL without trailing slash",
			input: "https://www.adidas.jp/products/HB9386",
			want:  "HB9386",
		},
		{
			name:    "external host",
			input:   "https://evil.example/products/HB9386/",
			wantErr: true,
		},
		{
			name:    "HTTP instead of HTTPS",
			input:   "http://www.adidas.jp/products/HB9386/",
			wantErr: true,
		},
		{
			name:    "query string",
			input:   "https://www.adidas.jp/products/HB9386/?x=1",
			wantErr: true,
		},
		{
			name:    "fragment",
			input:   "https://www.adidas.jp/products/HB9386/#details",
			wantErr: true,
		},
		{
			name:    "userinfo",
			input:   "https://evil@www.adidas.jp/products/HB9386/",
			wantErr: true,
		},
		{
			name:    "empty product number",
			input:   "https://www.adidas.jp/products/",
			wantErr: true,
		},
		{
			name:    "nested path",
			input:   "https://www.adidas.jp/products/HB9386/extra",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractProductNumber(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestDetailClientFetchesProduct(t *testing.T) {
	body := `{
		"product_id": "HB9386",
		"product_name": "Test Product",
		"product_url": "https://www.adidas.jp/products/HB9386/",
		"original_price": 9889,
		"display_currency": "JPY"
	}`

	httpClient := &http.Client{
		Transport: detailRoundTripper(func(req *http.Request) (*http.Response, error) {
			if req.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", req.Method)
			}

			expectedURL := "https://www.adidas.jp/gw/prd/details/HB9386/detail"
			if req.URL.String() != expectedURL {
				t.Errorf("expected URL %q, got %q", expectedURL, req.URL.String())
			}

			if req.Header.Get("Accept") != "application/json" {
				t.Error("expected application/json Accept header")
			}

			return newDetailTestResponse(http.StatusOK, body), nil
		}),
	}

	client, err := NewDetailClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	product, err := client.FetchProductDetail(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)
	if err != nil {
		t.Fatal(err)
	}

	if product.ProductNumber != "HB9386" {
		t.Fatalf("expected HB9386, got %q", product.ProductNumber)
	}

	if product.Name != "Test Product" {
		t.Fatalf("unexpected product name: %q", product.Name)
	}

	if product.Price == nil || product.Price.Amount != 9889 {
		t.Fatalf("unexpected product price: %+v", product.Price)
	}
}

func TestDetailClientRejectsInvalidProductURLBeforeRequest(t *testing.T) {
	httpClient := &http.Client{
		Transport: detailRoundTripper(func(*http.Request) (*http.Response, error) {
			t.Fatal("HTTP request should not be made")
			return nil, errors.New("unexpected request")
		}),
	}

	client, err := NewDetailClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchProductDetail(
		context.Background(),
		"https://evil.example/products/HB9386/",
	)

	if err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestDetailClientRejectsNonOKStatus(t *testing.T) {
	httpClient := &http.Client{
		Transport: detailRoundTripper(func(*http.Request) (*http.Response, error) {
			return newDetailTestResponse(http.StatusForbidden, "Forbidden"), nil
		}),
	}

	client, err := NewDetailClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchProductDetail(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)

	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("expected HTTP 403 error, got %v", err)
	}
}

func TestDetailClientRejectsMismatchedProduct(t *testing.T) {
	body := `{"product_id":"OTHER123","product_name":"Other Product"}`

	httpClient := &http.Client{
		Transport: detailRoundTripper(func(*http.Request) (*http.Response, error) {
			return newDetailTestResponse(http.StatusOK, body), nil
		}),
	}

	client, err := NewDetailClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FetchProductDetail(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)

	if err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatalf("expected product mismatch error, got %v", err)
	}
}

func TestDetailClientRespectsContextCancellation(t *testing.T) {
	httpClient := &http.Client{
		Transport: detailRoundTripper(func(req *http.Request) (*http.Response, error) {
			return nil, req.Context().Err()
		}),
	}

	client, err := NewDetailClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.FetchProductDetail(
		ctx,
		"https://www.adidas.jp/products/HB9386/",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
func TestDetailClientFetchesProductWithMetadata(t *testing.T) {
	body := `{
		"product_id": "HB9386",
		"product_name": "Test Product",
		"product_url": "https://www.adidas.jp/products/HB9386/",
		"original_price": 9889,
		"display_currency": "JPY",
		"_embedded": {
			"content": {
				"native": {
					"reviews": {
						"href": "/gw/prd/reviews/HB9386/statistics/14245"
					}
				}
			}
		}
	}`

	httpClient := &http.Client{
		Transport: detailRoundTripper(func(req *http.Request) (*http.Response, error) {
			expectedURL := "https://www.adidas.jp/gw/prd/details/HB9386/detail"
			if req.URL.String() != expectedURL {
				t.Errorf("expected URL %q, got %q", expectedURL, req.URL.String())
			}

			return newDetailTestResponse(http.StatusOK, body), nil
		}),
	}

	client, err := NewDetailClient(httpClient)
	if err != nil {
		t.Fatal(err)
	}

	result, err := client.FetchProductDetailWithMetadata(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.Product.ProductNumber != "HB9386" {
		t.Errorf("ProductNumber = %q, want HB9386", result.Product.ProductNumber)
	}

	if result.StatisticsURL != "https://www.adidas.jp/gw/prd/reviews/HB9386/statistics/14245" {
		t.Errorf("unexpected StatisticsURL: %q", result.StatisticsURL)
	}

	if result.FirstReviewsURL != "https://www.adidas.jp/gw/prd/reviews/HB9386" {
		t.Errorf("unexpected FirstReviewsURL: %q", result.FirstReviewsURL)
	}
}
