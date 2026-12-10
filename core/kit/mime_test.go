package kit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllowedMimeTypes(t *testing.T) {
	assert.Equal(t, ".png", AllowedMimeTypes(nil)["image/png"])
	assert.Equal(t, ".jpg", AllowedMimeTypes([]string{"image/jpeg"})["image/jpeg"])
}
