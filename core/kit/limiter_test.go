package kit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLimiter(t *testing.T) {
	limiter := NewLimiter(2, 20*time.Millisecond)
	assert.True(t, limiter.Allow("ip"))
	assert.True(t, limiter.Allow("ip"))
	assert.False(t, limiter.Allow("ip"))
	time.Sleep(25 * time.Millisecond)
	assert.True(t, limiter.Allow("ip"))
}
