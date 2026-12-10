package tenui

// Card 创建卡片容器。
func Card(children ...Component) Node { return NewNode(NodeCard, children...) }

// Section 创建区块容器。
func Section(children ...Component) Node { return NewNode(NodeSection, children...) }

// Row 创建布局行。
func Row(children ...Component) Node { return NewNode(NodeRow, children...) }

// Column 创建布局列。
func Column(span int, children ...Component) Node {
	return NewNode(NodeColumn, children...).WithProp("span", span)
}

// Toolbar 创建工具栏。
func Toolbar(children ...Component) Node { return NewNode(NodeToolbar, children...) }

// Tabs 创建标签布局。
func Tabs(tabs ...Component) Node { return NewNode(NodeTabs, tabs...) }

// Tab 创建单个标签页。
func Tab(title string, children ...Component) Node {
	return NewNode(NodeTab, children...).WithProp("title", title)
}

// Button 创建操作按钮节点。
func Button(label string) Node {
	return NewNode(NodeButton).WithProp("label", label)
}

// Stats 创建概览指标节点。
func Stats(stats ...Stat) Node {
	return NewNode(NodeStats).WithProp("stats", stats)
}

// ChartNode 创建概览图表节点。
func ChartNode(chart Chart) Node {
	return NewNode(NodeChart).WithProp("chart", chart)
}
