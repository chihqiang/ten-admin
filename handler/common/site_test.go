package common

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/crypt"
	"chihqiang/ten-admin/svc"
)

func TestRequestCryptPublicKeys(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	keyring, err := crypt.NewKeyring("k1", map[string]*rsa.PrivateKey{"k1": key})
	require.NoError(t, err)
	decryptor, err := crypt.NewDecryptor(crypt.Config{CurrentKID: "k1", Keyring: keyring})
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/security/keys", nil)
	NewSiteHandler(&svc.ServiceContext{RequestCrypt: decryptor}).RequestCryptKeys(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), `"kid":"k1"`)
	assert.Contains(t, recorder.Body.String(), `"alg":"RSA-OAEP-256"`)
}
