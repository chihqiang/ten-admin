package route

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserAssetAndCheckinRoutes(t *testing.T) {
	server := newTestServer(t)

	register := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"asset-member","password":"password123"}`)
	require.Equal(t, http.StatusOK, register.Code, register.Body.String())

	loginResp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"asset-member","password":"password123"}`)
	require.Equal(t, http.StatusOK, loginResp.Code, loginResp.Body.String())
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginBody))
	token := loginBody.Data.Token

	unauthorized := do(t, server, http.MethodGet, "/api/v1/user/assets/logs", "", "")
	assert.Equal(t, http.StatusUnauthorized, unauthorized.Code)

	status := do(t, server, http.MethodGet, "/api/v1/user/checkin/status", token, "")
	require.Equal(t, http.StatusOK, status.Code, status.Body.String())
	assert.Contains(t, status.Body.String(), `"checkedInToday":false`)

	checkin := do(t, server, http.MethodPost, "/api/v1/user/checkin/check-in", token, "")
	require.Equal(t, http.StatusOK, checkin.Code, checkin.Body.String())

	logs := do(t, server, http.MethodGet, "/api/v1/user/assets/logs", token, "")
	require.Equal(t, http.StatusOK, logs.Code, logs.Body.String())
	assert.Contains(t, logs.Body.String(), "每日签到")
	assert.Contains(t, logs.Body.String(), `"assetType":1`)

	adminToken := login(t, server)
	overview := do(t, server, http.MethodGet, "/api/v1/checkin/overview", adminToken, "")
	require.Equal(t, http.StatusOK, overview.Code, overview.Body.String())
	protocol := do(t, server, http.MethodGet, "/api/v1/checkin/ui/protocol", adminToken, "")
	require.Equal(t, http.StatusOK, protocol.Code, protocol.Body.String())
	assert.Contains(t, protocol.Body.String(), `"type":"stats"`)
	assert.Contains(t, protocol.Body.String(), `/checkin/overview`)
	assert.NotContains(t, protocol.Body.String(), `/checkin/admin/`)
	records := do(t, server, http.MethodGet, "/api/v1/checkin/records", adminToken, "")
	require.Equal(t, http.StatusOK, records.Code, records.Body.String())
}
