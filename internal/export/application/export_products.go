package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type ExportProductsUseCase struct {
	exporter Exporter
}

func NewExportProductsUseCase(exporter Exporter) (*ExportProductsUseCase, error) {
	if exporter == nil {
		return nil, errors.New("exporter is required")
	}

	return &ExportProductsUseCase{
		exporter: exporter,
	}, nil
}

func (uc *ExportProductsUseCase) Execute(
	ctx context.Context,
	data []ProductExportData,
	outputPath string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if len(data) == 0 {
		return errors.New("no product data to export")
	}

	if strings.TrimSpace(outputPath) == "" {
		return errors.New("output path is required")
	}

	if err := uc.exporter.Export(ctx, data, outputPath); err != nil {
		return fmt.Errorf("export products: %w", err)
	}

	return nil
}
