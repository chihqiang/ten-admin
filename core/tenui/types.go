package tenui

// ProtocolVersion 是当前 UI 协议版本。
const ProtocolVersion = "1"

// Component 是能转换为协议节点的构建对象。
type Component interface {
	Node() Node
}

// NodeType 是协议节点类型。
type NodeType string

const (
	NodePage     NodeType = "page"
	NodeRow      NodeType = "row"
	NodeColumn   NodeType = "column"
	NodeCard     NodeType = "card"
	NodeSection  NodeType = "section"
	NodeTabs     NodeType = "tabs"
	NodeTab      NodeType = "tab"
	NodeToolbar  NodeType = "toolbar"
	NodeHeader   NodeType = "header"
	NodeGrid     NodeType = "grid"
	NodeForm     NodeType = "form"
	NodeDetail   NodeType = "detail"
	NodeTree     NodeType = "tree"
	NodeStats    NodeType = "stats"
	NodeChart    NodeType = "chart"
	NodeInput    NodeType = "input"
	NodeNumber   NodeType = "number"
	NodeSelect   NodeType = "select"
	NodeSwitch   NodeType = "switch"
	NodeTextarea NodeType = "textarea"
	NodeImage    NodeType = "image"
	NodeDateTime NodeType = "datetime"
	NodeRichText NodeType = "richtext"
	NodeButton   NodeType = "button"
)

// DataSource 描述页面数据来源，不绑定模型。
type DataSource struct {
	// URL 是数据接口。
	URL string `json:"url"`
	// Method 是请求方法，默认 GET。
	Method string `json:"method,omitempty"`
	// Pagination 是分页模式：page、array、none。
	Pagination string `json:"pagination,omitempty"`
	// RowKey 是行主键字段。
	RowKey string `json:"rowKey,omitempty"`
}

// Filter 是协议列表筛选项。
type Filter struct {
	Field      string `json:"field"`
	Label      string `json:"label,omitempty"`
	Type       string `json:"type"`
	OptionsAPI string `json:"optionsApi,omitempty"`
}

// Stat 是概览指标。
type Stat struct {
	Label  string `json:"label"`
	Field  string `json:"field"`
	Format string `json:"format,omitempty"`
}

// Chart 是概览图表。
type Chart struct {
	Title      string `json:"title"`
	Type       string `json:"type,omitempty"`
	DataField  string `json:"dataField"`
	LabelField string `json:"labelField"`
	ValueField string `json:"valueField"`
}
