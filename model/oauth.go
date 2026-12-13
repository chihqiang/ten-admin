package model

import "time"

// OAuth 授权主体类型。
const (
	OAuthSubjectUser    = "user"
	OAuthSubjectAccount = "account"
)

// OAuthClient 是第三方 OAuth2 客户端。
type OAuthClient struct {
	ID       int64  `gorm:"primaryKey;comment:主键" json:"id"`
	ClientID string `gorm:"size:64;uniqueIndex;not null;comment:客户端 ID" json:"clientId"`
	Name     string `gorm:"size:128;not null;comment:客户端名称" json:"name"`
	// SecretHash 是 client_secret 的 SHA-256 摘要，公开客户端为空。
	SecretHash string `gorm:"size:64;comment:客户端密钥哈希" json:"-"`
	// SubjectTypes 是允许的授权主体类型，空格分隔：user / account。
	SubjectTypes string                   `gorm:"size:64;not null;default:user;comment:允许的主体类型" json:"subjectTypes"`
	PKCERequired bool                     `gorm:"not null;default:true;comment:是否强制 PKCE" json:"pkceRequired"`
	RedirectURIs []OAuthClientRedirectURI `gorm:"foreignKey:ClientID;references:ClientID" json:"redirectUris,omitempty"`
	GrantTypes   []OAuthClientGrantType   `gorm:"foreignKey:ClientID;references:ClientID" json:"grantTypes,omitempty"`
	Scopes       []OAuthClientScope       `gorm:"foreignKey:ClientID;references:ClientID" json:"scopes,omitempty"`
	Status       int8                     `gorm:"not null;default:1;index;comment:状态" json:"status"`
	CreatedAt    time.Time                `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt    time.Time                `gorm:"comment:更新时间" json:"updatedAt"`
}

// TableName 返回 OAuth 客户端表名。
func (OAuthClient) TableName() string { return TableOAuthClients }

// OAuthClientScope 是客户端允许申请的 scope。
type OAuthClientScope struct {
	ID        int64     `gorm:"primaryKey;comment:主键" json:"id"`
	ClientID  string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_client_scope,priority:1;comment:客户端 ID" json:"clientId"`
	Scope     string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_client_scope,priority:2;comment:scope" json:"scope"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回客户端 scope 关联表名。
func (OAuthClientScope) TableName() string { return TableOAuthClientScopes }

// OAuthClientRedirectURI 是客户端允许的回调地址，授权时精确匹配。
type OAuthClientRedirectURI struct {
	ID          int64     `gorm:"primaryKey;comment:主键" json:"id"`
	ClientID    string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_client_redirect,priority:1;comment:客户端 ID" json:"clientId"`
	RedirectURI string    `gorm:"size:512;not null;uniqueIndex:idx_oauth_client_redirect,priority:2;comment:回调地址" json:"redirectUri"`
	CreatedAt   time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回客户端回调地址表名。
func (OAuthClientRedirectURI) TableName() string { return TableOAuthClientRedirectURIs }

// OAuthClientGrantType 是客户端允许使用的 OAuth2 grant_type。
type OAuthClientGrantType struct {
	ID        int64     `gorm:"primaryKey;comment:主键" json:"id"`
	ClientID  string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_client_grant,priority:1;comment:客户端 ID" json:"clientId"`
	GrantType string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_client_grant,priority:2;comment:grant_type" json:"grantType"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回客户端 grant_type 关联表名。
func (OAuthClientGrantType) TableName() string { return TableOAuthClientGrantTypes }

// OAuthAuthorizationCode 是授权码。数据库只保存摘要。
type OAuthAuthorizationCode struct {
	ID       int64  `gorm:"primaryKey;comment:主键" json:"id"`
	CodeHash string `gorm:"size:64;uniqueIndex;not null;comment:授权码哈希" json:"-"`
	ClientID string `gorm:"size:64;not null;index;comment:客户端 ID" json:"clientId"`
	// SubjectType 是授权主体类型：user / account。
	SubjectType string `gorm:"size:16;not null;index;comment:主体类型" json:"subjectType"`
	// SubjectID 是用户 ID 或后台账号 ID。
	SubjectID           int64      `gorm:"not null;index;comment:主体 ID" json:"subjectId"`
	RedirectURI         string     `gorm:"size:512;not null;comment:回调地址" json:"redirectUri"`
	Scope               string     `gorm:"size:512;not null;comment:授权 scope" json:"scope"`
	CodeChallenge       string     `gorm:"size:128;comment:PKCE challenge" json:"-"`
	CodeChallengeMethod string     `gorm:"size:16;comment:PKCE 方法" json:"-"`
	Nonce               string     `gorm:"size:128;comment:OIDC nonce" json:"-"`
	SessionID           string     `gorm:"size:64;comment:OIDC sid" json:"-"`
	ExpiresAt           time.Time  `gorm:"not null;index;comment:过期时间" json:"expiresAt"`
	UsedAt              *time.Time `gorm:"index;comment:使用时间" json:"usedAt,omitempty"`
	CreatedAt           time.Time  `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回授权码表名。
func (OAuthAuthorizationCode) TableName() string { return TableOAuthAuthorizationCodes }

// OAuthConsent 是用户对客户端的授权同意记录。
type OAuthConsent struct {
	ID int64 `gorm:"primaryKey;comment:主键" json:"id"`
	// SubjectType 是授权主体类型：user / account。
	SubjectType string `gorm:"size:16;not null;uniqueIndex:idx_oauth_consent_subject_client,priority:1;comment:主体类型" json:"subjectType"`
	// SubjectID 是用户 ID 或后台账号 ID。
	SubjectID int64     `gorm:"not null;uniqueIndex:idx_oauth_consent_subject_client,priority:2;comment:主体 ID" json:"subjectId"`
	ClientID  string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_consent_subject_client,priority:3;comment:客户端 ID" json:"clientId"`
	Scope     string    `gorm:"size:512;not null;comment:同意的 scope" json:"scope"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// TableName 返回授权同意表名。
func (OAuthConsent) TableName() string { return TableOAuthConsents }

// OAuthAccessToken 是 OAuth2 访问令牌，数据库只保存摘要。
type OAuthAccessToken struct {
	ID        int64  `gorm:"primaryKey;comment:主键" json:"id"`
	TokenHash string `gorm:"size:64;uniqueIndex;not null;comment:令牌哈希" json:"-"`
	ClientID  string `gorm:"size:64;not null;index;comment:客户端 ID" json:"clientId"`
	// SubjectType 是授权主体类型：user / account。
	SubjectType string `gorm:"size:16;not null;index;comment:主体类型" json:"subjectType"`
	// SubjectID 是用户 ID 或后台账号 ID。
	SubjectID int64                   `gorm:"not null;index;comment:主体 ID" json:"subjectId"`
	Scopes    []OAuthAccessTokenScope `gorm:"foreignKey:AccessTokenID" json:"scopes,omitempty"`
	ExpiresAt time.Time               `gorm:"not null;index;comment:过期时间" json:"expiresAt"`
	RevokedAt *time.Time              `gorm:"index;comment:撤销时间" json:"revokedAt,omitempty"`
	CreatedAt time.Time               `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回访问令牌表名。
func (OAuthAccessToken) TableName() string { return TableOAuthAccessTokens }

// OAuthRefreshToken 是 OAuth2 刷新令牌，数据库只保存摘要。
type OAuthRefreshToken struct {
	ID        int64  `gorm:"primaryKey;comment:主键" json:"id"`
	TokenHash string `gorm:"size:64;uniqueIndex;not null;comment:令牌哈希" json:"-"`
	ClientID  string `gorm:"size:64;not null;index;comment:客户端 ID" json:"clientId"`
	// SubjectType 是授权主体类型：user / account。
	SubjectType string `gorm:"size:16;not null;index;comment:主体类型" json:"subjectType"`
	// SubjectID 是用户 ID 或后台账号 ID。
	SubjectID int64                    `gorm:"not null;index;comment:主体 ID" json:"subjectId"`
	Scopes    []OAuthRefreshTokenScope `gorm:"foreignKey:RefreshTokenID" json:"scopes,omitempty"`
	// FamilyID 用于刷新令牌重放时吊销整条令牌链。
	FamilyID string `gorm:"size:64;not null;index;comment:令牌族 ID" json:"-"`
	// FamilyExpiresAt 是刷新令牌族的绝对过期时间；轮换只延长单个令牌，不会延长整个族。
	FamilyExpiresAt time.Time  `gorm:"comment:令牌族绝对过期时间" json:"-"`
	ExpiresAt       time.Time  `gorm:"not null;index;comment:过期时间" json:"expiresAt"`
	RevokedAt       *time.Time `gorm:"index;comment:撤销时间" json:"revokedAt,omitempty"`
	RotatedAt       *time.Time `gorm:"index;comment:轮换时间" json:"rotatedAt,omitempty"`
	CreatedAt       time.Time  `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回刷新令牌表名。
func (OAuthRefreshToken) TableName() string { return TableOAuthRefreshTokens }

// OAuthAccessTokenScope 是访问令牌授予的 scope。
type OAuthAccessTokenScope struct {
	ID            int64     `gorm:"primaryKey;comment:主键" json:"id"`
	AccessTokenID int64     `gorm:"not null;uniqueIndex:idx_oauth_access_token_scope,priority:1;comment:访问令牌 ID" json:"accessTokenId"`
	Scope         string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_access_token_scope,priority:2;comment:scope" json:"scope"`
	CreatedAt     time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回访问令牌 scope 表名。
func (OAuthAccessTokenScope) TableName() string { return TableOAuthAccessTokenScopes }

// OAuthRefreshTokenScope 是刷新令牌授予的 scope。
type OAuthRefreshTokenScope struct {
	ID             int64     `gorm:"primaryKey;comment:主键" json:"id"`
	RefreshTokenID int64     `gorm:"not null;uniqueIndex:idx_oauth_refresh_token_scope,priority:1;comment:刷新令牌 ID" json:"refreshTokenId"`
	Scope          string    `gorm:"size:64;not null;uniqueIndex:idx_oauth_refresh_token_scope,priority:2;comment:scope" json:"scope"`
	CreatedAt      time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回刷新令牌 scope 表名。
func (OAuthRefreshTokenScope) TableName() string { return TableOAuthRefreshTokenScopes }
