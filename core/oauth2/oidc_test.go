package oauth2

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTestKey(t *testing.T, path string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600))
}

func TestSignerPublishesPreviousKeys(t *testing.T) {
	dir := t.TempDir()
	currentPath := filepath.Join(dir, "current.pem")
	previousPath := filepath.Join(dir, "previous.pem")
	writeTestKey(t, currentPath)
	writeTestKey(t, previousPath)

	loader := NewOIDCLoader("current", "https://issuer.example.com", []OIDCKey{
		{KID: "current", Path: currentPath},
		{KID: "previous", Path: previousPath},
	})
	signer, err := loader.Load()
	require.NoError(t, err)
	jwks, err := signer.JWKS()
	require.NoError(t, err)
	keys := jwks["keys"].([]map[string]any)
	require.Len(t, keys, 2)
	assert.Equal(t, "current", keys[0]["kid"])

	token, err := signer.Sign(map[string]any{"sub": "account:1"})
	require.NoError(t, err)
	parts := strings.Split(token, ".")
	require.Len(t, parts, 3)
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	require.NoError(t, err)
	var header map[string]string
	require.NoError(t, json.Unmarshal(raw, &header))
	assert.Equal(t, "current", header["kid"])
}
