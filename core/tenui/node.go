package tenui

// Node 是协议中的通用组件节点。
type Node struct {
	// Type 是组件类型。
	Type NodeType `json:"type"`
	// ID 是节点标识，用于插槽、刷新和调试。
	ID string `json:"id,omitempty"`
	// Props 是组件属性。
	Props map[string]any `json:"props,omitempty"`
	// Children 是默认子节点。
	Children []Node `json:"children,omitempty"`
	// Slots 是命名插槽，例如 toolbar、header、sidebar。
	Slots map[string][]Node `json:"slots,omitempty"`
	// Actions 是节点级操作。
	Actions []Action `json:"actions,omitempty"`
	// Permission 是节点显示/操作所需权限。
	Permission string `json:"permission,omitempty"`
}

// Node 返回自身，使 Node 可以直接作为 Component 使用。
func (n Node) Node() Node { return n }

// NewNode 创建一个协议节点。
func NewNode(kind NodeType, children ...Component) Node {
	childNodes := make([]Node, 0, len(children))
	for _, child := range children {
		if child != nil {
			childNodes = append(childNodes, child.Node())
		}
	}
	return Node{Type: kind, Children: childNodes}
}

// NodeOf 将 Component 转为 Node，nil 返回零值节点。
func NodeOf(component Component) Node {
	if component == nil {
		return Node{}
	}
	return component.Node()
}

// WithID 设置节点 ID。
func (n Node) WithID(id string) Node { n.ID = id; return n }

// WithProp 设置单个属性，返回新的节点。
func (n Node) WithProp(key string, value any) Node {
	if n.Props == nil {
		n.Props = make(map[string]any)
	}
	n.Props[key] = value
	return n
}

// WithPermission 设置节点权限。
func (n Node) WithPermission(permission string) Node { n.Permission = permission; return n }

// Add 追加子节点。
func (n Node) Add(children ...Component) Node {
	for _, child := range children {
		if child != nil {
			n.Children = append(n.Children, child.Node())
		}
	}
	return n
}

// WithSlot 设置命名插槽。
func (n Node) WithSlot(name string, children ...Component) Node {
	if n.Slots == nil {
		n.Slots = make(map[string][]Node)
	}
	for _, child := range children {
		if child != nil {
			n.Slots[name] = append(n.Slots[name], child.Node())
		}
	}
	return n
}

// WithAction 追加节点操作。
func (n Node) WithAction(actions ...Action) Node {
	n.Actions = append(n.Actions, actions...)
	return n
}
