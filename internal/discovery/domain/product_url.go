package domain

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

const CanonicalProductHost = "www.adidas.jp"

var approvedAdidasHosts = map[string]struct{}{
	"www.adidas.jp":  {},
	"shop.adidas.jp": {},
}

func IsApprovedAdidasHost(host string) bool {
	_, ok := approvedAdidasHosts[strings.ToLower(host)]
	return ok
}

func isApprovedProductHost(host string) bool {
	return IsApprovedAdidasHost(strings.ToLower(host))
}

// NormalizeProductURL validates and normalizes an Adidas Japan product URL.
// Only the supported /products/{productNumber}/ and
// /{slug}/{productNumber}.html formats are accepted.
func NormalizeProductURL(rawURL string) (string, error) {
	return normalizeProductURL(rawURL, false)
}

// NormalizeFixtureProductURL preserves the legacy leading newline found in
// one captured fixture slug while still enforcing the supported URL formats.
func NormalizeFixtureProductURL(rawURL string) (string, error) {
	return normalizeProductURL(rawURL, true)
}

func normalizeProductURL(
	rawURL string,
	allowLegacyFixtureSlug bool,
) (string, error) {
	if rawURL == "" || strings.TrimSpace(rawURL) != rawURL {
		return "", errors.New("invalid product URL")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", errors.New("invalid product URL")
	}

	if parsed.Scheme != "https" ||
		!isApprovedProductHost(parsed.Host) ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.ForceQuery ||
		parsed.Fragment != "" {
		return "", errors.New("product URL must belong to Adidas Japan")
	}

	productPath := parsed.Path

	if strings.HasPrefix(productPath, "/products/") &&
		strings.HasSuffix(productPath, "/") &&
		len(productPath) > len("/products/") {
		productNumber := productPath[len("/products/") : len(productPath)-1]
		if !isValidProductPathSegment(productNumber) {
			return "", errors.New("invalid Adidas product path")
		}

		parsed.Host = CanonicalProductHost
		return parsed.String(), nil
	}

	if strings.HasPrefix(productPath, "/") &&
		!strings.HasSuffix(productPath, "/") {
		segments := strings.Split(strings.TrimPrefix(productPath, "/"), "/")
		if len(segments) == 2 {
			slug := segments[0]
			file := segments[1]

			if isValidProductSlugSegment(slug, allowLegacyFixtureSlug) &&
				strings.HasSuffix(file, ".html") {
				productNumber := strings.TrimSuffix(file, ".html")
				if isValidProductPathSegment(productNumber) {
					parsed.Host = CanonicalProductHost
					return parsed.String(), nil
				}
			}
		}
	}

	return "", errors.New("invalid Adidas product path")
}

func isValidProductSlugSegment(segment string, allowLegacyFixtureSlug bool) bool {
	if allowLegacyFixtureSlug && strings.HasPrefix(segment, "\n") {
		segment = strings.TrimPrefix(segment, "\n")
	}

	return isValidProductPathSegment(segment)
}

func isValidProductPathSegment(segment string) bool {
	if segment == "" || segment == "." || segment == ".." {
		return false
	}

	if strings.ContainsAny(segment, "/\\") {
		return false
	}

	whitespaceOnly := true

	for _, r := range segment {
		if unicode.IsControl(r) {
			return false
		}

		if !unicode.IsSpace(r) {
			whitespaceOnly = false
		}
	}

	return !whitespaceOnly
}
