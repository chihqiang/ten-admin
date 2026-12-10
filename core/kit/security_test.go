package kit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactSensitiveJSON(t *testing.T) {
	raw := `{"username":"alice","password":"secret","nested":{"newPassword":"x"},"list":[{"token":"t"}]}`
	got := RedactSensitiveJSON(raw)
	assert.NotContains(t, got, "secret")
	assert.NotContains(t, got, `"x"`)
	assert.NotContains(t, got, `"t"`)
	assert.Contains(t, got, `"password":"***"`)
	assert.Contains(t, got, `"newPassword":"***"`)
	assert.Contains(t, got, `"token":"***"`)
	assert.Contains(t, got, `"username":"alice"`)

	assert.Equal(t, "", RedactSensitiveJSON(""))
	assert.Equal(t, "not-json", RedactSensitiveJSON("not-json"))
}
