# Adidas Japan Product & Review Crawler

A Go-based command-line application that discovers Adidas Japan products, collects available product, pricing, size, stock, and review information, and exports the results to an Excel workbook.

The application supports two execution modes:

- **Live mode:** Sends HTTP requests to Adidas Japan endpoints to discover and collect product information.
- **Fixture mode:** Uses locally captured HTML and JSON files to run the crawling, processing, and Excel export pipeline without making HTTP requests.

Fixture mode is intended for deterministic development and testing. It must not be interpreted as a successful live crawl.

## Features

- Discovers unique product candidates from Adidas Japan listing pages.
- Extracts available listing information, including product numbers, names, URLs, images, prices, and aggregate ratings.
- Fetches product details when the corresponding endpoint or fixture is available.
- Retrieves product size and stock availability when available.
- Collects review statistics and individual customer reviews when available.
- Preserves valid listing information when product-detail retrieval fails.
- Exports collected information into a structured Excel workbook.
- Records processing failures by product and pipeline stage.
- Supports context-aware HTTP requests and configurable request limits.

## Architecture

The project follows a modular monolith architecture with separation between domain, application, and infrastructure responsibilities.

```text
cmd/
  crawler/
    main.go

internal/
  bootstrap/
    application/
    infrastructure/

  discovery/
    application/
    domain/
    infrastructure/

  product/
    application/
    domain/
    infrastructure/

  review/
    application/
    domain/
    infrastructure/

  size/
    application/
    domain/
    infrastructure/

  export/
    application/
    infrastructure/

  platform/
    httpclient/

testdata/
output/
```

### Main workflow

1. Discover product candidates from listing pages.
2. Fetch product details where available.
3. Fetch size and stock information where available.
4. Fetch review statistics and individual reviews where available.
5. Preserve listing-level data when enrichment fails.
6. Aggregate the collected information.
7. Export the results into an Excel workbook.

The bootstrap infrastructure package acts as the composition root and wires the application dependencies.

## Requirements

- Go version compatible with `go.mod`.
- Internet access for live mode.
- Windows, Linux, or macOS.

No database is required.

## Getting Started

Clone the repository:

```bash
git clone https://github.com/Developer-Soriful/adidas-crawler.git
cd adidas-crawler
```

Download dependencies:

```bash
go mod download
```

Run tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

## Running the Crawler

### Live mode

Live mode is the default and sends HTTP requests to Adidas Japan.

```bash
go run ./cmd/crawler
```

Run with explicit options:

```bash
go run ./cmd/crawler -mode live -limit 250 -max-review-pages 1 -output output/adidas_products.xlsx
```

Live execution depends on the accessibility and availability of the target website endpoints.

### Fixture mode

Fixture mode uses locally captured files from `testdata/`. It does not send HTTP requests.

```bash
go run ./cmd/crawler -mode fixture -limit 250 -output output/adidas_fixture.xlsx
```

Specify a different fixture directory:

```bash
go run ./cmd/crawler -mode fixture -fixture-dir testdata -output output/adidas_fixture.xlsx
```

Regenerate the assessment workbook used for final review:

```bash
go run ./cmd/crawler -mode fixture -fixture-dir testdata -limit 250 -output output/adidas_products_assessment_final.xlsx
```

#### Included fixture coverage

The current fixture dataset contains:

- Six locally captured Adidas Japan men's sneaker listing HTML pages.
- 245 unique product candidates discovered from those listing pages.
- One separate complete product-detail example for product `HB9386`.
- Product stock, review statistics, and an individual-review fixture for `HB9386`.

The `HB9386` detail fixture is not part of the 245 discovered listing products. It is kept as a separate example for validating detail, stock, and review parsing.

Consequently, the fixture run can export listing-level information for 245 products, but it cannot provide complete detail, size, stock, or individual-review information for all 245 products.

Products without matching detail fixtures are exported using available listing-level information. Their unavailable enrichment data is left empty, and the corresponding detail retrieval failures are reported.

