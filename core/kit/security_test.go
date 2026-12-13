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
	// 无法解析的内容不能原样落库，否则密码可能明文进入审计日志。
	assert.Equal(t, "", RedactSensitiveJSON("not-json"))
}

// TestRedactSensitiveJSONCoversOAuthKeys 验证 OAuth/Passkey 相关字段也会脱敏，
// 并兼容 camelCase、snake_case 与 kebab-case。
func TestRedactSensitiveJSONCoversOAuthKeys(t *testing.T) {
	raw := `{
		"clientSecret":"cs",
		"client_secret":"cs2",
		"client-secret":"cs3",
		"codeVerifier":"cv",
		"access_token":"at",
		"idToken":"id",
		"apiKey":"ak",
		"username":"alice"
	}`
	got := RedactSensitiveJSON(raw)
	for _, secret := range []string{"cs", "cs2", "cs3", "cv", "at", "id", "ak"} {
		assert.NotContains(t, got, `"`+secret+`"`)
	}
	assert.Contains(t, got, `"username":"alice"`)
}

func TestMaskSecret(t *testing.T) {
	assert.Equal(t, "***", MaskSecret("short"))
	assert.Equal(t, "12345678...cdef", MaskSecret("1234567890abcdef"))
}
