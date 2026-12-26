package application

import "context"

type Exporter interface {
	Export(ctx context.Context, data []ProductExportData, outputPath string) error
}
