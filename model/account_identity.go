package model

import "time"

// 账号身份提供方。
const (
	// IdentityProviderPasskey 是 WebAuthn Passkey。
	IdentityProviderPasskey = "passkey"
	// IdentityProviderGitHub 是 GitHub OAuth 登录。
	IdentityProviderGitHub = "github"
	// IdentityProviderGoogle 是 Google OAuth 登录。
	IdentityProviderGoogle = "google"
)

// AccountIdentity 是账号绑定的外部身份。
//
// Passkey 使用 credential ID 作为 ProviderSubject，CredentialJSON 保存
// go-webauthn 凭证；GitHub/Google 等 OAuth 登录使用对方用户 ID 作为
// ProviderSubject，CredentialJSON 为空，资料放 MetadataJSON。
type AccountIdentity struct {
	ID              int64      `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	AccountID       int64      `gorm:"not null;index;comment:账号 ID" json:"accountId"`
	Provider        string     `gorm:"size:32;not null;uniqueIndex:idx_identity_provider_subject;comment:身份提供方：passkey/github/google" json:"provider"`
	ProviderSubject string     `gorm:"size:512;not null;uniqueIndex:idx_identity_provider_subject;comment:提供方用户标识" json:"-"`
	Name            string     `gorm:"size:64;not null;comment:身份名称" json:"name"`
	CredentialJSON  string     `gorm:"type:text;comment:WebAuthn 凭证 JSON" json:"-"`
	MetadataJSON    string     `gorm:"type:text;comment:第三方身份资料 JSON" json:"-"`
	CreatedAt       time.Time  `gorm:"comment:创建时间" json:"createdAt"`
	LastUsedAt      *time.Time `gorm:"comment:最后使用时间" json:"lastUsedAt,omitempty"`
}

// TableName 返回账号身份表名。
func (AccountIdentity) TableName() string { return TableAccountIdentities }
