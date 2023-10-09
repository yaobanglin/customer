package biz

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

type excel struct {
	excelFile *excelize.File
	row       int64
}

func NewExcel() *excel {
	return &excel{
		excelFile: excelize.NewFile(),
		row:       0,
	}
}

func (e *excel) cell() string {
	e.row += 1
	return fmt.Sprintf("A%d", e.row)
}

func (e *excel) SetSheetHeader(headers *[]interface{}) error {
	return e.SetSheetRow(headers)
}

func (e *excel) SetSheetRow(slice interface{}) error {
	return e.excelFile.SetSheetRow("Sheet1", e.cell(), slice)
}

func (e *excel) Write(writer io.Writer) error {
	return e.excelFile.Write(writer)
}

func (e *excel) Save(fileName string) error {
	return e.excelFile.SaveAs(fileName)
}
