package route

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
)

func TestUserRegisterRoute(t *testing.T) {
	server := newTestServer(t)

	// 注册不需要登录。
	register := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"member001","password":"password123","nickname":"会员001","email":"member001@example.com"}`)
	require.Equal(t, http.StatusOK, register.Code, register.Body.String())
	var registered struct {
		Data struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
			Nickname string `json:"nickname"`
			Email    string `json:"email"`
			Status   int8   `json:"status"`
			Password string `json:"password"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(register.Body.Bytes(), &registered))
	require.NotZero(t, registered.Data.ID)
	assert.Equal(t, "member001", registered.Data.Username)
	assert.Equal(t, "会员001", registered.Data.Nickname)
	assert.Equal(t, "member001@example.com", registered.Data.Email)
	assert.EqualValues(t, model.StatusEnabled, registered.Data.Status)
	assert.Empty(t, registered.Data.Password, "接口不应返回密码")

	// 注册后可以登录并访问个人资料。
	loginResp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"member001","password":"password123"}`)
	require.Equal(t, http.StatusOK, loginResp.Code, loginResp.Body.String())
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginBody))
	require.NotEmpty(t, loginBody.Data.Token)

	profile := do(t, server, http.MethodGet, "/api/v1/user/auth/profile", loginBody.Data.Token, "")
	require.Equal(t, http.StatusOK, profile.Code, profile.Body.String())
	assert.Contains(t, profile.Body.String(), "member001")

	// 不填昵称时默认使用用户名。
	defaultNickname := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"member002","password":"password123"}`)
	require.Equal(t, http.StatusOK, defaultNickname.Code, defaultNickname.Body.String())
	assert.Contains(t, defaultNickname.Body.String(), `"nickname":"member002"`)

	// 重复用户名。
	duplicate := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"member001","password":"password456"}`)
	assert.Equal(t, http.StatusConflict, duplicate.Code, duplicate.Body.String())
	assert.Contains(t, duplicate.Body.String(), "用户账号已存在")

	// 参数校验。
	shortPassword := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"member003","password":"1234567"}`)
	assert.Equal(t, http.StatusBadRequest, shortPassword.Code, shortPassword.Body.String())

	invalidEmail := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"member004","password":"password123","email":"not-an-email"}`)
	assert.Equal(t, http.StatusBadRequest, invalidEmail.Code, invalidEmail.Body.String())

	shortUsername := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"a","password":"password123"}`)
	assert.Equal(t, http.StatusBadRequest, shortUsername.Code, shortUsername.Body.String())
}

