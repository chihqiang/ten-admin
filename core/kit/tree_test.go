package kit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type node struct {
	ID       int64
	ParentID int64
	Name     string
	Children []node
}

func buildNodes(items []node) []node {
	return BuildTree(items,
		func(n node) int64 { return n.ID },
		func(n node) int64 { return n.ParentID },
		func(n *node, children []node) { n.Children = children },
	)
}

func TestBuildTree(t *testing.T) {
	nodes := buildNodes([]node{
		{ID: 1, ParentID: 0, Name: "root"},
		{ID: 2, ParentID: 1, Name: "child-a"},
		{ID: 3, ParentID: 1, Name: "child-b"},
		{ID: 4, ParentID: 2, Name: "grandchild"},
	})

	require.Len(t, nodes, 1)
	assert.Equal(t, int64(1), nodes[0].ID)
	require.Len(t, nodes[0].Children, 2)
	assert.Equal(t, int64(2), nodes[0].Children[0].ID)
	assert.Equal(t, int64(3), nodes[0].Children[1].ID)
	require.Len(t, nodes[0].Children[0].Children, 1)
	assert.Equal(t, int64(4), nodes[0].Children[0].Children[0].ID)
}

func TestBuildPromotesOrphans(t *testing.T) {
	nodes := buildNodes([]node{
		{ID: 1, ParentID: 0, Name: "root"},
		{ID: 2, ParentID: 1, Name: "child"},
		{ID: 9, ParentID: 404, Name: "orphan"},
	})

	require.Len(t, nodes, 2)
	assert.Equal(t, int64(1), nodes[0].ID)
	assert.Equal(t, int64(9), nodes[1].ID, "父节点不可见时应提升为根节点")
}

func TestBuildEmpty(t *testing.T) {
	assert.Empty(t, buildNodes(nil))
	assert.Empty(t, buildNodes([]node{}))
}

func TestBuildStopsOnCycle(t *testing.T) {
	// 环不会导致无限递归；环内节点没有可见根节点，因此结果为空。
	nodes := buildNodes([]node{
		{ID: 1, ParentID: 2, Name: "a"},
		{ID: 2, ParentID: 1, Name: "b"},
	})
	assert.Empty(t, nodes)
}

type codeNode struct {
	Code       string
	ParentCode string
	Children   []codeNode
}

func TestBuildTreeByStringCode(t *testing.T) {
	nodes := BuildTreeBy([]codeNode{
		{Code: "110000", ParentCode: "0"},
		{Code: "110100", ParentCode: "110000"},
		{Code: "110101", ParentCode: "110100"},
	}, func(n codeNode) string { return n.Code },
		func(n codeNode) string { return n.ParentCode },
		func(parent string) bool { return parent == "0" },
		func(n *codeNode, children []codeNode) { n.Children = children },
	)
	require.Len(t, nodes, 1)
	require.Len(t, nodes[0].Children, 1)
	require.Len(t, nodes[0].Children[0].Children, 1)
}
