package tenui

import (
	"fmt"
	"strings"
)

var allowedNodeTypes = map[NodeType]struct{}{
	NodePage: {}, NodeRow: {}, NodeColumn: {}, NodeCard: {}, NodeSection: {},
	NodeTabs: {}, NodeTab: {}, NodeToolbar: {}, NodeHeader: {},
	NodeGrid: {}, NodeForm: {}, NodeDetail: {}, NodeTree: {}, NodeStats: {}, NodeChart: {},
	NodeInput: {}, NodeNumber: {}, NodeSelect: {}, NodeSwitch: {}, NodeTextarea: {},
	NodeImage: {}, NodeDateTime: {}, NodeRichText: {}, NodeButton: {},
}

var allowedActionTypes = map[string]struct{}{
	"button": {}, "create": {}, "create-child": {}, "edit": {}, "delete": {},
	"navigate": {}, "dialog": {}, "refresh": {},
}

func validateNode(node Node, path string) error {
	if _, ok := allowedNodeTypes[node.Type]; !ok {
		return fmt.Errorf("ui: %s 节点类型 %q 不支持", path, node.Type)
	}
	switch node.Type {
	case NodeGrid:
		if strings.TrimSpace(stringProp(node.Props, "dataSource")) == "" {
			return fmt.Errorf("ui: %s 列表缺少 dataSource", path)
		}
	case NodeTree:
		if strings.TrimSpace(stringProp(node.Props, "dataSource")) == "" {
			return fmt.Errorf("ui: %s 树形列表缺少 dataSource", path)
		}
	case NodeForm:
		if strings.TrimSpace(stringProp(node.Props, "createApi")) == "" &&
			strings.TrimSpace(stringProp(node.Props, "updateApi")) == "" {
			return fmt.Errorf("ui: %s 表单缺少 createApi/updateApi", path)
		}
	}
	for _, action := range node.Actions {
		if _, ok := allowedActionTypes[action.Kind]; !ok {
			return fmt.Errorf("ui: %s 操作类型 %q 不支持", path, action.Kind)
		}
	}
	for index, child := range node.Children {
		if err := validateNode(child, fmt.Sprintf("%s.children[%d]", path, index)); err != nil {
			return err
		}
	}
	for name, children := range node.Slots {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("ui: %s 插槽名称不能为空", path)
		}
		for index, child := range children {
			if err := validateNode(child, fmt.Sprintf("%s.slots.%s[%d]", path, name, index)); err != nil {
				return err
			}
		}
	}
	return nil
}

func stringProp(props map[string]any, key string) string {
	if props == nil {
		return ""
	}
	value, _ := props[key].(string)
	return value
}
