package kit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnique(t *testing.T) {
	assert.Equal(t, []int64{1, 2, 3}, Unique([]int64{1, 2, 1, 3, 2}))
	assert.Empty(t, Unique([]int64{}))
	assert.Equal(t, []string{"a"}, Unique([]string{"a", "a"}))
}
