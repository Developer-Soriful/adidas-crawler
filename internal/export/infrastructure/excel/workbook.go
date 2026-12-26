package excel

import (
	"errors"

	"github.com/xuri/excelize/v2"
)

type workbook struct {
	file     *excelize.File
	nextRows map[string]int
}

var sheetNames = []string{
	"Products",
	"Sizes",
	"Reviews",
	"Review Summary",
	"Coordinated Products",
}

func newWorkbook() (*workbook, error) {
	file := excelize.NewFile()

	defaultSheet := file.GetSheetName(0)
	if defaultSheet == "" {
		file.Close()
		return nil, errors.New("default worksheet not found")
	}

	if err := file.SetSheetName(defaultSheet, sheetNames[0]); err != nil {
		file.Close()
		return nil, err
	}

	for _, name := range sheetNames[1:] {
		if _, err := file.NewSheet(name); err != nil {
			file.Close()
			return nil, err
		}
	}

	if err := writeSheetHeaders(file); err != nil {
		file.Close()
		return nil, err
	}

	file.SetActiveSheet(0)

	nextRows := make(map[string]int, len(sheetNames))
	for _, name := range sheetNames {
		nextRows[name] = 2
	}

	return &workbook{
		file:     file,
		nextRows: nextRows,
	}, nil
}

func (w *workbook) appendRow(sheet string, values []interface{}) error {
	rowNumber, exists := w.nextRows[sheet]
	if !exists {
		return errors.New("unknown worksheet: " + sheet)
	}

	cell, err := excelize.CoordinatesToCellName(1, rowNumber)
	if err != nil {
		return err
	}

	if err := w.file.SetSheetRow(sheet, cell, &values); err != nil {
		return err
	}

	w.nextRows[sheet] = rowNumber + 1
	return nil
}
