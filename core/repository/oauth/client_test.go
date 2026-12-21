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

func TestUpdateClientReplacesAssociations(t *testing.T) {
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:oauth_update_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	ctx := context.Background()
	repository := NewClientRepository(db)
	client := &model.OAuthClient{
		ClientID: "demo", Name: "Demo",
		SubjectTypes: "account", PKCERequired: true, Status: model.StatusEnabled,
	}
	require.NoError(t, repository.CreateClient(ctx, client,
		[]string{"http://localhost:3000/admin/open/oauth"},
		[]string{"authorization_code"},
		[]string{"account:email", "account:profile", "openid"}))

	client.Name = "Demo 2"
	require.NoError(t, repository.UpdateClient(ctx, client,
		[]string{"http://localhost:3000/admin/open/oauth"},
		[]string{"authorization_code"},
		[]string{"account:email", "account:profile"}))

	updated, err := repository.GetClient(ctx, "demo")
	require.NoError(t, err)
	assert.Equal(t, "Demo 2", updated.Name)
	scopes, err := repository.GetClientScopes(ctx, "demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"account:email", "account:profile"}, scopes)
	uris, err := repository.GetClientRedirectURIs(ctx, "demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"http://localhost:3000/admin/open/oauth"}, uris)
	grants, err := repository.GetClientGrantTypes(ctx, "demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"authorization_code"}, grants)
}
