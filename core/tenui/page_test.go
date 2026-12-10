package tenui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPageBuilder(t *testing.T) {
	page := NewPage("文章管理").
		Permission("article:list").
		Layout(Card(
			Toolbar(Button("新增文章")),
			NewGrid("/articles").
				Column("title", "标题").
				Column("status", "状态").
				RowAction(NewAction("编辑").Type("edit").Permission("article:update")).
				RowAction(NewAction("删除").Type("delete").API("/articles/{id}", "DELETE").Confirm("确定删除吗")),
		)).
		Build()

	require.NoError(t, page.Validate())
	assert.Equal(t, ProtocolVersion, page.Version)
	assert.Equal(t, NodeCard, page.Root.Type)
	require.Len(t, page.Root.Children, 2)
	assert.Equal(t, NodeGrid, page.Root.Children[1].Type)
	assert.Equal(t, "/articles", page.Root.Children[1].Props["dataSource"])
	require.Len(t, page.Root.Children[1].Actions, 2)
}

func TestPageValidationRejectsUnknownNode(t *testing.T) {
	page := Page{Version: ProtocolVersion, Root: Node{Type: "unknown"}}
	assert.Error(t, page.Validate())
}
