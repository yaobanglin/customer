package vo

type ExcelRow interface {
	ToExcelRow() *[]interface{}
}
