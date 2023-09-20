package vo

type CustomerAndCreateVo struct {
	CustomerId      string `json:"customerId"`
	CustomerName    string `json:"customerName"`
	CustomerType    int16  `json:"customerType"`
	CustomerTypeStr string `json:"customerTypeStr"`
	CustomerGroup   string `json:"customerGroup"`
	CreateId        string `json:"createId"`
	CreateName      string `json:"createName"`
}

type ListResponseVo[T any] struct {
	Page     int64 `json:"page"`
	PageSize int64 `json:"pageSize"`
	Total    int64 `json:"total"`
	Records  []T   `json:"records"`
}
