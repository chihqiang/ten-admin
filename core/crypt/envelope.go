package crypt

// Envelope 是客户端提交的固定加密信封。
type Envelope struct {
	KID    string `json:"kid"`
	EncKey string `json:"encKey"`
	IV     string `json:"iv"`
	Data   string `json:"data"`
	TS     int64  `json:"ts"`
	Nonce  string `json:"nonce"`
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