func TestUserRegisterRateLimit(t *testing.T) {
	server := newTestServerWithConfig(t, false, func(cfg *config.Config) {
		cfg.Security.Login.RateLimit = 2
		cfg.Security.Login.RateWindow = time.Minute
	})

	for i := 0; i < 2; i++ {
		body := fmt.Sprintf(`{"username":"rate-user-%d","password":"password123"}`, i)
		register := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "", body)
		require.Equal(t, http.StatusOK, register.Code, register.Body.String())
	}

	limited := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"rate-user-limited","password":"password123"}`)
	assert.Equal(t, http.StatusTooManyRequests, limited.Code, limited.Body.String())
	assert.Contains(t, limited.Body.String(), "注册请求过于频繁")
}

func TestUserAuthRoutes(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	groupResp := do(t, server, http.MethodPost, "/api/v1/user-groups", adminToken,
		`{"name":"普通用户"}`)
	require.Equal(t, http.StatusCreated, groupResp.Code, groupResp.Body.String())
	var group struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(groupResp.Body.Bytes(), &group))

	userResp := do(t, server, http.MethodPost, "/api/v1/users", adminToken,
		fmt.Sprintf(`{"username":"user-login","password":"password123","groupId":%d}`, group.ID))
	require.Equal(t, http.StatusCreated, userResp.Code, userResp.Body.String())
	var createdUser struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(userResp.Body.Bytes(), &createdUser))
	require.NotZero(t, createdUser.ID)

	loginResp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"user-login","password":"password123"}`)
	require.Equal(t, http.StatusOK, loginResp.Code, loginResp.Body.String())
	var loginBody struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refreshToken"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginBody))
	session := loginBody.Data
	require.NotEmpty(t, session.Token)
	require.NotEmpty(t, session.RefreshToken)

	sessionList := do(t, server, http.MethodGet, "/api/v1/user-sessions", adminToken, "")
	require.Equal(t, http.StatusOK, sessionList.Code, sessionList.Body.String())
	assert.Contains(t, sessionList.Body.String(), "user-login")

	profile := do(t, server, http.MethodGet, "/api/v1/user/auth/profile", session.Token, "")
	require.Equal(t, http.StatusOK, profile.Code, profile.Body.String())
	assert.Contains(t, profile.Body.String(), "user-login")

	// 后台 token 不能访问用户接口。
	adminProfile := do(t, server, http.MethodGet, "/api/v1/user/auth/profile", adminToken, "")
	assert.Equal(t, http.StatusUnauthorized, adminProfile.Code, adminProfile.Body.String())

	refresh := do(t, server, http.MethodPost, "/api/v1/user/auth/refresh", "",
		fmt.Sprintf(`{"refreshToken":%q}`, session.RefreshToken))
	require.Equal(t, http.StatusOK, refresh.Code, refresh.Body.String())
	var refreshBody struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refreshToken"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(refresh.Body.Bytes(), &refreshBody))
	refreshed := refreshBody.Data
	require.NotEmpty(t, refreshed.Token)

	logout := do(t, server, http.MethodPost, "/api/v1/user/auth/logout", refreshed.Token, "")
	require.Equal(t, http.StatusOK, logout.Code, logout.Body.String())

	afterLogout := do(t, server, http.MethodGet, "/api/v1/user/auth/profile", refreshed.Token, "")
	assert.Equal(t, http.StatusUnauthorized, afterLogout.Code, afterLogout.Body.String())

	// 禁用用户后不能登录，原会话也会被吊销。
	disabled := do(t, server, http.MethodPut,
		fmt.Sprintf("/api/v1/users/%d/status", createdUser.ID), adminToken, `{"status":0}`)
	require.Equal(t, http.StatusOK, disabled.Code, disabled.Body.String())
	disabledLogin := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"user-login","password":"password123"}`)
	assert.Equal(t, http.StatusForbidden, disabledLogin.Code, disabledLogin.Body.String())
}

func TestUserDeleteAccountRoute(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	userResp := do(t, server, http.MethodPost, "/api/v1/users", adminToken,
		`{"username":"user-delete","password":"password123"}`)
	require.Equal(t, http.StatusCreated, userResp.Code, userResp.Body.String())

	loginResp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"user-delete","password":"password123"}`)
	require.Equal(t, http.StatusOK, loginResp.Code, loginResp.Body.String())
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginBody))
	require.NotEmpty(t, loginBody.Data.Token)

	wrong := do(t, server, http.MethodDelete, "/api/v1/user/auth/account",
		loginBody.Data.Token, `{"password":"wrong-password"}`)
	assert.Equal(t, http.StatusBadRequest, wrong.Code, wrong.Body.String())

	deleted := do(t, server, http.MethodDelete, "/api/v1/user/auth/account",
		loginBody.Data.Token, `{"password":"password123"}`)
	require.Equal(t, http.StatusOK, deleted.Code, deleted.Body.String())

	profile := do(t, server, http.MethodGet, "/api/v1/user/auth/profile",
		loginBody.Data.Token, "")
	assert.Equal(t, http.StatusUnauthorized, profile.Code, profile.Body.String())

	loginAgain := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"user-delete","password":"password123"}`)
	assert.Equal(t, http.StatusUnauthorized, loginAgain.Code, loginAgain.Body.String())
}

func TestRegionRoutes(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	create := func(body string) *httptest.ResponseRecorder {
		return do(t, server, http.MethodPost, "/api/v1/system/regions", adminToken, body)
	}
	province := create(`{"code":"990000","parentCode":"0","name":"测试省","sort":1}`)
	require.Equal(t, http.StatusCreated, province.Code, province.Body.String())
	assert.Contains(t, province.Body.String(), `"level":1`)
	var provinceBody struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(province.Body.Bytes(), &provinceBody))

	city := create(`{"code":"990100","parentCode":"990000","name":"测试市","sort":1}`)
	require.Equal(t, http.StatusCreated, city.Code, city.Body.String())
	assert.Contains(t, city.Body.String(), `"level":2`)

	district := create(`{"code":"990101","parentCode":"990100","name":"测试区","sort":1}`)
	require.Equal(t, http.StatusCreated, district.Code, district.Body.String())
	assert.Contains(t, district.Body.String(), `"level":3`)

	tree := do(t, server, http.MethodGet, "/api/v1/system/regions", adminToken, "")
	require.Equal(t, http.StatusOK, tree.Code, tree.Body.String())
	assert.Contains(t, tree.Body.String(), "测试区")

	// C 端登录后可以按层级加载。
	register := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"region-member","password":"password123"}`)
	require.Equal(t, http.StatusOK, register.Code, register.Body.String())
	userLogin := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"region-member","password":"password123"}`)
	require.Equal(t, http.StatusOK, userLogin.Code, userLogin.Body.String())
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(userLogin.Body.Bytes(), &loginBody))
	require.NotEmpty(t, loginBody.Data.Token)

	provinces := do(t, server, http.MethodGet, "/api/v1/regions?parentCode=0", loginBody.Data.Token, "")
	require.Equal(t, http.StatusOK, provinces.Code, provinces.Body.String())
	assert.Contains(t, provinces.Body.String(), "测试省")
	cities := do(t, server, http.MethodGet, "/api/v1/regions?parentCode=990000", loginBody.Data.Token, "")
	require.Equal(t, http.StatusOK, cities.Code, cities.Body.String())
	assert.Contains(t, cities.Body.String(), "测试市")

	// 有下级不能删除。
	deleted := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/system/regions/%d", provinceBody.ID), adminToken, "")
	assert.Equal(t, http.StatusConflict, deleted.Code, deleted.Body.String())

	// 区县可以删除；省级在子级删除后仍保留。
	var districtBody struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(district.Body.Bytes(), &districtBody))
	removed := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/system/regions/%d", districtBody.ID), adminToken, "")
	require.Equal(t, http.StatusOK, removed.Code, removed.Body.String())
}

func TestUserAddressRoutes(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	for _, body := range []string{
		`{"code":"990000","parentCode":"0","name":"测试省","sort":1}`,
		`{"code":"990100","parentCode":"990000","name":"测试市","sort":1}`,
		`{"code":"990101","parentCode":"990100","name":"测试区","sort":1}`,
	} {
		created := do(t, server, http.MethodPost, "/api/v1/system/regions", adminToken, body)
		require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	}

	register := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"address-member","password":"password123"}`)
	require.Equal(t, http.StatusOK, register.Code, register.Body.String())
	loginResp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"address-member","password":"password123"}`)
	require.Equal(t, http.StatusOK, loginResp.Code, loginResp.Body.String())
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginBody))
	token := loginBody.Data.Token

	body := `{
		"receiver":"张三","phone":"13800000000",
		"provinceCode":"990000","cityCode":"990100","districtCode":"990101",
		"detail":"某街道 1 号","postalCode":"100000"
	}`
	created := do(t, server, http.MethodPost, "/api/v1/user/addresses", token, body)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	assert.Contains(t, created.Body.String(), `"province":"测试省"`)
	assert.Contains(t, created.Body.String(), `"district":"测试区"`)
	assert.Contains(t, created.Body.String(), `"isDefault":true`)

	var address struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &address))

	list := do(t, server, http.MethodGet, "/api/v1/user/addresses", token, "")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Contains(t, list.Body.String(), "某街道 1 号")

	updated := do(t, server, http.MethodPut,
		fmt.Sprintf("/api/v1/user/addresses/%d", address.ID), token,
		`{"receiver":"李四","phone":"13900000000","provinceCode":"990000","cityCode":"990100","districtCode":"990101","detail":"新地址 2 号"}`)
	require.Equal(t, http.StatusOK, updated.Code, updated.Body.String())
	assert.Contains(t, updated.Body.String(), `"receiver":"李四"`)

	defaulted := do(t, server, http.MethodPut,
		fmt.Sprintf("/api/v1/user/addresses/%d/default", address.ID), token, "")
	require.Equal(t, http.StatusOK, defaulted.Code, defaulted.Body.String())

	// 另一个用户不能读取该地址。
	registerOther := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"address-other","password":"password123"}`)
	require.Equal(t, http.StatusOK, registerOther.Code, registerOther.Body.String())
	otherLogin := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"address-other","password":"password123"}`)
	require.Equal(t, http.StatusOK, otherLogin.Code, otherLogin.Body.String())
	var otherBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(otherLogin.Body.Bytes(), &otherBody))
	forbidden := do(t, server, http.MethodGet,
		fmt.Sprintf("/api/v1/user/addresses/%d", address.ID), otherBody.Data.Token, "")
	assert.Equal(t, http.StatusNotFound, forbidden.Code, forbidden.Body.String())

	deleted := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/user/addresses/%d", address.ID), token, "")
	require.Equal(t, http.StatusOK, deleted.Code, deleted.Body.String())
}

// TestUserLoginFailureLock 验证 C 端登录连续失败会锁定账号，且不波及其他用户。
func TestUserLoginFailureLock(t *testing.T) {
	server := newTestServerWithConfig(t, false, func(cfg *config.Config) {
		cfg.Security.Login = config.LoginSecurity{
			MaxFailures: 3, LockDuration: time.Minute,
			RateLimit: 100, RateWindow: time.Minute,
		}
	})

	for _, username := range []string{"lock-user", "other-user"} {
		resp := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
			fmt.Sprintf(`{"username":%q,"password":"password123"}`, username))
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	}

	for i := 0; i < 3; i++ {
		resp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
			`{"username":"lock-user","password":"wrong-password"}`)
		require.Equal(t, http.StatusUnauthorized, resp.Code, resp.Body.String())
	}

	locked := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"lock-user","password":"password123"}`)
	require.Equal(t, http.StatusTooManyRequests, locked.Code, locked.Body.String())
	assert.Contains(t, locked.Body.String(), "登录失败次数过多")

	// 失败记录按用户隔离，其他用户仍可正常登录。
	other := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"other-user","password":"password123"}`)
	require.Equal(t, http.StatusOK, other.Code, other.Body.String())
}
