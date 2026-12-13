package middleware

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/crypt"
)

func testRequestCrypt(t *testing.T) (*RequestCryptMiddleware, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	keyring, err := crypt.NewKeyring("k1", map[string]*rsa.PrivateKey{"k1": key})
	require.NoError(t, err)
	decryptor, err := crypt.NewDecryptor(crypt.Config{CurrentKID: "k1", Keyring: keyring})
	require.NoError(t, err)
	return NewRequestCryptMiddleware(decryptor), key
}

func envelope(t *testing.T, publicKey *rsa.PublicKey, plain []byte, nonce string) []byte {
	t.Helper()
	aesKey := make([]byte, 32)
	_, err := rand.Read(aesKey)
	require.NoError(t, err)
	iv := make([]byte, 12)
	_, err = rand.Read(iv)
	require.NoError(t, err)
	encKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, aesKey, nil)
	require.NoError(t, err)
	block, err := aes.NewCipher(aesKey)
	require.NoError(t, err)
	gcm, err := cipher.NewGCM(block)
	require.NoError(t, err)
	item := crypt.Envelope{
		KID: "k1", EncKey: base64.StdEncoding.EncodeToString(encKey),
		IV: base64.StdEncoding.EncodeToString(iv), TS: time.Now().Unix(), Nonce: nonce,
	}
	sealed := gcm.Seal(nil, iv, plain, item.AAD())
	item.Data = base64.StdEncoding.EncodeToString(sealed)
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	return raw
}

func TestMiddlewareReplacesBody(t *testing.T) {
	middleware, key := testRequestCrypt(t)
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(envelope(t, &key.PublicKey, []byte(`{"name":"test"}`), "nonce-1")))
	recorder := httptest.NewRecorder()

	middleware.Handle(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.JSONEq(t, `{"name":"test"}`, string(body))
		w.WriteHeader(http.StatusOK)
	})(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

func TestMiddlewareRejectsInvalidEnvelope(t *testing.T) {
	middleware, _ := testRequestCrypt(t)
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte(`{"kid":"k1"}`)))
	recorder := httptest.NewRecorder()
	middleware.Handle(func(http.ResponseWriter, *http.Request) {
		t.Fatal("不应调用业务 Handler")
	})(recorder, request)
	assert.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestMiddlewareRejectsLargeEnvelope(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	keyring, err := crypt.NewKeyring("k1", map[string]*rsa.PrivateKey{"k1": key})
	require.NoError(t, err)
	decryptor, err := crypt.NewDecryptor(crypt.Config{CurrentKID: "k1", Keyring: keyring, MaxBody: 10})
	require.NoError(t, err)
	middleware := NewRequestCryptMiddleware(decryptor)
	request := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(bytes.Repeat([]byte("a"), 11)))
	recorder := httptest.NewRecorder()
	middleware.Handle(func(http.ResponseWriter, *http.Request) {
		t.Fatal("不应调用业务 Handler")
	})(recorder, request)
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}
