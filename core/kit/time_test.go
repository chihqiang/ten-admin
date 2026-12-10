package kit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSameUnixSecond(t *testing.T) {
	base := time.Unix(1000, 100)
	same := time.Unix(1000, 900)
	later := time.Unix(1001, 0)

	assert.True(t, SameUnixSecond(&base, &same))
	assert.False(t, SameUnixSecond(&base, &later))
	assert.True(t, SameUnixSecond(nil, nil))
	assert.False(t, SameUnixSecond(&base, nil))
}
