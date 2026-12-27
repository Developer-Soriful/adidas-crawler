package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	bootstrapapp "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/application"
	bootstrapinfra "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/infrastructure"
)

func TestPrintFailuresFixtureSummary(t *testing.T) {
	failures := []bootstrapapp.ProductFailure{
		{ProductNumber: "A", Stage: "reviews", Err: errors.New("review error")},
		{ProductNumber: "B", Stage: "product_detail", Err: errors.New("detail error")},
		{ProductNumber: "C", Stage: "product_detail", Err: errors.New("detail error")},
		{ProductNumber: "D", Stage: "stock", Err: errors.New("stock error")},
	}

	var output bytes.Buffer

	printFailures(&output, "fixture", failures)

	got := output.String()
	want := strings.Join([]string{
		"",
		"Failure summary:",
		"- product_detail: 2",
		"- reviews: 1",
		"- stock: 1",
		"",
	}, "\n")

	if got != want {
		t.Fatalf("output mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}

	if strings.Contains(got, "detail error") {
		t.Fatal("fixture summary should not print individual error details")
	}
}

func TestPrintFailuresLiveDetails(t *testing.T) {
	failures := []bootstrapapp.ProductFailure{
		{
			ProductNumber: "ABC123",
			Stage:         "stock",
			Err:           errors.New("stock unavailable"),
		},
	}

	var output bytes.Buffer

	printFailures(&output, "live", failures)

	got := output.String()

	if !strings.Contains(got, "Failure details:") {
		t.Fatal("expected failure details heading")
	}

	if !strings.Contains(got, "ABC123") {
		t.Fatal("expected product number in output")
	}

	if !strings.Contains(got, "stock unavailable") {
		t.Fatal("expected error message in output")
	}
}

func TestPrintFailuresWithNoFailures(t *testing.T) {
	var output bytes.Buffer

	printFailures(&output, "fixture", nil)

	if output.Len() != 0 {
		t.Fatalf("expected empty output, got %q", output.String())
	}
}

func TestRunPropagatesListingURLToLiveContainer(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "default listing URL",
			args: []string{"-mode", "live"},
			want: "https://shop.adidas.jp/men/",
		},
		{
			name: "configured listing URL",
			args: []string{
				"-mode", "live",
				"-listing-url", "https://www.adidas.jp/men/",
			},
			want: "https://www.adidas.jp/men/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := newLiveContainer
			t.Cleanup(func() {
				newLiveContainer = original
			})

			var gotURL string
			gotMaxReviewPages := 0

			newLiveContainer = func(
				maxReviewPages int,
				listingURLs ...string,
			) (*bootstrapinfra.Container, error) {
				gotMaxReviewPages = maxReviewPages

				if len(listingURLs) == 1 {
					gotURL = listingURLs[0]
				}

				return nil, errors.New("stop before execution")
			}

			var stdout, stderr bytes.Buffer

			err := run(
				context.Background(),
				tt.args,
				&stdout,
				&stderr,
			)
			if err == nil {
				t.Fatal("expected stubbed container creation error")
			}

			if gotURL != tt.want {
				t.Fatalf("listing URL = %q, want %q", gotURL, tt.want)
			}

			if gotMaxReviewPages != 1 {
				t.Fatalf("max review pages = %d, want 1", gotMaxReviewPages)
			}
		})
	}
}
