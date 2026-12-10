package tenui

import "errors"

// Page 是一个完整的后台页面协议。
type Page struct {
	// Version 是协议版本。
	Version string `json:"version"`
	// Title 是页面标题。
	Title string `json:"title,omitempty"`
	// PermissionCode 是访问页面所需权限。
	PermissionCode string `json:"permission,omitempty"`
	// Source 是页面级数据源，供 stats、chart 等节点共用。
	Source *DataSource `json:"dataSource,omitempty"`
	// Root 是页面根节点。
	Root Node `json:"layout"`
}

// Validate 校验页面协议。
func (p Page) Validate() error {
	if p.Version == "" {
		return errors.New("ui: 页面协议缺少版本")
	}
	if p.Root.Type == "" {
		return errors.New("ui: 页面缺少 layout")
	}
	return validateNode(p.Root, "layout")
}

// NewPage 创建页面协议。
func NewPage(title string) *Page {
	return &Page{Version: ProtocolVersion, Title: title}
}

// Permission 设置页面权限。
func (p *Page) Permission(permission string) *Page {
	p.PermissionCode = permission
	return p
}

// DataSource 设置页面级数据源。
func (p *Page) DataSource(url string) *Page {
	p.Source = &DataSource{URL: url, Method: "GET", Pagination: "none"}
	return p
}

// Layout 设置页面根布局。
func (p *Page) Layout(layout Component) *Page {
	slots := p.Root.Slots
	p.Root = NodeOf(layout)
	if len(slots) > 0 {
		p.Root.Slots = slots
	}
	return p
}

// Build 返回页面协议副本。
func (p *Page) Build() Page { return *p }

// Slot 设置页面命名插槽，例如 toolbar。
func (p *Page) Slot(name string, children ...Component) *Page {
	if p.Root.Slots == nil {
		p.Root.Slots = make(map[string][]Node)
	}
	for _, child := range children {
		if child != nil {
			p.Root.Slots[name] = append(p.Root.Slots[name], child.Node())
		}
	}
	return p
}
