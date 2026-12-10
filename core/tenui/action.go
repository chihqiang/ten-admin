package tenui

// Action 是按钮、行操作或页面操作。
type Action struct {
	// Kind 是操作类型，例如 button、edit、delete、navigate、dialog。
	Kind string `json:"type"`
	// Label 是显示文案。
	Label string `json:"label"`
	// PermissionCode 是执行权限。
	PermissionCode string `json:"permission,omitempty"`
	// Endpoint 是提交地址。
	Endpoint string `json:"api,omitempty"`
	// HTTPMethod 是 HTTP 方法。
	HTTPMethod string `json:"method,omitempty"`
	// ConfirmText 是二次确认文案。
	ConfirmText string `json:"confirm,omitempty"`
	// NavigateTo 是跳转地址。
	NavigateTo string `json:"navigate,omitempty"`
	// Props 是扩展属性。
	Props map[string]any `json:"props,omitempty"`
}

// NewAction 创建操作。
func NewAction(label string) *Action {
	return &Action{Kind: "button", Label: label}
}

// Type 设置操作类型。
func (a *Action) Type(kind string) *Action { a.Kind = kind; return a }

// Permission 设置操作权限。
func (a *Action) Permission(permission string) *Action {
	a.PermissionCode = permission
	return a
}

// API 设置操作接口。
func (a *Action) API(api, method string) *Action {
	a.Endpoint, a.HTTPMethod = api, method
	return a
}

// Confirm 设置二次确认文案。
func (a *Action) Confirm(text string) *Action { a.ConfirmText = text; return a }

// Navigate 设置跳转地址。
func (a *Action) Navigate(url string) *Action { a.NavigateTo = url; return a }

// Prop 设置扩展属性。
func (a *Action) Prop(key string, value any) *Action {
	if a.Props == nil {
		a.Props = make(map[string]any)
	}
	a.Props[key] = value
	return a
}

// Build 返回操作副本。
func (a *Action) Build() Action { return *a }
