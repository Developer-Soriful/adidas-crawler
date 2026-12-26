# Adidas Japan Product & Review Crawler

A Go-based command-line crawler that collects product, pricing, availability, size, and review information from Adidas Japan and exports the collected data into an Excel workbook.

The application supports two execution modes:

- **Live mode:** Fetches data from Adidas Japan endpoints.
- **Fixture mode:** Runs the complete crawling and export pipeline using locally captured response fixtures, without making HTTP requests.

## Features

- Discovers products from Adidas Japan listing pages.
- Extracts product details, categories, pricing, images, and descriptions.
- Retrieves product size and stock availability.
- Collects review statistics and individual customer reviews.
- Exports collected information into a structured Excel workbook.
- Handles partial failures so unavailable stock or review data does not automatically discard an otherwise valid product.
- Supports fixture-based execution for deterministic local testing.
- Uses context-aware HTTP requests and configurable request limits.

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
2. Fetch and parse product details.
3. Fetch stock and size availability.
4. Fetch review statistics and individual reviews.
5. Aggregate the collected data.
6. Export the results into an Excel workbook.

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

Live mode is the default and fetches data from Adidas Japan:

```bash
go run ./cmd/crawler
```

Run with explicit options:

```bash
go run ./cmd/crawler -mode live -limit 250 -max-review-pages 1 -output output/adidas_products.xlsx
```

### Fixture mode

Fixture mode uses locally captured Adidas Japan response files from `testdata/`. It does not send HTTP requests.

```bash
go run ./cmd/crawler -mode fixture -limit 250 -output output/adidas_fixture.xlsx
```

Specify a different fixture directory:

```bash
go run ./cmd/crawler -mode fixture -fixture-dir testdata -output output/adidas_fixture.xlsx
```

The included fixture dataset currently contains one complete product example (HB9386), with its product details, stock variants, review statistics, and one captured page of individual reviews.

Fixture mode is intended to validate parsing, application orchestration, and Excel export. It does not represent a successful live crawl of 200–300 products.

### Command-line options

| Flag                | Default                       | Description                               |
| ------------------- | ----------------------------- | ----------------------------------------- |
| `-mode`             | `live`                        | Execution mode: `live` or `fixture`       |
| `-limit`            | `250`                         | Maximum number of products to discover    |
| `-max-review-pages` | `1`                           | Maximum review pages to fetch per product |
| `-output`           | `output/adidas_products.xlsx` | Output Excel workbook path                |
| `-fixture-dir`      | `testdata`                    | Directory containing local fixture files  |

To see available options:

```bash
go run ./cmd/crawler -h
```

The requested product limit is a maximum, not a guarantee. The final number of exported products depends on successful discovery and product-detail retrieval.

## Excel Output

The crawler generates an `.xlsx` workbook containing five sheets:

| Sheet                | Contents                                                                     |
| -------------------- | ---------------------------------------------------------------------------- |
| Products             | Product details, category, image, price, description, features, and keywords |
| Sizes                | Size variants, stock availability, and measurements when available           |
| Reviews              | Individual reviews, reviewer information, ratings, and review dimensions     |
| Review Summary       | Overall rating, review count, recommendation rate, and rating dimensions     |
| Coordinated Products | Related/coordinated product information when available                       |

Unavailable information is left empty rather than fabricated.

## Error Handling

- Product-detail failures are recorded and the affected product is skipped.
- Stock retrieval failures are recorded; the product can still be exported.
- Review retrieval failures are recorded; the product can still be exported.
- Context cancellation is propagated through the application workflow.
- Review pagination is bounded by the `-max-review-pages` option.

## Known Limitations

- Adidas may restrict automated requests through its security infrastructure. Live crawling currently depends on the accessibility of the target endpoints.
- During development, live requests to Adidas Japan returned HTTP 403 responses from its security infrastructure.
- The included fixture dataset contains one product (HB9386), not the requested 200–300 live products.
- The captured individual-review fixture contains 20 reviews. Its aggregate statistics report 676 reviews; these figures represent different data scopes.
- Size-guide measurements and sense-of-size information are not populated in the current fixture because the corresponding data was unavailable.
- Coordinated product information is exported only when available from the collected data.
- The default review-page limit is one page per product. Increase `-max-review-pages` when additional review coverage is required, subject to endpoint availability and request limits.
- The actual exported product count may be lower than the requested limit.

The project includes parser, application, and fixture-container integration tests using local fixtures. Passing local tests validates the local processing pipeline; it does not imply that live Adidas endpoints are currently accessible.

## Testing

Run all tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

Run the fixture-container integration test:

```bash
go test ./internal/bootstrap/infrastructure -v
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
