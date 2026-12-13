package crypt

import "strconv"

// Envelope 是客户端提交的固定加密信封。
type Envelope struct {
	KID    string `json:"kid"`
	EncKey string `json:"encKey"`
	IV     string `json:"iv"`
	Data   string `json:"data"`
	TS     int64  `json:"ts"`
	Nonce  string `json:"nonce"`
}

// AAD 返回参与 AES-GCM 认证的附加数据。
//
// kid/ts/nonce 位于密文之外，必须绑定为 AAD；否则截获信封的人可以改写
// 时间戳和 nonce 后重放同一份密文，防重放与时钟校验将完全失效。
// 客户端必须使用完全相同的拼接格式。
func (e Envelope) AAD() []byte {
	return []byte(e.KID + "|" + strconv.FormatInt(e.TS, 10) + "|" + e.Nonce)
}

// PublicKey 是公钥接口返回的密钥信息。
type PublicKey struct {
	KID       string `json:"kid"`
	Alg       string `json:"alg"`
	PublicKey string `json:"publicKey"`
}

// KeyConfig 是一个 RSA 密钥版本的配置。
type KeyConfig struct {
	KID            string `json:"kid"`
	PrivateKeyFile string `json:"privateKeyFile"`
}
