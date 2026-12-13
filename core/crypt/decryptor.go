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
	"time"
)

// Config 是请求加密配置。
type Config struct {
	CurrentKID string        `json:"currentKid"`
	Keys       []KeyConfig   `json:"keys"`
	ClockSkew  time.Duration `json:"clockSkew,default=1m"`
	NonceTTL   time.Duration `json:"nonceTTL,default=5m"`
	MaxBody    int64         `json:"maxBody,default=2097152"`
	// Keyring 和 Nonces 是运行时注入，不参与配置解析。
	Keyring *Keyring   `json:"-"`
	Nonces  NonceStore `json:"-"`
}

// Decryptor 负责信封解密、时间戳校验和 nonce 防重放。
type Decryptor struct {
	keyring   *Keyring
	nonces    NonceStore
	clockSkew time.Duration
	nonceTTL  time.Duration
	maxBody   int64
	now       func() time.Time
}

// NewDecryptor 创建请求解密器。
func NewDecryptor(cfg Config) (*Decryptor, error) {
	keyring := cfg.Keyring
	if keyring == nil {
		loaded, err := KeyringLoader{CurrentKID: cfg.CurrentKID, Keys: cfg.Keys}.Load()
		if err != nil {
			return nil, err
		}
		keyring = loaded
	}
	if cfg.ClockSkew <= 0 {
		cfg.ClockSkew = time.Minute
	}
	if cfg.NonceTTL <= 0 {
		cfg.NonceTTL = 5 * time.Minute
	}
	if cfg.MaxBody <= 0 {
		cfg.MaxBody = 2 << 20
	}
	nonces := cfg.Nonces
	if nonces == nil {
		nonces = NewMemoryNonceStore(context.Background(), cfg.NonceTTL)
	}
	return &Decryptor{
		keyring: keyring, nonces: nonces,
		clockSkew: cfg.ClockSkew, nonceTTL: cfg.NonceTTL, maxBody: cfg.MaxBody, now: time.Now,
	}, nil
}

// PublicKeys 返回当前和历史公钥。
func (s *Decryptor) PublicKeys() []PublicKey { return s.keyring.PublicKeys() }

// MaxBody 返回信封最大字节数。
func (s *Decryptor) MaxBody() int64 { return s.maxBody }

// 信封元数据的长度上限。nonce/kid 会作为缓存键和日志字段，必须限制长度，
// 避免匿名请求用超长字符串消耗内存或 Redis。
const (
	maxKIDLength   = 64
	maxNonceLength = 128
)

// Decrypt 校验并解密信封，返回业务 JSON 明文。
func (s *Decryptor) Decrypt(ctx context.Context, raw []byte) ([]byte, error) {
	if int64(len(raw)) > s.maxBody {
		return nil, &Error{Code: CodeEnvelopeTooLarge, Message: "加密请求体过大"}
	}
	var envelope Envelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, &Error{Code: CodeEnvelopeInvalid, Message: "加密信封格式错误"}
	}
	if strings.TrimSpace(envelope.KID) == "" || strings.TrimSpace(envelope.Nonce) == "" ||
		envelope.TS <= 0 || envelope.EncKey == "" || envelope.IV == "" || envelope.Data == "" {
		return nil, &Error{Code: CodeEnvelopeInvalid, Message: "加密信封字段不完整"}
	}
	if len(envelope.KID) > maxKIDLength || len(envelope.Nonce) > maxNonceLength {
		return nil, &Error{Code: CodeEnvelopeInvalid, Message: "加密信封字段过长"}
	}
	privateKey, ok := s.keyring.privateKey(envelope.KID)
	if !ok {
		return nil, &Error{Code: CodeUnknownKID, Message: "未知的密钥版本"}
	}
	if delta := s.now().Sub(time.Unix(envelope.TS, 0)); delta > s.clockSkew || delta < -s.clockSkew {
		return nil, &Error{Code: CodeClockSkew, Message: "请求时间戳超出允许范围"}
	}

	encKey, err := base64.StdEncoding.DecodeString(envelope.EncKey)
	if err != nil {
		return nil, &Error{Code: CodeEnvelopeInvalid, Message: "加密密钥格式错误"}
	}
	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, encKey, nil)
	if err != nil || len(aesKey) != 32 {
		return nil, &Error{Code: CodeDecryptFailed, Message: "请求解密失败"}
	}
	iv, err := base64.StdEncoding.DecodeString(envelope.IV)
	if err != nil || len(iv) != 12 {
		return nil, &Error{Code: CodeEnvelopeInvalid, Message: "IV 格式错误"}
	}
	data, err := base64.StdEncoding.DecodeString(envelope.Data)
	if err != nil {
		return nil, &Error{Code: CodeEnvelopeInvalid, Message: "密文格式错误"}
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, &Error{Code: CodeDecryptFailed, Message: "请求解密失败"}
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, &Error{Code: CodeDecryptFailed, Message: "请求解密失败"}
	}
	plain, err := gcm.Open(nil, iv, data, envelope.AAD())
	if err != nil {
		return nil, &Error{Code: CodeDecryptFailed, Message: "请求解密失败"}
	}

	// 只在 GCM 认证通过后登记 nonce：伪造信封不会消耗 nonce，也无法用超长
	// nonce 预占缓存。并发重放仍由 Use 的原子性兜住。
	used, err := s.nonces.Use(ctx, envelope.Nonce, s.nonceTTL)
	if err != nil {
		return nil, &Error{Code: CodeDecryptFailed, Message: "nonce 校验失败"}
	}
	if !used {
		return nil, &Error{Code: CodeNonceReplay, Message: "请求 nonce 已使用"}
	}
	return plain, nil
}
