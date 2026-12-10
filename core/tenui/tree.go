package tenui

// Tree 构建树形列表节点。
type Tree struct{ node Node }

// NewTree 创建树形列表节点。
func NewTree(dataAPI string) *Tree {
	return &Tree{node: NewNode(NodeTree).WithProp("dataSource", dataAPI)}
}

// ChildrenField 设置子节点字段。
func (t *Tree) ChildrenField(field string) *Tree {
	t.node = t.node.WithProp("childrenField", field)
	return t
}

// ParentField 设置父节点字段。
func (t *Tree) ParentField(field string) *Tree {
	t.node = t.node.WithProp("parentField", field)
	return t
}

// SortAPI 设置同级排序接口。
func (t *Tree) SortAPI(api string) *Tree {
	t.node = t.node.WithProp("sortApi", api)
	return t
}

// FlatSearch 让搜索结果以扁平行展示，而不是保留树结构。
func (t *Tree) FlatSearch() *Tree {
	t.node = t.node.WithProp("searchMode", "flat")
	return t
}

// IconActions 让行操作使用图标按钮。
func (t *Tree) IconActions() *Tree {
	t.node = t.node.WithProp("actionStyle", "icon")
	return t
}

// Filter 追加树形列表筛选项。
func (t *Tree) Filter(field, label, kind string) *Tree {
	filters, _ := t.node.Props["filters"].([]Filter)
	filters = append(filters, Filter{Field: field, Label: label, Type: kind})
	t.node = t.node.WithProp("filters", filters)
	return t
}

// FilterOptions 追加带动态选项的筛选。
func (t *Tree) FilterOptions(field, label, optionsAPI string) *Tree {
	filters, _ := t.node.Props["filters"].([]Filter)
	filters = append(filters, Filter{Field: field, Label: label, Type: "select", OptionsAPI: optionsAPI})
	t.node = t.node.WithProp("filters", filters)
	return t
}

// Column 追加列。
func (t *Tree) Column(field, label string) *Tree {
	return t.ColumnFormat(field, label, "text")
}

// ColumnFormat 追加带格式的列。
func (t *Tree) ColumnFormat(field, label, format string) *Tree {
	t.node.Children = append(t.node.Children, NewNode(NodeColumn).
		WithProp("field", field).WithProp("label", label).WithProp("format", format))
	return t
}

// RowAction 追加行操作。
func (t *Tree) RowAction(action *Action) *Tree {
	if action != nil {
		t.node.Actions = append(t.node.Actions, action.Build())
	}
	return t
}

// Node 返回树节点。
func (t *Tree) Node() Node { return t.node }
