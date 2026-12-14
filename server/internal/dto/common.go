package dto

// PageQuery 通用分页参数。
type PageQuery struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"pageSize" json:"pageSize"`
}

func (p *PageQuery) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
}

func (p *PageQuery) Offset() int { return (p.Page - 1) * p.PageSize }

// PageResult 通用分页响应。
type PageResult[T any] struct {
	List     []T   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
}

func NewPage[T any](list []T, total int64, p PageQuery) PageResult[T] {
	if list == nil {
		list = make([]T, 0)
	}
	return PageResult[T]{List: list, Total: total, Page: p.Page, PageSize: p.PageSize}
}
