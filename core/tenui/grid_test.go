package tenui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGridRequiresDataSource(t *testing.T) {
	page := Page{Version: ProtocolVersion, Root: NewNode(NodeGrid)}
	assert.Error(t, page.Validate())
}
