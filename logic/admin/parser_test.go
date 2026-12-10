package admin

import (
	"context"
	"testing"

	"github.com/chihqiang/ten-go/rest/token"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/repository/authz"
)

// newTestParser 创建与 testJWT 密钥一致的 token 解析器。
func newTestParser(t *testing.T) *token.Parser {
	t.Helper()
	return token.NewParser(token.Config{Secret: testJWT().Secret})
}

// gormDB 是测试中使用的数据库句柄别名，避免测试文件重复导入 gorm。
type gormDB = gorm.DB

// newTestAuthorizer 创建不启用缓存的授权器，保证用例之间互不影响。
func newTestAuthorizer(t *testing.T, database *gormDB) *authz.Authorizer {
	t.Helper()
	return authz.New(context.Background(), database, []string{"admin"}, 0)
}
