package utils

import (
	"bytes"

	"github.com/xuri/excelize/v2"
)

func GenerateExcel(sheetName string, headers []string, data [][]interface{}) (*bytes.Buffer, error) {
	f := excelize.NewFile()

	if sheetName == "" {
		sheetName = "Sheet1"
	}
	f.SetSheetName("Sheet1", sheetName)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"1E293B"}, Pattern: 1},
	})

	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}
	f.SetRowStyle(sheetName, 1, 1, headerStyle)

	for rowIndex, rowData := range data {
		excelRow := rowIndex + 2
		for colIndex, cellData := range rowData {
			cell, _ := excelize.CoordinatesToCellName(colIndex+1, excelRow)
			f.SetCellValue(sheetName, cell, cellData)
		}
	}

	var buffer bytes.Buffer
	if err := f.Write(&buffer); err != nil {
		return nil, err
	}

	return &buffer, nil
}
