package crypt

// 请求加密错误码。
const (
	CodeEnvelopeInvalid  = "ENVELOPE_INVALID"
	CodeUnknownKID       = "ENVELOPE_UNKNOWN_KID"
	CodeDecryptFailed    = "ENVELOPE_DECRYPT_FAILED"
	CodeClockSkew        = "ENVELOPE_CLOCK_SKEW"
	CodeNonceReplay      = "ENVELOPE_NONCE_REPLAY"
	CodeEnvelopeTooLarge = "ENVELOPE_TOO_LARGE"
)

// Error 是请求加密错误，Code 用于稳定错误响应。
type Error struct {
	Code    string
	Message string
}

// Error 实现 error。
func (e *Error) Error() string { return e.Message }
