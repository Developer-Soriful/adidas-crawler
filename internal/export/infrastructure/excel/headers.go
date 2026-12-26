package excel

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

var sheetHeaders = map[string][]string{
	"Products": {
		"Product Number",
		"Product Detail URL",
		"Category / Breadcrumb",
		"Product Name",
		"Image URL",
		"Price",
		"Currency",
		"Model Number",
		"Gender",
		"Color",
		"Size Category",
		"Product Types",
		"Description Title",
		"General Description",
		"Description Itemization",
		"Special Functions / Features",
		"Care Instructions",
		"Extra Care Instructions",
		"Keywords",
		"Crawled At",
	},
	"Sizes": {
		"Product Number",
		"Product Detail URL",
		"Sense of Size",
		"SKU",
		"Size",
		"Available",
		"Stock Status",
		"Quantity",
		"Measurement Name",
		"Measurement Value",
		"Measurement Unit",
	},
	"Reviews": {
		"Product Number",
		"Review ID",
		"Reviewer ID",
		"Review Date",
		"Rating",
		"Rating Scale",
		"Review Title",
		"Review Description",
		"Fit Rating",
		"Length Appropriateness Rating",
		"Material Quality Rating",
		"Comfort Rating",
		"Recommendation",
		"Verified Buyer",
	},
	"Review Summary": {
		"Product Number",
		"Overall Rating",
		"Rating Scale",
		"Review Count",
		"Recommended Rate",
		"Recommended Count",
		"Not Recommended Count",
		"Fit Average",
		"Length Average",
		"Material Quality Average",
		"Comfort Average",
	},
	"Coordinated Products": {
		"Parent Product Number",
		"Coordinated Product Number",
		"Product Name",
		"Product Detail URL",
		"Image URL",
		"Price",
		"Currency",
	},
}

func writeSheetHeaders(file *excelize.File) error {
	for sheetName, headers := range sheetHeaders {
		for index, header := range headers {
			cell, err := excelize.CoordinatesToCellName(index+1, 1)
			if err != nil {
				return fmt.Errorf(
					"resolve header cell for %s: %w",
					sheetName,
					err,
				)
			}

			if err := file.SetCellValue(sheetName, cell, header); err != nil {
				return fmt.Errorf(
					"write header %s.%s: %w",
					sheetName,
					cell,
					err,
				)
			}
		}
	}

	return nil
}
