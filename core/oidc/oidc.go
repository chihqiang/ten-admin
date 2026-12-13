package oidc

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// DefaultPrivateKeyFile 是默认 OIDC 签名私钥路径。
const DefaultPrivateKeyFile = "data/security/oidc.pem"

// Config 是 OIDC 配置。
type Config struct {
	// Enabled 控制是否启用 OIDC id_token。默认关闭，启用时必须显式配置 issuer 与密钥。
	Enabled bool `json:",default=false"`
	// Issuer 是 id_token 的 iss，必须与外部访问地址一致；生产环境必须使用 https。
	Issuer string `json:",optional"`
	// Kid 是当前签名密钥标识。
	Kid string `json:",default=oidc-1"`
	// Keys 是签名密钥列表；Kid 对应当前签名密钥。
	Keys []Key `json:",optional"`
}

// Key 是 OIDC 签名密钥文件。
//
// Path 指向 PEM 格式的 RSA 私钥，可用以下命令生成：
//
//	openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out data/security/oidc.pem
//	chmod 600 data/security/oidc.pem
type Key struct {
	KID  string `json:"kid"`
	Path string `json:"privateKeyFile"`
}

// ValidateConfig 校验 OIDC 配置；不读取文件，文件错误在 NewSigner 阶段返回。
func ValidateConfig(c Config) error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.Kid) == "" {
		return fmt.Errorf("oidc: kid 必填")
	}
	issuer := strings.TrimSpace(c.Issuer)
	if issuer == "" {
		return fmt.Errorf("oidc: issuer 必填")
	}
	parsed, err := url.Parse(issuer)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("oidc: issuer 必须是绝对 http/https 地址")
	}
	if parsed.Scheme != "https" && !isLocalhost(parsed.Hostname()) {
		return fmt.Errorf("oidc: issuer 必须使用 https（localhost 除外）")
	}
	keys := c.Keys
	if len(keys) == 0 {
		return fmt.Errorf("oidc: 启用时必须显式配置签名密钥")
	}
	found := false
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if strings.TrimSpace(key.KID) == "" || strings.TrimSpace(key.Path) == "" {
			return fmt.Errorf("oidc: 密钥 kid 和路径必填")
		}
		if _, exists := seen[key.KID]; exists {
			return fmt.Errorf("oidc: 密钥 kid %q 重复", key.KID)
		}
		seen[key.KID] = struct{}{}
		if key.KID == c.Kid {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("oidc: 当前 kid %q 未配置密钥", c.Kid)
	}
	return nil
}

// NewSigner 根据配置创建签名器；未启用时返回 nil。
func NewSigner(c Config) (*Signer, error) {
	if !c.Enabled {
		return nil, nil
	}
	if len(c.Keys) == 0 {
		return nil, fmt.Errorf("oidc: 启用时必须显式配置签名密钥")
	}
	return NewLoader(c.Kid, c.Issuer, c.Keys).Load()
}

// Loader 加载当前签名密钥和历史公钥。
type Loader struct {
	CurrentKID string
	Issuer     string
	Keys       []Key
}

// NewLoader 创建 OIDC 密钥加载器。
func NewLoader(currentKID, issuer string, keys []Key) *Loader {
	return &Loader{CurrentKID: currentKID, Issuer: issuer, Keys: keys}
}

// Signer 使用 RSA 私钥签发和发布 OIDC id_token。
type Signer struct {
	issuer  string
	current string
	keys    map[string]*rsa.PrivateKey
	order   []string
}

// Load 加载当前密钥和历史密钥；当前密钥不存在时生成开发密钥。
func (l Loader) Load() (*Signer, error) {
	if len(l.Keys) == 0 {
		return nil, fmt.Errorf("oidc: 至少需要一个密钥")
	}
	keys := make(map[string]*rsa.PrivateKey, len(l.Keys))
	order := make([]string, 0, len(l.Keys))
	var current *rsa.PrivateKey
	for _, item := range l.Keys {
		if strings.TrimSpace(item.KID) == "" || item.Path == "" {
			return nil, fmt.Errorf("oidc: 密钥 kid 和路径必填")
		}
		if _, exists := keys[item.KID]; exists {
			return nil, fmt.Errorf("oidc: 密钥 kid %q 重复", item.KID)
		}
		key, err := l.loadKey(item.Path, item.KID == l.CurrentKID)
		if err != nil {
			return nil, fmt.Errorf("oidc: 加载密钥 %q 失败: %w", item.KID, err)
		}
		keys[item.KID] = key
		order = append(order, item.KID)
		if item.KID == l.CurrentKID {
			current = key
		}
	}
	if current == nil {
		return nil, fmt.Errorf("oidc: 当前 kid %q 未配置密钥", l.CurrentKID)
	}
	return &Signer{issuer: strings.TrimRight(l.Issuer, "/"), current: l.CurrentKID, keys: keys, order: order}, nil
}

func (l Loader) loadKey(path string, generate bool) (*rsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if !generate || !os.IsNotExist(err) {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("创建密钥目录失败: %w", err)
		}
		key, genErr := rsa.GenerateKey(rand.Reader, 2048)
		if genErr != nil {
			return nil, fmt.Errorf("生成私钥失败: %w", genErr)
		}
		der, marshalErr := x509.MarshalPKCS8PrivateKey(key)
		if marshalErr != nil {
			return nil, fmt.Errorf("编码私钥失败: %w", marshalErr)
		}
		raw = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
		if writeErr := os.WriteFile(path, raw, 0o600); writeErr != nil {
			return nil, fmt.Errorf("写入私钥失败: %w", writeErr)
		}
		return key, nil
	}
	return l.parseKey(raw)
}

func (l Loader) parseKey(raw []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("私钥 PEM 格式错误")
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		if key, ok := parsed.(*rsa.PrivateKey); ok {
			return key, nil
		}
		return nil, fmt.Errorf("不是 RSA 私钥")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("不支持的私钥格式")
	}
	return key, nil
}

// Issuer 返回签发者。
func (s *Signer) Issuer() string { return s.issuer }

// Sign 使用当前密钥签发 RS256 JWT。
func (s *Signer) Sign(claims map[string]any) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": s.current})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	signingInput := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	sum := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.keys[s.current], crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signingInput + "." + enc.EncodeToString(signature), nil
}

// JWKS 返回当前和历史 RS256 公钥集合。
func (s *Signer) JWKS() (map[string]any, error) {
	keys := make([]map[string]any, 0, len(s.order))
	for _, kid := range s.order {
		key := s.keys[kid]
		keys = append(keys, map[string]any{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": kid,
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		})
	}
	return map[string]any{"keys": keys}, nil
}

// isLocalhost 报告 issuer 主机是否为本地开发地址。
func isLocalhost(host string) bool {
	return strings.EqualFold(host, "localhost") || host == "127.0.0.1" || host == "::1"
}
