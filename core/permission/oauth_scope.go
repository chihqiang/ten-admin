package permission

// OAuth2 / OIDC scope 常量。
const (
	OAuthScopeOpenID         = "openid"
	OAuthScopeAccountProfile = "account:profile"
	OAuthScopeAccountEmail   = "account:email"
	OAuthScopeProfile        = "profile"
	OAuthScopeEmail          = "email"
	OAuthScopePhone          = "phone"
	OAuthScopeCheckin        = "checkin"
	OAuthScopeAssetsRead     = "assets:read"
	OAuthScopeAddressesRead  = "addresses:read"
	OAuthScopeAddressesWrite = "addresses:write"
)

// OAuthClaimSource 是 claim 取值来源。
type OAuthClaimSource string

const (
	OAuthClaimSourceUsername OAuthClaimSource = "username"
	OAuthClaimSourceNickname OAuthClaimSource = "nickname"
	OAuthClaimSourceEmail    OAuthClaimSource = "email"
	OAuthClaimSourcePhone    OAuthClaimSource = "phone"
)

// OAuthClaim 描述 scope 对应的 OIDC claim。
type OAuthClaim struct {
	Claim  string
	Source OAuthClaimSource
}

// OAuthScopeDefinition 是内置 OAuth scope 定义。
type OAuthScopeDefinition struct {
	Scope    string
	Subjects []string
	Claims   []OAuthClaim
}

var oauthScopeDefinitions = []OAuthScopeDefinition{
	{Scope: OAuthScopeOpenID, Subjects: []string{"account", "user"}},
	{Scope: OAuthScopeAccountProfile, Subjects: []string{"account"}, Claims: []OAuthClaim{
		{Claim: "preferred_username", Source: OAuthClaimSourceUsername},
		{Claim: "name", Source: OAuthClaimSourceNickname},
	}},
	{Scope: OAuthScopeAccountEmail, Subjects: []string{"account"}, Claims: []OAuthClaim{
		{Claim: "email", Source: OAuthClaimSourceEmail},
	}},
	{Scope: OAuthScopeProfile, Subjects: []string{"user"}, Claims: []OAuthClaim{
		{Claim: "preferred_username", Source: OAuthClaimSourceUsername},
		{Claim: "name", Source: OAuthClaimSourceNickname},
	}},
	{Scope: OAuthScopeEmail, Subjects: []string{"user"}, Claims: []OAuthClaim{
		{Claim: "email", Source: OAuthClaimSourceEmail},
	}},
	{Scope: OAuthScopePhone, Subjects: []string{"user"}, Claims: []OAuthClaim{
		{Claim: "phone_number", Source: OAuthClaimSourcePhone},
	}},
	{Scope: OAuthScopeCheckin, Subjects: []string{"user"}},
	{Scope: OAuthScopeAssetsRead, Subjects: []string{"user"}},
	{Scope: OAuthScopeAddressesRead, Subjects: []string{"user"}},
	{Scope: OAuthScopeAddressesWrite, Subjects: []string{"user"}},
}

// OAuthScopesForSubject 返回主体可用的 scope。
func OAuthScopesForSubject(subjectType string) []string {
	scopes := make([]string, 0)
	for _, definition := range oauthScopeDefinitions {
		if containsSubject(definition.Subjects, subjectType) {
			scopes = append(scopes, definition.Scope)
		}
	}
	return scopes
}

// OAuthScopesForSubjects 返回多个主体 scope 的并集。
func OAuthScopesForSubjects(subjectTypes []string) []string {
	seen := make(map[string]struct{})
	scopes := make([]string, 0)
	for _, subject := range subjectTypes {
		for _, scope := range OAuthScopesForSubject(subject) {
			if _, ok := seen[scope]; ok {
				continue
			}
			seen[scope] = struct{}{}
			scopes = append(scopes, scope)
		}
	}
	return scopes
}

// OAuthAllScopes 返回全部内置 scope。
func OAuthAllScopes() []string {
	scopes := make([]string, 0, len(oauthScopeDefinitions))
	for _, definition := range oauthScopeDefinitions {
		scopes = append(scopes, definition.Scope)
	}
	return scopes
}

// OAuthAllClaims 返回全部内置 claim 名称。
func OAuthAllClaims() []string {
	seen := make(map[string]struct{})
	claims := make([]string, 0)
	for _, definition := range oauthScopeDefinitions {
		for _, claim := range definition.Claims {
			if _, ok := seen[claim.Claim]; ok {
				continue
			}
			seen[claim.Claim] = struct{}{}
			claims = append(claims, claim.Claim)
		}
	}
	return claims
}

// OAuthScopeAllowed 判断 scope 是否允许指定主体。
func OAuthScopeAllowed(subjectTypes []string, scope string) bool {
	for _, definition := range oauthScopeDefinitions {
		if definition.Scope != scope {
			continue
		}
		for _, subject := range subjectTypes {
			if containsSubject(definition.Subjects, subject) {
				return true
			}
		}
	}
	return false
}

// OAuthClaimsFor 返回主体和 scope 对应的 claim，重复 claim 只保留一次。
func OAuthClaimsFor(subjectType string, scopes []string) []OAuthClaim {
	requested := make(map[string]struct{}, len(scopes))
	for _, scope := range scopes {
		requested[scope] = struct{}{}
	}
	seen := make(map[string]struct{})
	claims := make([]OAuthClaim, 0)
	for _, definition := range oauthScopeDefinitions {
		if _, ok := requested[definition.Scope]; !ok || !containsSubject(definition.Subjects, subjectType) {
			continue
		}
		for _, claim := range definition.Claims {
			if _, ok := seen[claim.Claim]; ok {
				continue
			}
			seen[claim.Claim] = struct{}{}
			claims = append(claims, claim)
		}
	}
	return claims
}

func containsSubject(subjects []string, subject string) bool {
	for _, item := range subjects {
		if item == subject {
			return true
		}
	}
	return false
}
