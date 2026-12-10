package tenui

// Form 构建表单节点。
type Form struct{ node Node }

// NewForm 创建表单节点。
func NewForm(createAPI, updateAPI string) *Form {
	return &Form{node: NewNode(NodeForm).
		WithProp("createApi", createAPI).WithProp("updateApi", updateAPI)}
}

// Field 追加表单字段。
func (f *Form) Field(field Node) *Form {
	f.node.Children = append(f.node.Children, field)
	return f
}

// Input 追加文本字段。
func (f *Form) Input(name, label string) *Form {
	return f.Field(NewNode(NodeInput).WithProp("field", name).WithProp("label", label))
}

// Number 追加数字字段。
func (f *Form) Number(name, label string) *Form {
	return f.Field(NewNode(NodeNumber).WithProp("field", name).WithProp("label", label))
}

// Textarea 追加多行文本字段。
func (f *Form) Textarea(name, label string) *Form {
	return f.Field(NewNode(NodeTextarea).WithProp("field", name).WithProp("label", label))
}

// Select 追加下拉字段。
func (f *Form) Select(name, label string, optionsAPI string) *Form {
	return f.Field(NewNode(NodeSelect).WithProp("field", name).WithProp("label", label).WithProp("optionsApi", optionsAPI))
}

// Searchable 让最后一个下拉字段支持搜索。
func (f *Form) Searchable() *Form {
	if len(f.node.Children) == 0 {
		return f
	}
	last := &f.node.Children[len(f.node.Children)-1]
	if last.Props == nil {
		last.Props = make(map[string]any)
	}
	last.Props["searchable"] = true
	return f
}

// SelectSearch 追加可搜索下拉字段。
func (f *Form) SelectSearch(name, label string, optionsAPI string) *Form {
	return f.Select(name, label, optionsAPI).Searchable()
}

// TreeSelect 追加无限层级下拉字段。
func (f *Form) TreeSelect(name, label string, optionsAPI string) *Form {
	return f.Field(NewNode(NodeSelect).WithProp("field", name).WithProp("label", label).
		WithProp("optionsApi", optionsAPI).WithProp("tree", true).WithProp("placeholder", "顶级分类"))
}

// Switch 追加开关字段。
func (f *Form) Switch(name, label string) *Form {
	return f.Field(NewNode(NodeSwitch).WithProp("field", name).WithProp("label", label))
}

// Default 给最后一个字段设置默认值。
func (f *Form) Default(value any) *Form {
	if len(f.node.Children) == 0 {
		return f
	}
	last := &f.node.Children[len(f.node.Children)-1]
	if last.Props == nil {
		last.Props = make(map[string]any)
	}
	last.Props["default"] = value
	return f
}

// Required 给最后一个字段设置必填。
func (f *Form) Required() *Form {
	if len(f.node.Children) == 0 {
		return f
	}
	last := &f.node.Children[len(f.node.Children)-1]
	if last.Props == nil {
		last.Props = make(map[string]any)
	}
	last.Props["required"] = true
	return f
}

// Node 返回表单节点。
func (f *Form) Node() Node { return f.node }