Fixture execution validates local parsing, application orchestration, fallback behavior, and Excel export. It does not demonstrate successful live collection of 200 to 300 products.

### Command-line options

| Flag | Default | Description |
|---|---|---|
| `-mode` | `live` | Execution mode: `live` or `fixture` |
| `-limit` | `250` | Maximum number of products to discover |
| `-max-review-pages` | `1` | Maximum review pages to fetch per product |
| `-output` | `output/adidas_products.xlsx` | Output Excel workbook path |
| `-fixture-dir` | `testdata` | Directory containing fixture files |

To see available options:

```bash
go run ./cmd/crawler -h
```

The product limit is a maximum, not a guarantee. The actual number of discovered and exported products depends on the available source data and processing results.

## Excel Output

The crawler generates an `.xlsx` workbook containing five sheets:

| Sheet | Contents |
|---|---|
| Products | Product identifiers, names, URLs, categories, images, prices, and available product details |
| Sizes | Size variants, stock availability, and measurements when available |
| Reviews | Individual reviews, reviewer information, ratings, and review dimensions |
| Review Summary | Overall rating, review count, recommendation rate, and rating dimensions |
| Coordinated Products | Related or coordinated product information when available |

Unavailable information is left empty rather than fabricated. In `Review Summary`, unavailable recommendation rates and counts are left blank rather than written as zero, while explicitly measured zero values are preserved as `0`.

### Current fixture export results

The current fixture dataset produces the following workbook structure:

| Sheet | Data rows | Description |
|---|---:|---|
| Products | 245 | Listing-level product records |
| Sizes | 0 | No matching size/stock data for the 245 listing products |
| Reviews | 0 | No matching individual-review data for the 245 listing products |
| Review Summary | 127 | Products with listing-level aggregate rating and review-count data; recommendation breakdowns are unavailable and blank |
| Coordinated Products | 0 | No coordinated product data available for the 245 listing products |

The 127 review-summary rows are a subset of the 245 discovered products. They contain aggregate listing data, not individual customer reviews or recommendation-breakdown counts.

These figures describe the current local fixture export, not a live Adidas crawl.

## Error Handling

- Product-detail retrieval failures are recorded while valid listing-level information can still be exported.
- Stock retrieval failures are recorded without automatically discarding an otherwise valid product.
- Review retrieval failures are recorded without automatically discarding an otherwise valid product.
- Context cancellation is propagated through the application workflow.
- Review pagination is bounded by the `-max-review-pages` option.
- Unavailable information is not fabricated.

## Known Limitations

- Live requests to Adidas Japan returned HTTP 403 responses from the website's security infrastructure during development.
- Live crawling therefore depends on the accessibility of the target endpoints.
- The current 245-product export is based on locally captured listing HTML, not live HTTP crawling.
- Only one separate complete detail fixture is currently available (`HB9386`).
- The individual-review fixture contains 20 reviews, while its aggregate statistics report 676 reviews. These represent different data scopes.
- Size-guide measurements and sense-of-size information are not populated when the corresponding source data is unavailable.
- Coordinated product information is exported only when available.
- The default review-page limit is one page per product.
- The actual exported product count may be lower than the requested limit.

Passing local tests validates the local processing pipeline. It does not imply that live Adidas endpoints are currently accessible or that every requested data field has been collected.

## Testing

Run all tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

Run formatting checks:

```bash
gofmt -l .
```

Run fixture provider tests:

```bash
go test ./internal/bootstrap/infrastructure -run "TestFixtureProvider" -v
```

Run fixture-container integration tests:

```bash
go test ./internal/bootstrap/infrastructure -run "TestFixtureContainer_ExportsExpectedWorkbook" -v
```

## Technology

- Go
- `net/http`
- `golang.org/x/net/html`
- Excelize

## Output

By default, the generated workbook is saved at:

```text
output/adidas_products.xlsx
```

The output directory is created automatically when needed.
