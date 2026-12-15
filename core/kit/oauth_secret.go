package kit

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// OAuthSecretCost 是 OAuth client_secret 使用的 bcrypt cost，与账号密码
// 保持同一强度。
const OAuthSecretCost = 12

// HashOAuthSecret 生成 client_secret 的存储哈希。
//
// 先做 SHA-256 预哈希再交给 bcrypt：bcrypt 只使用前 72 字节，预哈希把任意
// 长度的 secret 固定成 64 个十六进制字符，同时避免直接保存可离线爆破的裸摘要。
func HashOAuthSecret(secret string) (string, error) {
	sum := sha256.Sum256([]byte(secret))
	encoded, err := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(sum[:])), OAuthSecretCost)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// MatchOAuthSecret 校验 client_secret。legacy 为 true 表示命中的是旧版
// 无盐 SHA-256 摘要，调用方应在校验成功后升级为新哈希。
func MatchOAuthSecret(stored, secret string) (matched, legacy bool) {
	if stored == "" {
		return false, false
	}
	sum := sha256.Sum256([]byte(secret))
	encoded := hex.EncodeToString(sum[:])
	if strings.HasPrefix(stored, "$2") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(encoded)) == nil, false
	}
	return subtle.ConstantTimeCompare([]byte(encoded), []byte(stored)) == 1, true
}
