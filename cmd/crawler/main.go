package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	bootstrapapp "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/application"
	bootstrapinfra "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/infrastructure"
)

var newLiveContainer = bootstrapinfra.NewContainer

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

	mode := flags.String(
		"mode",
		"live",
		"Execution mode: live or fixture",
	)

	listingURL := flags.String(
		"listing-url",
		"https://shop.adidas.jp/men/",
		"Listing page URL to start product discovery (live mode only)",
	)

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

	fixtureDir := flags.String(
		"fixture-dir",
		"testdata",
		"Directory containing fixture files (fixture mode only)",
	)

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf(
			"unexpected positional arguments: %v",
			flags.Args(),
		)
	}

	selectedMode := strings.ToLower(strings.TrimSpace(*mode))

	if selectedMode != "live" && selectedMode != "fixture" {
		return fmt.Errorf(
			"invalid mode %q: expected live or fixture",
			*mode,
		)
	}

	if *limit <= 0 {
		return fmt.Errorf("limit must be greater than zero")
	}

	if *maxReviewPages <= 0 {
		return fmt.Errorf("max-review-pages must be greater than zero")
	}

	if strings.TrimSpace(*outputPath) == "" {
		return fmt.Errorf("output path is required")
	}

	var (
		container *bootstrapinfra.Container
		err       error
	)

	switch selectedMode {
	case "live":
		container, err = newLiveContainer(*maxReviewPages, *listingURL)

	case "fixture":
		container, err = bootstrapinfra.NewFixtureContainer(
			*maxReviewPages,
			*fixtureDir,
		)
	}

	if err != nil {
		return fmt.Errorf(
			"initialize %s crawler: %w",
			selectedMode,
			err,
		)
	}

	fmt.Fprintln(stdout, "Starting Adidas Japan crawler...")
	fmt.Fprintf(stdout, "Mode: %s\n", selectedMode)
	fmt.Fprintf(stdout, "Product limit: %d\n", *limit)
	fmt.Fprintf(
		stdout,
		"Review page limit per product: %d\n",
		*maxReviewPages,
	)

	if selectedMode == "live" {
		fmt.Fprintf(stdout, "Listing URL: %s\n", *listingURL)
	}

	if selectedMode == "fixture" {
		fmt.Fprintf(stdout, "Fixture directory: %s\n", *fixtureDir)
	}

	fmt.Fprintf(stdout, "Output: %s\n\n", *outputPath)

	startedAt := time.Now()

	report, err := container.CrawlProducts.Execute(
		ctx,
		*limit,
		*outputPath,
	)

	duration := time.Since(startedAt)

	if err != nil {
		return fmt.Errorf(
			"%s execution failed after %s: %w",
			selectedMode,
			duration.Round(time.Second),
			err,
		)
	}

	fmt.Fprintf(
		stdout,
		"\nExecution completed in %s\n",
		duration.Round(time.Second),
	)
	fmt.Fprintf(
		stdout,
		"Products discovered: %d\n",
		report.DiscoveredCount,
	)
	fmt.Fprintf(
		stdout,
		"Products exported:   %d\n",
		report.ExportedCount,
	)
	fmt.Fprintf(
		stdout,
		"Product failures:    %d\n",
		len(report.Failures),
	)

	printFailures(stdout, selectedMode, report.Failures)

	fmt.Fprintf(stdout, "\nExcel workbook: %s\n", *outputPath)

	return nil
}

func printFailures(
	stdout io.Writer,
	mode string,
	failures []bootstrapapp.ProductFailure,
) {
	if len(failures) == 0 {
		return
	}

	if mode == "fixture" {
		failureCounts := make(map[string]int)

		for _, failure := range failures {
			failureCounts[failure.Stage]++
		}

		stages := make([]string, 0, len(failureCounts))

		for stage := range failureCounts {
			stages = append(stages, stage)
		}

		sort.Strings(stages)

		fmt.Fprintln(stdout, "\nFailure summary:")

		for _, stage := range stages {
			fmt.Fprintf(
				stdout,
				"- %s: %d\n",
				stage,
				failureCounts[stage],
			)
		}

		return
	}

	fmt.Fprintln(stdout, "\nFailure details:")

	for _, failure := range failures {
		fmt.Fprintf(
			stdout,
			"- Product: %s | Stage: %s | Error: %v\n",
			failure.ProductNumber,
			failure.Stage,
			failure.Err,
		)
	}
}
