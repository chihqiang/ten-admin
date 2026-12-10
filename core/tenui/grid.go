package tenui

// Grid 构建列表节点。
type Grid struct{ node Node }

// NewGrid 创建列表节点。
func NewGrid(dataAPI string) *Grid {
	return &Grid{node: NewNode(NodeGrid).WithProp("dataSource", dataAPI)}
}

// ID 设置节点 ID。
func (g *Grid) ID(id string) *Grid { g.node.ID = id; return g }

// Permission 设置节点权限。
func (g *Grid) Permission(permission string) *Grid {
	g.node.Permission = permission
	return g
}

// Prop 设置节点属性。
func (g *Grid) Prop(key string, value any) *Grid {
	g.node = g.node.WithProp(key, value)
	return g
}

// Column 追加列。
func (g *Grid) Column(field, label string) *Grid {
	return g.ColumnFormat(field, label, "text")
}

// ColumnFormat 追加带格式的列。
func (g *Grid) ColumnFormat(field, label, format string) *Grid {
	g.node.Children = append(g.node.Children, NewNode(NodeColumn).
		WithProp("field", field).WithProp("label", label).WithProp("format", format))
	return g
}

// Filter 追加列表筛选项。
func (g *Grid) Filter(field, label, kind string) *Grid {
	filters, _ := g.node.Props["filters"].([]Filter)
	filters = append(filters, Filter{Field: field, Label: label, Type: kind})
	g.node = g.node.WithProp("filters", filters)
	return g
}

// FilterOptions 追加带动态选项的筛选。
func (g *Grid) FilterOptions(field, label, optionsAPI string) *Grid {
	filters, _ := g.node.Props["filters"].([]Filter)
	filters = append(filters, Filter{Field: field, Label: label, Type: "select", OptionsAPI: optionsAPI})
	g.node = g.node.WithProp("filters", filters)
	return g
}

// PageSize 设置列表每页条数。
func (g *Grid) PageSize(size int) *Grid {
	g.node = g.node.WithProp("pageSize", size)
	return g
}

// RowAction 追加行操作。
func (g *Grid) RowAction(action *Action) *Grid {
	if action != nil {
		g.node.Actions = append(g.node.Actions, action.Build())
	}
	return g
}

// Node 返回列表节点。
func (g *Grid) Node() Node { return g.node }
