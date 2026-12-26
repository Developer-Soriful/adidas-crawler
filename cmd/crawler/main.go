package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	bootstrapinfra "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/infrastructure"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "Crawler failed: %v\n", err)
		os.Exit(1)
	}
}

func run(
	ctx context.Context,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) error {
	flags := flag.NewFlagSet("adidas-crawler", flag.ContinueOnError)
	flags.SetOutput(stderr)

	limit := flags.Int(
		"limit",
		250,
		"Maximum number of products to discover",
	)

	outputPath := flags.String(
		"output",
		"output/adidas_products.xlsx",
		"Path of the generated Excel workbook",
	)

	maxReviewPages := flags.Int(
		"max-review-pages",
		1,
		"Maximum number of review pages to fetch per product",
	)

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}

	if *limit <= 0 {
		return fmt.Errorf("limit must be greater than zero")
	}

	if *maxReviewPages <= 0 {
		return fmt.Errorf("max-review-pages must be greater than zero")
	}

	if *outputPath == "" {
		return fmt.Errorf("output path is required")
	}

	container, err := bootstrapinfra.NewContainer(*maxReviewPages)
	if err != nil {
		return fmt.Errorf("initialize crawler: %w", err)
	}

	fmt.Fprintf(stdout, "Starting Adidas Japan crawler...\n")
	fmt.Fprintf(stdout, "Product limit: %d\n", *limit)
	fmt.Fprintf(stdout, "Review page limit per product: %d\n", *maxReviewPages)
	fmt.Fprintf(stdout, "Output: %s\n\n", *outputPath)

	startedAt := time.Now()

	report, err := container.CrawlProducts.Execute(
		ctx,
		*limit,
		*outputPath,
	)

	duration := time.Since(startedAt)

	if err != nil {
		return fmt.Errorf("crawl execution failed after %s: %w", duration.Round(time.Second), err)
	}

	fmt.Fprintf(stdout, "\nCrawl completed in %s\n", duration.Round(time.Second))
	fmt.Fprintf(stdout, "Products discovered: %d\n", report.DiscoveredCount)
	fmt.Fprintf(stdout, "Products exported:   %d\n", report.ExportedCount)
	fmt.Fprintf(stdout, "Product failures:    %d\n", len(report.Failures))

	if len(report.Failures) > 0 {
		fmt.Fprintln(stdout, "\nFailure details:")

		for _, failure := range report.Failures {
			fmt.Fprintf(
				stdout,
				"- Product: %s | Stage: %s | Error: %v\n",
				failure.ProductNumber,
				failure.Stage,
				failure.Err,
			)
		}
	}

	fmt.Fprintf(stdout, "\nExcel workbook: %s\n", *outputPath)

	return nil
}
