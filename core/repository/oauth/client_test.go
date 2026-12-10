package oauth

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/database"
	"chihqiang/ten-admin/model"
)

func TestCreateClientWithScopes(t *testing.T) {
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:oauth_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	repository := NewClientRepository(db)
	client := &model.OAuthClient{
		ClientID: "demo", Name: "Demo",
		SubjectTypes: "user", PKCERequired: true, Status: model.StatusEnabled,
	}
	require.NoError(t, repository.CreateClient(context.Background(), client, []string{"http://localhost/callback", "http://localhost/callback"}, []string{"authorization_code", "refresh_token", "authorization_code"}, []string{"profile", "email", "profile"}))

	scopes, err := repository.GetClientScopes(context.Background(), "demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"email", "profile"}, scopes)
	uris, err := repository.GetClientRedirectURIs(context.Background(), "demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"http://localhost/callback"}, uris)
	grants, err := repository.GetClientGrantTypes(context.Background(), "demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"authorization_code", "refresh_token"}, grants)
}
