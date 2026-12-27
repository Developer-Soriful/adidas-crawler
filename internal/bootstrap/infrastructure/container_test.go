package infrastructure

import "testing"

func TestNewContainerListingURLValidation(t *testing.T) {
	tests := []struct {
		name       string
		listingURL string
		wantErr    bool
	}{
		{
			name:       "accept default listing URL",
			listingURL: "https://shop.adidas.jp/men/",
		},
		{
			name:       "accept www listing URL",
			listingURL: "https://www.adidas.jp/men/",
		},
		{
			name:       "reject HTTP listing URL",
			listingURL: "http://shop.adidas.jp/men/",
			wantErr:    true,
		},
		{
			name:       "reject external listing URL",
			listingURL: "https://example.com/men/",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewContainer(1, tt.listingURL)

			if (err != nil) != tt.wantErr {
				t.Fatalf("NewContainer() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
