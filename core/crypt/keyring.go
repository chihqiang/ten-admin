package crypt

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
)

// Keyring 保存当前和历史 RSA 私钥，用于解密不同 kid 的请求。
type Keyring struct {
	current string
	keys    map[string]*rsa.PrivateKey
	order   []string
}

// KeyringLoader 从配置加载 RSA 密钥环。
type KeyringLoader struct {
	CurrentKID string
	Keys       []KeyConfig
}

// Load 加载并校验密钥环。
func (l KeyringLoader) Load() (*Keyring, error) {
	if len(l.Keys) == 0 {
		return nil, fmt.Errorf("crypt: 至少需要一个密钥")
	}
	keys := make(map[string]*rsa.PrivateKey, len(l.Keys))
	order := make([]string, 0, len(l.Keys))
	for _, cfg := range l.Keys {
		kid := strings.TrimSpace(cfg.KID)
		if kid == "" || cfg.PrivateKeyFile == "" {
			return nil, fmt.Errorf("crypt: 密钥 kid 和 privateKeyFile 必填")
		}
		if _, exists := keys[kid]; exists {
			return nil, fmt.Errorf("crypt: 密钥 kid %q 重复", kid)
		}
		raw, err := os.ReadFile(cfg.PrivateKeyFile)
		if err != nil {
			return nil, fmt.Errorf("crypt: 读取密钥 %q 失败: %w", kid, err)
		}
		key, err := l.parsePrivateKey(raw)
		if err != nil {
			return nil, fmt.Errorf("crypt: 解析密钥 %q 失败: %w", kid, err)
		}
		keys[kid] = key
		order = append(order, kid)
	}
	return l.newKeyring(l.CurrentKID, keys, order)
}

// NewKeyring 使用已有私钥创建 Keyring，主要用于测试和调用方自定义加载。
func NewKeyring(current string, keys map[string]*rsa.PrivateKey) (*Keyring, error) {
	order := make([]string, 0, len(keys))
	for kid := range keys {
		order = append(order, kid)
	}
	return KeyringLoader{}.newKeyring(current, keys, order)
}

func (KeyringLoader) newKeyring(current string, keys map[string]*rsa.PrivateKey, order []string) (*Keyring, error) {
	current = strings.TrimSpace(current)
	if current == "" {
		return nil, fmt.Errorf("crypt: currentKid 必填")
	}
	if _, ok := keys[current]; !ok {
		return nil, fmt.Errorf("crypt: currentKid %q 不存在", current)
	}
	return &Keyring{current: current, keys: keys, order: order}, nil
}

func (l KeyringLoader) parsePrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("私钥 PEM 格式错误")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("不是 RSA 私钥")
		}
		return rsaKey, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, fmt.Errorf("不支持的私钥格式")
}

// Current 返回当前密钥版本。
func (k *Keyring) Current() string { return k.current }

// PublicKeys 返回公钥列表，当前密钥排第一位。
func (k *Keyring) PublicKeys() []PublicKey {
	keys := make([]PublicKey, 0, len(k.order))
	order := make([]string, 0, len(k.order))
	order = append(order, k.current)
	for _, kid := range k.order {
		if kid != k.current {
			order = append(order, kid)
		}
	}
	for _, kid := range order {
		key := k.keys[kid]
		der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
		if err != nil {
			continue
		}
		keys = append(keys, PublicKey{
			KID:       kid,
			Alg:       "RSA-OAEP-256",
			PublicKey: string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})),
		})
	}
	return keys
}

func (k *Keyring) privateKey(kid string) (*rsa.PrivateKey, bool) {
	key, ok := k.keys[kid]
	return key, ok
}
