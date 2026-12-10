package httpx

import "encoding/json"

// 分页参数默认值与上限。
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	// MaxPage 是允许的最大页码，避免 (page-1)*size 溢出后触发 slice 越界。
	MaxPage = 1_000_000
)

// PageResult 是通用分页响应。
type PageResult[T any] struct {
	List  []T   `json:"list"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
	Total int64 `json:"total"`
}

// MarshalJSON 保证空列表序列化为 [] 而不是 null，避免前端访问 list.length 报错。
func (r PageResult[T]) MarshalJSON() ([]byte, error) {
	if r.List == nil {
		r.List = []T{}
	}
	type alias PageResult[T]
	return json.Marshal(alias(r))
}

// NormalizePage 收敛分页参数：页码从 1 开始，每页最多 maxSize 条。
// defaultSize 为每页默认条数，小于 1 时使用 DefaultPageSize。
// maxSize 可选，缺省使用 MaxPageSize。
func NormalizePage(page, size, defaultSize int, maxSize ...int) (int, int) {
	limit := MaxPageSize
	if len(maxSize) > 0 && maxSize[0] > 0 {
		limit = maxSize[0]
	}
	if page < 1 {
		page = 1
	}
	if page > MaxPage {
		page = MaxPage
	}
	if size < 1 {
		if defaultSize < 1 {
			defaultSize = DefaultPageSize
		}
		size = defaultSize
	}
	if size > limit {
		size = limit
	}
	return page, size
}
