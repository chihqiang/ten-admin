package oidc

import (
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignerPublishesPreviousKeys(t *testing.T) {
	dir := t.TempDir()
	currentPath := filepath.Join(dir, "current.pem")
	previousPath := filepath.Join(dir, "previous.pem")
	_, err := NewLoader("current", "", []Key{{KID: "current", Path: currentPath}}).Load()
	require.NoError(t, err)
	_, err = NewLoader("previous", "", []Key{{KID: "previous", Path: previousPath}}).Load()
	require.NoError(t, err)

	loader := NewLoader("current", "https://issuer.example.com", []Key{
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
