package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrInvalidToken 表示令牌无效。
var ErrInvalidToken = errors.New("token: invalid token")

// ErrTokenExpired 表示令牌已过期。
var ErrTokenExpired = errors.New("token: token expired")

// TokenCodec 使用 AES-GCM 加解密任意类型的令牌载荷。
type TokenCodec[T any] struct {
	aead cipher.AEAD
}

// tokenEnvelope 是写入密文的统一信封，过期时间由 codec 管理。
type tokenEnvelope[T any] struct {
	Version int   `json:"v"`
	Expires int64 `json:"exp"`
	Payload T     `json:"p"`
}

// NewTokenCodec 根据密钥创建泛型令牌编解码器。
func NewTokenCodec[T any](secret string) (*TokenCodec[T], error) {
	key := sha256.Sum256([]byte("ten-admin:token:" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("token: 初始化令牌密钥失败: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("token: 初始化令牌加密失败: %w", err)
	}
	return &TokenCodec[T]{aead: aead}, nil
}

// Encode 加密载荷并写入过期时间。
func (c *TokenCodec[T]) Encode(payload T, expires time.Time) (string, error) {
	plain, err := json.Marshal(tokenEnvelope[T]{
		Version: 1, Expires: expires.Unix(), Payload: payload,
	})
	if err != nil {
		return "", fmt.Errorf("token: 序列化令牌失败: %w", err)
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("token: 生成令牌随机数失败: %w", err)
	}
	sealed := c.aead.Seal(nil, nonce, plain, nil)
	return base64.RawURLEncoding.EncodeToString(append(nonce, sealed...)), nil
}

// Decode 解密令牌并校验过期时间。
func (c *TokenCodec[T]) Decode(token string, now time.Time) (T, error) {
	var zero T
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) < c.aead.NonceSize() {
		return zero, ErrInvalidToken
	}
	nonce, ciphertext := raw[:c.aead.NonceSize()], raw[c.aead.NonceSize():]
	plain, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return zero, ErrInvalidToken
	}
	var envelope tokenEnvelope[T]
	if err := json.Unmarshal(plain, &envelope); err != nil || envelope.Version != 1 || envelope.Expires <= 0 {
		return zero, ErrInvalidToken
	}
	if now.Unix() > envelope.Expires {
		return envelope.Payload, ErrTokenExpired
	}
	return envelope.Payload, nil
}
