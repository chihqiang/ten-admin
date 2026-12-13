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
	"strings"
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
	envelope := Envelope{
		KID: kid, EncKey: base64.StdEncoding.EncodeToString(encKey),
		IV: base64.StdEncoding.EncodeToString(iv), TS: ts, Nonce: nonce,
	}
	sealed := gcm.Seal(nil, iv, plain, envelope.AAD())
	envelope.Data = base64.StdEncoding.EncodeToString(sealed)
	return json.Marshal(envelope)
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

// TestRejectTamperedTimestamp 验证改写 ts 会让 AAD 认证失败，即使时间戳仍在窗口内。
func TestRejectTamperedTimestamp(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), "k1", time.Now().Unix(), "nonce-ts")
	require.NoError(t, err)

	var envelope Envelope
	require.NoError(t, json.Unmarshal(raw, &envelope))
	envelope.TS++
	raw, err = json.Marshal(envelope)
	require.NoError(t, err)

	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeDecryptFailed, err.(*Error).Code)
}

// TestRejectTamperedNonce 验证改写 nonce 无法绕过重放防护：密文与 AAD 不再匹配。
func TestRejectTamperedNonce(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), "k1", time.Now().Unix(), "nonce-original")
	require.NoError(t, err)

	var envelope Envelope
	require.NoError(t, json.Unmarshal(raw, &envelope))
	envelope.Nonce = "nonce-rewritten"
	raw, err = json.Marshal(envelope)
	require.NoError(t, err)

	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeDecryptFailed, err.(*Error).Code)
}

// TestRejectOversizedNonce 验证超长 nonce 在校验阶段被拒绝，不会进入缓存。
func TestRejectOversizedNonce(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), "k1", time.Now().Unix(),
		strings.Repeat("a", maxNonceLength+1))
	require.NoError(t, err)
	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeEnvelopeInvalid, err.(*Error).Code)
}

// TestRejectOversizedKID 验证超长 kid 被拒绝。
func TestRejectOversizedKID(t *testing.T) {
	decryptor, key := testDecryptor(t)
	raw, err := encryptForTest(&key.PublicKey, []byte(`{}`), strings.Repeat("k", maxKIDLength+1),
		time.Now().Unix(), "nonce-long-kid")
	require.NoError(t, err)
	_, err = decryptor.Decrypt(context.Background(), raw)
	assert.Equal(t, CodeEnvelopeInvalid, err.(*Error).Code)
}

// TestNonceNotConsumedOnDecryptFailure 验证解密失败不会占用 nonce，
// 同一 nonce 的合法请求随后仍可通过。
func TestNonceNotConsumedOnDecryptFailure(t *testing.T) {
	decryptor, key := testDecryptor(t)
	now := time.Now().Unix()
	const nonce = "nonce-retry"

	bad, err := encryptForTest(&key.PublicKey, []byte(`{}`), "k1", now, nonce)
	require.NoError(t, err)
	var envelope Envelope
	require.NoError(t, json.Unmarshal(bad, &envelope))
	envelope.Data = envelope.Data[:len(envelope.Data)-1] + "A"
	bad, err = json.Marshal(envelope)
	require.NoError(t, err)
	_, err = decryptor.Decrypt(context.Background(), bad)
	assert.Equal(t, CodeDecryptFailed, err.(*Error).Code)

	good, err := encryptForTest(&key.PublicKey, []byte(`{"ok":true}`), "k1", now, nonce)
	require.NoError(t, err)
	plain, err := decryptor.Decrypt(context.Background(), good)
	require.NoError(t, err)
	assert.JSONEq(t, `{"ok":true}`, string(plain))
}
