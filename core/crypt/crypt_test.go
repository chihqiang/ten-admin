package crypt

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func encryptForTest(publicKey *rsa.PublicKey, plain []byte, kid string, ts int64, nonce string) ([]byte, error) {
	aesKey := make([]byte, 32)
	if _, err := rand.Read(aesKey); err != nil {
		return nil, err
	}
	iv := make([]byte, 12)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	encKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, publicKey, aesKey, nil)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	sealed := gcm.Seal(nil, iv, plain, nil)
	return json.Marshal(Envelope{
		KID: kid, EncKey: base64.StdEncoding.EncodeToString(encKey),
		IV: base64.StdEncoding.EncodeToString(iv), Data: base64.StdEncoding.EncodeToString(sealed),
		TS: ts, Nonce: nonce,
	})
}

func testDecryptor(t *testing.T) (*Decryptor, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	keyring, err := NewKeyring("k1", map[string]*rsa.PrivateKey{"k1": key})
	require.NoError(t, err)
	decryptor, err := NewDecryptor(Config{CurrentKID: "k1", Keyring: keyring})
	require.NoError(t, err)
	return decryptor, key
}

func TestDecryptEnvelope(t *testing.T) {
	decryptor, key := testDecryptor(t)
	now := time.Now().Unix()
	raw, err := encryptForTest(&key.PublicKey, []byte(`{"name":"test"}`), "k1", now, "nonce-1")
	require.NoError(t, err)

	plain, err := decryptor.Decrypt(context.Background(), raw)
	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"test"}`, string(plain))

	// 同一个 nonce 再次使用必须被拒绝。
	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeNonceReplay, err.(*Error).Code)
}

func TestRejectUnknownKID(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), "unknown", time.Now().Unix(), "nonce-2")
	require.NoError(t, err)
	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeUnknownKID, err.(*Error).Code)
}

func TestRejectClockSkew(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), "k1", time.Now().Add(-10*time.Minute).Unix(), "nonce-3")
	require.NoError(t, err)
	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeClockSkew, err.(*Error).Code)
}

func TestRejectTamperedData(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), "k1", time.Now().Unix(), "nonce-4")
	require.NoError(t, err)

	var envelope Envelope
	require.NoError(t, json.Unmarshal(raw, &envelope))
	envelope.Data = envelope.Data[:len(envelope.Data)-1] + "A"
	raw, err = json.Marshal(envelope)
	require.NoError(t, err)

	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeDecryptFailed, err.(*Error).Code)
}
