package httpx

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizePage(t *testing.T) {
	page, size := NormalizePage(0, 0, 10)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, size)

	page, size = NormalizePage(-5, 1000, 20)
	assert.Equal(t, 1, page)
	assert.Equal(t, MaxPageSize, size)

	page, size = NormalizePage(3, 0, 20)
	assert.Equal(t, 3, page)
	assert.Equal(t, 20, size)

	page, size = NormalizePage(1<<62, 0, 20)
	assert.Equal(t, MaxPage, page, "超大页码应被钳制，避免乘法溢出")
	assert.Equal(t, 20, size)
}

func TestPageResultJSON(t *testing.T) {
	result := PageResult[string]{List: []string{"a"}, Page: 1, Size: 10, Total: 1}
	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.JSONEq(t, `{"list":["a"],"page":1,"size":10,"total":1}`, string(data))
}

func TestNormalizePageCustomMax(t *testing.T) {
	page, size := NormalizePage(1, 1000, 100, 500)
	assert.Equal(t, 1, page)
	assert.Equal(t, 500, size)
}
