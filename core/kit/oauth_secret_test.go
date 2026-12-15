package kit

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOAuthSecretHashAndLegacyMatch(t *testing.T) {
	hashed, err := HashOAuthSecret("client-secret")
	require.NoError(t, err)
	assert.NotContains(t, hashed, "client-secret")

	matched, legacy := MatchOAuthSecret(hashed, "client-secret")
	assert.True(t, matched)
	assert.False(t, legacy)

	matched, _ = MatchOAuthSecret(hashed, "wrong-secret")
	assert.False(t, matched)

	// 兼容旧版无盐 SHA-256 摘要，并标记为需要升级。
	sum := sha256.Sum256([]byte("client-secret"))
	matched, legacy = MatchOAuthSecret(hex.EncodeToString(sum[:]), "client-secret")
	assert.True(t, matched)
	assert.True(t, legacy)
}
