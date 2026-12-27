package adidas

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
	"golang.org/x/net/html"
)

const defaultBaseURL = "https://www.adidas.jp"

type ListingPage struct {
	Category    string
	Products    []ListingProduct
	NextPageURL string
}

type ListingProduct struct {
	ProductNumber string
	Name          string
	ProductURL    string
	ImageURL      string
	Price         *float64
	Currency      string
	Availability  string
	Rating        *float64
	ReviewCount   *int
}

type jsonLDGraph struct {
	Graph []json.RawMessage `json:"@graph"`
}

type jsonLDNode struct {
	Type            string            `json:"@type"`
	Name            string            `json:"name"`
	ItemListElement []json.RawMessage `json:"itemListElement"`
}

type jsonLDListItem struct {
	Item json.RawMessage `json:"item"`
}

type jsonLDProduct struct {
	Type            string          `json:"@type"`
	Name            string          `json:"name"`
	URL             string          `json:"url"`
	Image           string          `json:"image"`
	Offers          json.RawMessage `json:"offers"`
	AggregateRating json.RawMessage `json:"aggregateRating"`
}

type jsonLDOffer struct {
	Price         *float64 `json:"price"`
	PriceCurrency string   `json:"priceCurrency"`
	Availability  string   `json:"availability"`
}

type jsonLDRating struct {
	RatingValue *float64 `json:"ratingValue"`
	ReviewCount *int     `json:"reviewCount"`
}

type productURLNormalizer func(string) (string, error)

func ParseListingPage(reader io.Reader, baseURL string) (*ListingPage, error) {
	return parseListingPage(reader, baseURL, domain.NormalizeProductURL)
}

func ParseFixtureListingPage(reader io.Reader, baseURL string) (*ListingPage, error) {
	return parseListingPage(reader, baseURL, domain.NormalizeFixtureProductURL)
}

func parseListingPage(
	reader io.Reader,
	baseURL string,
	normalizeProductURL productURLNormalizer,
) (*ListingPage, error) {
	if reader == nil {
		return nil, errors.New("HTML reader is required")
	}

	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultBaseURL
	}

	base, err := url.Parse(baseURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, errors.New("valid base URL is required")
	}

	document, err := html.Parse(reader)
	if err != nil {
		return nil, fmt.Errorf("parse listing HTML: %w", err)
	}

	page := &ListingPage{
		Products: make([]ListingProduct, 0),
	}

	var scripts []string

	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			if node.Data == "script" &&
				hasAttribute(node, "type", "application/ld+json") {
				scripts = append(scripts, nodeText(node))
			}

			if node.Data == "a" &&
				hasAttribute(node, "data-testid", "pagination-next-button") {
				if href := attributeValue(node, "href"); href != "" {
					page.NextPageURL = resolveURL(base, href)
				}
			}
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}

	walk(document)

	for _, script := range scripts {
		if err := parseJSONLDWithNormalizer(
			script,
			base,
			page,
			normalizeProductURL,
		); err != nil {
			return nil, err
		}
	}

	if len(page.Products) == 0 {
		return nil, errors.New("no products found in listing JSON-LD")
	}

	return page, nil
}

func parseJSONLD(
	source string,
	base *url.URL,
	page *ListingPage,
) error {
	return parseJSONLDWithNormalizer(
		source,
		base,
		page,
		domain.NormalizeProductURL,
	)
}

func parseJSONLDWithNormalizer(
	source string,
	base *url.URL,
	page *ListingPage,
	normalizeProductURL productURLNormalizer,
) error {
	var document jsonLDGraph

	if err := json.Unmarshal([]byte(source), &document); err != nil {
		return fmt.Errorf("decode JSON-LD: %w", err)
	}

	for _, rawNode := range document.Graph {
		var node jsonLDNode

		if err := json.Unmarshal(rawNode, &node); err != nil {
			continue
		}

		if node.Type != "ItemList" {
			continue
		}

		if page.Category == "" {
			page.Category = node.Name
		}

		for _, rawItem := range node.ItemListElement {
			var listItem jsonLDListItem

			if err := json.Unmarshal(rawItem, &listItem); err != nil {
				continue
			}

			product, err := parseProductWithNormalizer(
				listItem.Item,
				base,
				normalizeProductURL,
			)
			if err != nil {
				continue
			}

			page.Products = append(page.Products, product)
		}
	}

	return nil
}

func parseProduct(
	raw json.RawMessage,
	base *url.URL,
) (ListingProduct, error) {
	return parseProductWithNormalizer(
		raw,
		base,
		domain.NormalizeProductURL,
	)
}

func parseProductWithNormalizer(
	raw json.RawMessage,
	base *url.URL,
	normalizeProductURL productURLNormalizer,
) (ListingProduct, error) {
	var product jsonLDProduct

	if err := json.Unmarshal(raw, &product); err != nil {
		return ListingProduct{}, err
	}

	if product.Type != "Product" {
		return ListingProduct{}, errors.New("item is not a Product")
	}

	if strings.TrimSpace(product.URL) != product.URL {
		return ListingProduct{}, errors.New("invalid Adidas Japan product URL")
	}

	resolvedURL := resolveURL(base, product.URL)

	productURL, err := normalizeProductURL(resolvedURL)
	if err != nil {
		return ListingProduct{}, errors.New("invalid Adidas Japan product URL")
	}

	parsedURL, err := url.Parse(productURL)
	if err != nil {
		return ListingProduct{}, errors.New("invalid Adidas Japan product URL")
	}

	segments := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
	if len(segments) != 2 {
		return ListingProduct{}, errors.New("product number not found in URL")
	}

	productNumber := strings.TrimSuffix(segments[1], ".html")
	if productNumber == "" {
		return ListingProduct{}, errors.New("product number not found in URL")
	}

	result := ListingProduct{
		ProductNumber: productNumber,
		Name:          strings.TrimSpace(product.Name),
		ProductURL:    productURL,
		ImageURL:      product.Image,
	}

	if len(product.Offers) > 0 &&
		string(product.Offers) != "null" {
		var offer jsonLDOffer

		if err := json.Unmarshal(product.Offers, &offer); err == nil {
			result.Price = offer.Price
			result.Currency = offer.PriceCurrency
			result.Availability = offer.Availability
		}
	}

	if len(product.AggregateRating) > 0 &&
		string(product.AggregateRating) != "null" {
		var rating jsonLDRating

		if err := json.Unmarshal(product.AggregateRating, &rating); err == nil {
			if rating.RatingValue != nil &&
				!math.IsNaN(*rating.RatingValue) &&
				!math.IsInf(*rating.RatingValue, 0) {
				result.Rating = rating.RatingValue
			}

			result.ReviewCount = rating.ReviewCount
		}
	}

	return result, nil
}

func resolveURL(base *url.URL, rawURL string) string {
	reference, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}

	return base.ResolveReference(reference).String()
}

func hasAttribute(node *html.Node, key, expected string) bool {
	return attributeValue(node, key) == expected
}

func attributeValue(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}

	return ""
}

func nodeText(node *html.Node) string {
	var builder strings.Builder

	var walk func(*html.Node)
	walk = func(current *html.Node) {
		if current.Type == html.TextNode {
			builder.WriteString(current.Data)
		}

		for child := current.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}

	walk(node)

	return builder.String()
}
