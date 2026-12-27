package domain

import "testing"

func TestIsApprovedAdidasHost(t *testing.T) {
	tests := []struct {
		name string
		host string
		want bool
	}{
		{name: "lowercase www", host: "www.adidas.jp", want: true},
		{name: "lowercase shop", host: "shop.adidas.jp", want: true},
		{name: "uppercase www", host: "WWW.ADIDAS.JP", want: true},
		{name: "uppercase shop", host: "SHOP.ADIDAS.JP", want: true},
		{name: "mixed case shop", host: "Shop.Adidas.Jp", want: true},
		{name: "reject external host", host: "example.com", want: false},
		{name: "reject unapproved subdomain", host: "m.adidas.jp", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsApprovedAdidasHost(tt.host); got != tt.want {
				t.Fatalf("IsApprovedAdidasHost(%q) = %v, want %v", tt.host, got, tt.want)
			}
		})
	}
}

func TestNormalizeFixtureProductURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantURL string
		wantErr bool
	}{
		{
			name:    "allow legacy leading newline in fixture slug",
			url:     "https://www.adidas.jp/%0A%E3%82%B5%E3%83%B3%E3%83%90/KZ6950.html",
			wantURL: "https://www.adidas.jp/%0A%E3%82%B5%E3%83%B3%E3%83%90/KZ6950.html",
		},
		{
			name:    "reject newline in product number",
			url:     "https://www.adidas.jp/stan-smith/%0AJQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject internal newline in slug",
			url:     "https://www.adidas.jp/stan%0Asmith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject null in slug",
			url:     "https://www.adidas.jp/%00/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject newline in products product number",
			url:     "https://www.adidas.jp/products/%0AJQ5838/",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeFixtureProductURL(tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("NormalizeFixtureProductURL() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.wantURL {
				t.Fatalf("NormalizeFixtureProductURL() = %q, want %q", got, tt.wantURL)
			}
		})
	}
}

func TestNormalizeProductURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantURL string
		wantErr bool
	}{
		{
			name:    "valid www products format",
			url:     "https://www.adidas.jp/products/JQ5838/",
			wantURL: "https://www.adidas.jp/products/JQ5838/",
		},
		{
			name:    "valid www slug format",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html",
			wantURL: "https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name:    "valid shop products format normalizes to www",
			url:     "https://shop.adidas.jp/products/JQ5838/",
			wantURL: "https://www.adidas.jp/products/JQ5838/",
		},
		{
			name:    "valid shop slug format normalizes to www",
			url:     "https://shop.adidas.jp/stan-smith/JQ5838.html",
			wantURL: "https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name:    "uppercase www host normalizes",
			url:     "https://WWW.ADIDAS.JP/stan-smith/JQ5838.html",
			wantURL: "https://www.adidas.jp/stan-smith/JQ5838.html",
		},
		{
			name:    "uppercase shop host normalizes",
			url:     "https://SHOP.ADIDAS.JP/products/JQ5838/",
			wantURL: "https://www.adidas.jp/products/JQ5838/",
		},
		{
			name:    "encoded Japanese slug remains valid",
			url:     "https://www.adidas.jp/%E3%82%B9%E3%82%BF%E3%83%B3%E3%82%B9%E3%83%9F%E3%82%B9/JQ5838.html",
			wantURL: "https://www.adidas.jp/%E3%82%B9%E3%82%BF%E3%83%B3%E3%82%B9%E3%83%9F%E3%82%B9/JQ5838.html",
		},
		{
			name:    "hyphenated product number remains valid",
			url:     "https://www.adidas.jp/stan-smith/ABC-123.html",
			wantURL: "https://www.adidas.jp/stan-smith/ABC-123.html",
		},
		{
			name:    "fixture slug with ideographic space remains valid",
			url:     "https://www.adidas.jp/%E3%82%B9%E3%83%8B%E3%83%BC%E3%82%AB%E3%83%BC%E3%80%80/JQ5838.html",
			wantURL: "https://www.adidas.jp/%E3%82%B9%E3%83%8B%E3%83%BC%E3%82%AB%E3%83%BC%E3%80%80/JQ5838.html",
		},
		{
			name:    "reject explicit www port",
			url:     "https://www.adidas.jp:443/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject explicit shop port",
			url:     "https://shop.adidas.jp:443/products/JQ5838/",
			wantErr: true,
		},
		{
			name:    "reject empty port marker",
			url:     "https://www.adidas.jp:/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject leading input whitespace",
			url:     " https://www.adidas.jp/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject trailing input whitespace",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html ",
			wantErr: true,
		},
		{
			name:    "reject leading tab",
			url:     "\thttps://www.adidas.jp/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject encoded slash in slug",
			url:     "https://www.adidas.jp/stan%2Fsmith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject encoded slash in product number",
			url:     "https://www.adidas.jp/products/JQ%2F5838/",
			wantErr: true,
		},
		{
			name:    "reject encoded backslash",
			url:     "https://www.adidas.jp/stan%5Csmith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject literal backslash",
			url:     "https://www.adidas.jp/stan\\smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject encoded whitespace only slug",
			url:     "https://www.adidas.jp/%20%20/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject encoded ideographic whitespace only slug",
			url:     "https://www.adidas.jp/%E3%80%80/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject decoded newline",
			url:     "https://www.adidas.jp/%0A/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject decoded null",
			url:     "https://www.adidas.jp/stan-smith/JQ%005838.html",
			wantErr: true,
		},
		{
			name:    "reject decoded delete control character",
			url:     "https://www.adidas.jp/stan-smith/JQ%7F5838.html",
			wantErr: true,
		},
		{
			name:    "reject literal control character",
			url:     "https://www.adidas.jp/stan-smith/JQ\n5838.html",
			wantErr: true,
		},
		{
			name:    "reject empty query marker",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html?",
			wantErr: true,
		},
		{
			name:    "reject empty query marker on products format",
			url:     "https://www.adidas.jp/products/JQ5838/?",
			wantErr: true,
		},
		{
			name:    "reject non-empty query",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html?x=1",
			wantErr: true,
		},
		{
			name:    "reject fragment",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html#details",
			wantErr: true,
		},
		{
			name:    "reject userinfo",
			url:     "https://user@www.adidas.jp/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject HTTP",
			url:     "http://www.adidas.jp/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject external host",
			url:     "https://example.com/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject unapproved Adidas subdomain",
			url:     "https://m.adidas.jp/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject lookalike host",
			url:     "https://www.adidas.jp.example.com/stan-smith/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject empty slug",
			url:     "https://www.adidas.jp//JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject empty slug segment",
			url:     "https://www.adidas.jp/stan-smith//JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject dot slug",
			url:     "https://www.adidas.jp/./JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject dotdot slug",
			url:     "https://www.adidas.jp/../JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject empty products segment",
			url:     "https://www.adidas.jp/products//",
			wantErr: true,
		},
		{
			name:    "reject products extra segments",
			url:     "https://www.adidas.jp/products/JQ5838/extra/",
			wantErr: true,
		},
		{
			name:    "reject products missing trailing slash",
			url:     "https://www.adidas.jp/products/JQ5838",
			wantErr: true,
		},
		{
			name:    "reject missing product number",
			url:     "https://www.adidas.jp/stan-smith/.html",
			wantErr: true,
		},
		{
			name:    "reject missing html suffix",
			url:     "https://www.adidas.jp/stan-smith/JQ5838",
			wantErr: true,
		},
		{
			name:    "reject extra slug segments",
			url:     "https://www.adidas.jp/a/b/JQ5838.html",
			wantErr: true,
		},
		{
			name:    "reject trailing slash after html",
			url:     "https://www.adidas.jp/stan-smith/JQ5838.html/",
			wantErr: true,
		},
		{
			name:    "reject empty URL",
			url:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeProductURL(tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("NormalizeProductURL() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.wantURL {
				t.Fatalf("NormalizeProductURL() = %q, want %q", got, tt.wantURL)
			}
		})
	}
}
