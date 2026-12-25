package route

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/conf"
	"github.com/chihqiang/ten-go/core/orm"
	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/crypt"
	"chihqiang/ten-admin/svc"
	"chihqiang/ten-admin/task/register"
)

var testRequestPublicKey *rsa.PublicKey

// newTestServer 用内存 SQLite 装配完整服务并注册路由。
func newTestServer(t *testing.T) *rest.Server {
	t.Helper()
	return newTestServerWithConfig(t, false, nil)
}

// newTestServerWithAdminFlag 控制引导管理员是否必须首次登录改密。
func newTestServerWithAdminFlag(t *testing.T, mustChangePassword bool) *rest.Server {
	t.Helper()
	return newTestServerWithConfig(t, mustChangePassword, nil)
}

// newTestServerWithConfig 允许测试在装配前修改配置。
func newTestServerWithConfig(t *testing.T, mustChangePassword bool, mutate func(*config.Config)) *rest.Server {
	t.Helper()
	var cfg config.Config
	require.NoError(t, conf.FillDefault(&cfg))
	cfg.DB = orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:route_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	}
	cfg.JWT.Secret = "route-test-secret-at-least-32-bytes"
	cfg.JWT.Expire = time.Hour
	cfg.Admin.Username = "admin"
	cfg.Admin.Password = "admin123"
	cfg.Admin.MustChangePassword = mustChangePassword
	cfg.Storage.Driver = tenstorage.DriverLocal
	cfg.Storage.Local = &tenstorage.LocalConfig{RootDir: t.TempDir(), URL: "/uploads"}
	cfg.Storage.MaxSize = 1 << 20
	cfg.Storage.AllowedTypes = []string{"image/png", "image/jpeg"}
	cfg.Middlewares.Log.Enabled = false
	requestKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	requestKeyring, err := crypt.NewKeyring("route-test", map[string]*rsa.PrivateKey{"route-test": requestKey})
	require.NoError(t, err)
	cfg.RequestCrypt = crypt.Config{CurrentKID: "route-test", Keyring: requestKeyring}
	testRequestPublicKey = &requestKey.PublicKey
	if mutate != nil {
		mutate(&cfg)
	}

	core, err := svc.NewServiceContext(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(core.Close)
	server, err := rest.NewServer(cfg.Config)
	require.NoError(t, err)
	err = Register(server, core)
	require.NoError(t, err)
	register.NewSessionCleanup(core).Register()
	register.NewAuditCleanup(core).Register()
	register.NewAttachmentCleanup(core).Register()
	return server
}

// login 以引导管理员登录并返回 token。
func login(t *testing.T, server *rest.Server) string {
	t.Helper()
	return loginAs(t, server, "admin", "admin123")
}

// loginAs 以指定账号登录并返回 token。
func loginAs(t *testing.T, server *rest.Server, username, password string) string {
	t.Helper()
	body := fmt.Sprintf(`{"username":%q,"password":%q}`, username, password)
	if testRequestPublicKey != nil {
		body = encryptTestBody(t, body)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var response struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.NotEmpty(t, response.Data.Token)
	return response.Data.Token
}

// encryptTestBody 为登录/注册测试请求构造加密信封。
func encryptTestBody(t *testing.T, plain string) string {
	t.Helper()
	aesKey := make([]byte, 32)
	_, err := rand.Read(aesKey)
	require.NoError(t, err)
	iv := make([]byte, 12)
	_, err = rand.Read(iv)
	require.NoError(t, err)
	encKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, testRequestPublicKey, aesKey, nil)
	require.NoError(t, err)
	block, err := aes.NewCipher(aesKey)
	require.NoError(t, err)
	gcm, err := cipher.NewGCM(block)
	require.NoError(t, err)
	nonce := make([]byte, 8)
	_, err = rand.Read(nonce)
	require.NoError(t, err)
	item := crypt.Envelope{
		KID: "route-test", EncKey: base64.StdEncoding.EncodeToString(encKey),
		IV: base64.StdEncoding.EncodeToString(iv), TS: time.Now().Unix(), Nonce: fmt.Sprintf("%x", nonce),
	}
	sealed := gcm.Seal(nil, iv, []byte(plain), item.AAD())
	item.Data = base64.StdEncoding.EncodeToString(sealed)
	raw, err := json.Marshal(item)
	require.NoError(t, err)
	return string(raw)
}

// do 发送带认证的请求并返回响应。
func do(t *testing.T, server *rest.Server, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	if testRequestPublicKey != nil && body != "" &&
		(path == "/api/v1/user/auth/login" || path == "/api/v1/user/auth/register" ||
			path == "/api/v1/user/auth/refresh" || path == "/api/v1/auth/login" ||
			path == "/api/v1/auth/refresh") {
		body = encryptTestBody(t, body)
	}
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder
}

// TestOptionsRoutesAreNotCapturedByID 验证 /depts/options 不会被 /depts/{id} 吞掉。
func TestOptionsRoutesAreNotCapturedByID(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	for _, path := range []string{
		"/api/v1/depts/options",
		"/api/v1/roles/options",
		"/api/v1/permissions/options",
	} {
		recorder := do(t, server, http.MethodGet, path, token, "")
		assert.Equal(t, http.StatusOK, recorder.Code, "%s: %s", path, recorder.Body.String())
		assert.Contains(t, recorder.Body.String(), `"code":0`, path)
	}
}

// TestProfileUpdateRoute 验证个人资料编辑只改资料字段。
func TestProfileUpdateRoute(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	recorder := do(t, server, http.MethodPut, "/api/v1/auth/profile", token,
		`{"nickname":"新昵称","email":"me@example.com"}`)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	assert.Contains(t, recorder.Body.String(), `"nickname":"新昵称"`)
	assert.Contains(t, recorder.Body.String(), `"email":"me@example.com"`)

	profile := do(t, server, http.MethodGet, "/api/v1/auth/profile", token, "")
	require.Equal(t, http.StatusOK, profile.Code)
	assert.Contains(t, profile.Body.String(), `"nickname":"新昵称"`)

	// 邮箱格式错误应返回 400，且不改动数据。
	bad := do(t, server, http.MethodPut, "/api/v1/auth/profile", token, `{"email":"nope"}`)
	assert.Equal(t, http.StatusBadRequest, bad.Code, bad.Body.String())
}

// TestAccountListDeptFilterRoute 验证 deptId 与 includeChildDepts 参数可被解析。
func TestAccountListDeptFilterRoute(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	recorder := do(t, server, http.MethodGet,
		"/api/v1/accounts?deptId=1&includeChildDepts=true", token, "")
	assert.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	invalid := do(t, server, http.MethodGet, "/api/v1/accounts?deptId=abc", token, "")
	assert.Equal(t, http.StatusBadRequest, invalid.Code, invalid.Body.String())
}

// TestAuditAndSessionRoutes 覆盖审计日志、在线会话与强制下线/登出全部。
func TestAuditAndSessionRoutes(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	// 登录日志应包含本次成功登录。
	logins := do(t, server, http.MethodGet, "/api/v1/audit/logins?success=true", token, "")
	require.Equal(t, http.StatusOK, logins.Code, logins.Body.String())
	assert.Contains(t, logins.Body.String(), `"username":"admin"`)
	assert.Contains(t, logins.Body.String(), `"success":true`)

	// 写操作应写入操作日志。
	create := do(t, server, http.MethodPost, "/api/v1/accounts", token,
		`{"username":"audited","password":"audited123"}`)
	require.Equal(t, http.StatusCreated, create.Code, create.Body.String())

	operations := do(t, server, http.MethodGet, "/api/v1/audit/operations", token, "")
	require.Equal(t, http.StatusOK, operations.Code, operations.Body.String())
	assert.Contains(t, operations.Body.String(), `"action":"POST /api/v1/accounts"`)
	assert.Contains(t, operations.Body.String(), `"targetType":"account"`)
	assert.Contains(t, operations.Body.String(), `"status":201`)

	// 在线会话列表应能看到当前管理员。
	sessionsResponse := do(t, server, http.MethodGet, "/api/v1/sessions", token, "")
	require.Equal(t, http.StatusOK, sessionsResponse.Code, sessionsResponse.Body.String())
	var sessions struct {
		Data struct {
			List []struct {
				SessionID string `json:"sessionId"`
				Username  string `json:"username"`
			} `json:"list"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(sessionsResponse.Body.Bytes(), &sessions))
	var currentSID string
	for _, item := range sessions.Data.List {
		if item.Username == "admin" {
			currentSID = item.SessionID
			break
		}
	}
	require.NotEmpty(t, currentSID, "在线会话中应包含 admin")

	// 强制下线后旧 token 立即失效。
	revoke := do(t, server, http.MethodDelete, "/api/v1/sessions/"+currentSID, token, "")
	require.Equal(t, http.StatusOK, revoke.Code, revoke.Body.String())
	profile := do(t, server, http.MethodGet, "/api/v1/auth/profile", token, "")
	assert.Equal(t, http.StatusUnauthorized, profile.Code)

	// 重新登录后可以一次性登出全部会话。
	secondToken := login(t, server)
	logoutAll := do(t, server, http.MethodPost, "/api/v1/auth/logout-all", secondToken, "")
	require.Equal(t, http.StatusOK, logoutAll.Code, logoutAll.Body.String())
	profile = do(t, server, http.MethodGet, "/api/v1/auth/profile", secondToken, "")
	assert.Equal(t, http.StatusUnauthorized, profile.Code)
}

// TestDeptCreateRoute 验证部门创建接口已接入操作者上下文。
func TestDeptCreateRoute(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	created := do(t, server, http.MethodPost, "/api/v1/depts", token,
		`{"name":"研发部","sort":1}`)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	assert.Contains(t, created.Body.String(), `"name":"研发部"`)

	options := do(t, server, http.MethodGet, "/api/v1/depts/options", token, "")
	require.Equal(t, http.StatusOK, options.Code, options.Body.String())
	assert.Contains(t, options.Body.String(), "研发部")
}

// TestMustChangePasswordFlow 验证引导账号在改密前只能访问个人中心。
func TestMustChangePasswordFlow(t *testing.T) {
	server := newTestServerWithAdminFlag(t, true)
	token := login(t, server)

	accounts := do(t, server, http.MethodGet, "/api/v1/accounts", token, "")
	assert.Equal(t, http.StatusForbidden, accounts.Code, accounts.Body.String())
	assert.Contains(t, accounts.Body.String(), "请先修改密码")

	profile := do(t, server, http.MethodGet, "/api/v1/auth/profile", token, "")
	assert.Equal(t, http.StatusOK, profile.Code, profile.Body.String())

	changed := do(t, server, http.MethodPut, "/api/v1/auth/password", token,
		`{"oldPassword":"admin123","newPassword":"admin12345"}`)
	require.Equal(t, http.StatusOK, changed.Code, changed.Body.String())

	token = loginAs(t, server, "admin", "admin12345")
	accounts = do(t, server, http.MethodGet, "/api/v1/accounts", token, "")
	assert.Equal(t, http.StatusOK, accounts.Code, accounts.Body.String())
}

// TestRefreshTokenRoute 验证刷新令牌轮换与上一枚令牌失效。
func TestRefreshTokenRoute(t *testing.T) {
	server := newTestServer(t)

	loginBody := `{"username":"admin","password":"admin123"}`
	if testRequestPublicKey != nil {
		loginBody = encryptTestBody(t, loginBody)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login",
		strings.NewReader(loginBody))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())

	var loginResponse struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refreshToken"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &loginResponse))
	require.NotEmpty(t, loginResponse.Data.RefreshToken)

	refresh := do(t, server, http.MethodPost, "/api/v1/auth/refresh", loginResponse.Data.Token,
		fmt.Sprintf(`{"refreshToken":%q}`, loginResponse.Data.RefreshToken))
	require.Equal(t, http.StatusOK, refresh.Code, refresh.Body.String())

	var refreshResponse struct {
		Data struct {
			Token        string `json:"token"`
			RefreshToken string `json:"refreshToken"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(refresh.Body.Bytes(), &refreshResponse))
	require.NotEmpty(t, refreshResponse.Data.Token)
	assert.NotEqual(t, loginResponse.Data.RefreshToken, refreshResponse.Data.RefreshToken)

	profile := do(t, server, http.MethodGet, "/api/v1/auth/profile", refreshResponse.Data.Token, "")
	assert.Equal(t, http.StatusOK, profile.Code, profile.Body.String())

	reused := do(t, server, http.MethodPost, "/api/v1/auth/refresh", loginResponse.Data.Token,
		fmt.Sprintf(`{"refreshToken":%q}`, loginResponse.Data.RefreshToken))
	assert.Equal(t, http.StatusUnauthorized, reused.Code, reused.Body.String())
}

func attachmentUploadRequest(t *testing.T, token, filename string, content []byte) *http.Request {
	t.Helper()
	return attachmentUploadRequestTo(t, "/api/v1/attachments/upload", token, filename, content)
}

func attachmentUploadRequestTo(t *testing.T, target, token, filename string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	request := httptest.NewRequest(http.MethodPost, target, &body)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

// TestAttachmentUploadRoute 验证上传、附件记录、静态访问与类型/大小限制。
func TestAttachmentUploadRoute(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	// 1x1 PNG
	png, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	require.NoError(t, err)

	request := attachmentUploadRequest(t, token, "avatar.png", png)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())

	var uploaded struct {
		ID           int64  `json:"id"`
		Path         string `json:"path"`
		URL          string `json:"url"`
		Mime         string `json:"mime"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		Size         int64  `json:"size"`
		Hash         string `json:"hash"`
		Name         string `json:"name"`
		UploaderType int8   `json:"uploaderType"`
		UploaderID   int64  `json:"uploaderId"`
		UploaderName string `json:"uploaderName"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &uploaded))
	assert.NotZero(t, uploaded.ID)
	assert.Equal(t, "avatar.png", uploaded.Name)
	assert.Equal(t, "image/png", uploaded.Mime)
	assert.Equal(t, 1, uploaded.Width)
	assert.Equal(t, 1, uploaded.Height)
	assert.Equal(t, int64(len(png)), uploaded.Size)
	assert.NotEmpty(t, uploaded.Hash)
	assert.EqualValues(t, 1, uploaded.UploaderType)
	assert.NotZero(t, uploaded.UploaderID)
	assert.Equal(t, "admin", uploaded.UploaderName)
	assert.Equal(t, "/uploads/"+uploaded.Path, uploaded.URL)

	// 上传记录可查询。
	list := do(t, server, http.MethodGet, "/api/v1/attachments", token, "")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Contains(t, list.Body.String(), `"total":1`)
	assert.Contains(t, list.Body.String(), `"uploaderName":"admin"`)

	// 上传后的文件可以匿名静态访问。
	fileRequest := httptest.NewRequest(http.MethodGet, uploaded.URL, nil)
	fileRecorder := httptest.NewRecorder()
	server.ServeHTTP(fileRecorder, fileRequest)
	require.Equal(t, http.StatusOK, fileRecorder.Code)
	assert.Equal(t, png, fileRecorder.Body.Bytes())

	// 非图片类型被拒绝。
	bad := attachmentUploadRequest(t, token, "note.txt", []byte("hello"))
	badRecorder := httptest.NewRecorder()
	server.ServeHTTP(badRecorder, bad)
	assert.Equal(t, http.StatusBadRequest, badRecorder.Code)

	// 超过大小限制被拒绝。
	large := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A},
		bytes.Repeat([]byte("x"), (1<<20)+100)...)
	largeRequest := attachmentUploadRequest(t, token, "large.png", large)
	largeRecorder := httptest.NewRecorder()
	server.ServeHTTP(largeRecorder, largeRequest)
	assert.Equal(t, http.StatusRequestEntityTooLarge, largeRecorder.Code)

	// 删除记录后，静态文件也不可访问。
	deleted := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/attachments/%d", uploaded.ID), token, "")
	require.Equal(t, http.StatusOK, deleted.Code, deleted.Body.String())
	fileRecorder = httptest.NewRecorder()
	server.ServeHTTP(fileRecorder, httptest.NewRequest(http.MethodGet, uploaded.URL, nil))
	assert.Equal(t, http.StatusNotFound, fileRecorder.Code)
}

// TestTaskRoutes 覆盖任务创建、处理器列表、手动执行与执行历史。
func TestTaskRoutes(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	handlers := do(t, server, http.MethodGet, "/api/v1/tasks/handlers", token, "")
	require.Equal(t, http.StatusOK, handlers.Code, handlers.Body.String())
	assert.Contains(t, handlers.Body.String(), "session.cleanup")

	created := do(t, server, http.MethodPost, "/api/v1/tasks", token,
		`{"name":"清理会话","cronExpr":"@every 1h","handler":"session.cleanup"}`)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())

	var task struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &task))
	require.NotZero(t, task.ID)

	run := do(t, server, http.MethodPost,
		fmt.Sprintf("/api/v1/tasks/%d/run", task.ID), token, "")
	require.Equal(t, http.StatusOK, run.Code, run.Body.String())
	assert.Contains(t, run.Body.String(), `"status":"success"`)

	runs := do(t, server, http.MethodGet,
		fmt.Sprintf("/api/v1/tasks/%d/runs", task.ID), token, "")
	require.Equal(t, http.StatusOK, runs.Code, runs.Body.String())
	assert.Contains(t, runs.Body.String(), `"total":1`)
}

// TestAttachmentDedupe 验证相同内容秒传、记录共享与按引用删除存储对象。
func TestAttachmentDedupe(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	png, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	require.NoError(t, err)

	type uploadResult struct {
		ID           int64  `json:"id"`
		URL          string `json:"url"`
		Deduplicated bool   `json:"deduplicated"`
	}
	upload := func() uploadResult {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, attachmentUploadRequest(t, token, "avatar.png", png))
		require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
		var result uploadResult
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &result))
		return result
	}

	first := upload()
	second := upload()
	assert.NotEqual(t, first.ID, second.ID)
	assert.True(t, second.Deduplicated, "相同内容应命中秒传")
	assert.Equal(t, first.URL, second.URL)

	list := do(t, server, http.MethodGet, "/api/v1/attachments", token, "")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Contains(t, list.Body.String(), `"total":2`)

	// 删除第一条记录时，存储对象仍被第二条记录引用。
	deleted := do(t, server, http.MethodDelete, fmt.Sprintf("/api/v1/attachments/%d", first.ID), token, "")
	require.Equal(t, http.StatusOK, deleted.Code, deleted.Body.String())
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, first.URL, nil))
	assert.Equal(t, http.StatusOK, recorder.Code)

	deleted = do(t, server, http.MethodDelete, fmt.Sprintf("/api/v1/attachments/%d", second.ID), token, "")
	require.Equal(t, http.StatusOK, deleted.Code, deleted.Body.String())
	recorder = httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, first.URL, nil))
	assert.Equal(t, http.StatusNotFound, recorder.Code)
}

// TestDashboardRoutes 验证仪表盘、系统监控与导航入口。
func TestDashboardRoutes(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	summary := do(t, server, http.MethodGet, "/api/v1/dashboard", token, "")
	require.Equal(t, http.StatusOK, summary.Code, summary.Body.String())
	assert.Contains(t, summary.Body.String(), `"accounts"`)
	assert.Contains(t, summary.Body.String(), `"loginTrend"`)

	system := do(t, server, http.MethodGet, "/api/v1/dashboard/system", token, "")
	require.Equal(t, http.StatusOK, system.Code, system.Body.String())
	assert.Contains(t, system.Body.String(), `"goVersion"`)
	assert.Contains(t, system.Body.String(), `"storage":"local"`)

	profile := do(t, server, http.MethodGet, "/api/v1/auth/profile", token, "")
	require.Equal(t, http.StatusOK, profile.Code, profile.Body.String())
	assert.Contains(t, profile.Body.String(), `"super":true`)
}

// TestCaptchaRoutes 验证验证码开关、生成接口与登录拦截。
func TestCaptchaRoutes(t *testing.T) {
	server := newTestServerWithConfig(t, false, func(cfg *config.Config) {
		cfg.Security.Captcha.Enabled = true
		cfg.Security.Captcha.TTL = time.Minute
		cfg.Security.Captcha.Length = 4
	})

	captcha := do(t, server, http.MethodGet, "/api/v1/auth/captcha", "", "")
	require.Equal(t, http.StatusOK, captcha.Code, captcha.Body.String())
	var response struct {
		Data struct {
			ID    string `json:"captchaId"`
			Image string `json:"image"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(captcha.Body.Bytes(), &response))
	assert.NotEmpty(t, response.Data.ID)
	assert.Contains(t, response.Data.Image, "data:image/png;base64,")

	// 缺少验证码时登录被拒绝。
	missing := do(t, server, http.MethodPost, "/api/v1/auth/login", "",
		`{"username":"admin","password":"admin123"}`)
	assert.Equal(t, http.StatusBadRequest, missing.Code, missing.Body.String())

	wrong := do(t, server, http.MethodPost, "/api/v1/auth/login", "",
		`{"username":"admin","password":"admin123","captchaId":"`+response.Data.ID+`","captchaCode":"XXXX"}`)
	assert.Equal(t, http.StatusBadRequest, wrong.Code, wrong.Body.String())
}

// TestAccountListValidatesStatus 验证 status 只接受 0/1，其余取值返回 400。
func TestAccountListValidatesStatus(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	for _, raw := range []string{"2", "-1", "abc", "true"} {
		recorder := do(t, server, http.MethodGet, "/api/v1/accounts?status="+raw, token, "")
		assert.Equal(t, http.StatusBadRequest, recorder.Code, raw)
	}

	for _, raw := range []string{"0", "1"} {
		recorder := do(t, server, http.MethodGet, "/api/v1/accounts?status="+raw, token, "")
		assert.Equal(t, http.StatusOK, recorder.Code, raw)
	}
}

type permissionOptionResponse struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status int8   `json:"status"`
}

// fetchPermissionOptions 以指定账号读取角色配置页可选的权限目录。
func fetchPermissionOptions(t *testing.T, server *rest.Server, token string) []permissionOptionResponse {
	t.Helper()
	recorder := do(t, server, http.MethodGet, "/api/v1/permissions/options", token, "")
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var response struct {
		Data []permissionOptionResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	return response.Data
}

func permissionIDByCode(t *testing.T, server *rest.Server, token, code string) int64 {
	t.Helper()
	for _, item := range fetchPermissionOptions(t, server, token) {
		if item.Code == code {
			return item.ID
		}
	}
	t.Fatalf("权限 %s 不存在", code)
	return 0
}

func createRoleRoute(t *testing.T, server *rest.Server, token, code string, permissionIDs []int64) int64 {
	t.Helper()
	body := `{"code":"` + code + `","name":"` + code + `","dataScope":"self","permissionIds":` +
		formatInt64s(permissionIDs) + `}`
	recorder := do(t, server, http.MethodPost, "/api/v1/roles", token, body)
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
	var created struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &created))
	require.NotZero(t, created.ID)
	return created.ID
}

func createAdminAccountRoute(t *testing.T, server *rest.Server, token, username string, roleID int64) {
	t.Helper()
	body := `{"username":"` + username + `","password":"` + username + `123",` +
		`"mustChangePassword":false,"roleIds":[` + strconv.FormatInt(roleID, 10) + `]}`
	recorder := do(t, server, http.MethodPost, "/api/v1/accounts", token, body)
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
}

// TestPermissionManagementRoutes 验证权限目录、接口映射的后台维护与角色授权访问控制。
func TestPermissionManagementRoutes(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	// 超管可查看权限目录（含接口映射）。
	list := do(t, server, http.MethodGet, "/api/v1/permissions?page=1&size=100", adminToken, "")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Contains(t, list.Body.String(), "system:account:list")

	groups := do(t, server, http.MethodGet, "/api/v1/permission-groups", adminToken, "")
	require.Equal(t, http.StatusOK, groups.Code, groups.Body.String())
	assert.Contains(t, groups.Body.String(), "账号管理")
	var groupsBody struct {
		Data []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(groups.Body.Bytes(), &groupsBody))
	require.NotEmpty(t, groupsBody.Data)

	// 超管可管理权限分组。
	groupCreated := do(t, server, http.MethodPost, "/api/v1/permission-groups", adminToken,
		`{"name":"测试分组","sort":999}`)
	require.Equal(t, http.StatusCreated, groupCreated.Code, groupCreated.Body.String())
	var groupBody struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(groupCreated.Body.Bytes(), &groupBody))
	require.NotZero(t, groupBody.ID)
	groupUpdated := do(t, server, http.MethodPut,
		"/api/v1/permission-groups/"+strconv.FormatInt(groupBody.ID, 10), adminToken,
		`{"name":"测试分组2","sort":998}`)
	require.Equal(t, http.StatusOK, groupUpdated.Code, groupUpdated.Body.String())
	assert.Contains(t, groupUpdated.Body.String(), "测试分组2")
	groupDeleted := do(t, server, http.MethodDelete,
		"/api/v1/permission-groups/"+strconv.FormatInt(groupBody.ID, 10), adminToken, "")
	require.Equal(t, http.StatusOK, groupDeleted.Code, groupDeleted.Body.String())

	// 超管可创建、编辑、启停并删除自定义权限。
	createBody := fmt.Sprintf(`{"code":"custom:demo:list","name":"自定义权限","groupId":%d,"sort":999}`, groupsBody.Data[0].ID)
	created := do(t, server, http.MethodPost, "/api/v1/permissions", adminToken, createBody)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var createdBody struct {
		ID    int64 `json:"id"`
		Built bool  `json:"builtIn"`
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &createdBody))
	require.NotZero(t, createdBody.ID)
	assert.False(t, createdBody.Built)
	assert.Equal(t, groupsBody.Data[0].ID, createdBody.Group.ID)

	updated := do(t, server, http.MethodPut, "/api/v1/permissions/"+strconv.FormatInt(createdBody.ID, 10),
		adminToken, `{"name":"改名后的权限"}`)
	require.Equal(t, http.StatusOK, updated.Code, updated.Body.String())
	assert.Contains(t, updated.Body.String(), "改名后的权限")

	disabled := do(t, server, http.MethodPut,
		"/api/v1/permissions/"+strconv.FormatInt(createdBody.ID, 10)+"/status",
		adminToken, `{"status":0}`)
	require.Equal(t, http.StatusOK, disabled.Code, disabled.Body.String())
	assert.Contains(t, disabled.Body.String(), `"status":0`)

	// 内置权限不可编辑或删除。
	builtinID := permissionIDByCode(t, server, adminToken, "system:account:list")
	builtinEdit := do(t, server, http.MethodPut, "/api/v1/permissions/"+strconv.FormatInt(builtinID, 10),
		adminToken, `{"name":"篡改"}`)
	assert.Equal(t, http.StatusForbidden, builtinEdit.Code, builtinEdit.Body.String())
	builtinDelete := do(t, server, http.MethodDelete, "/api/v1/permissions/"+strconv.FormatInt(builtinID, 10),
		adminToken, "")
	assert.Equal(t, http.StatusForbidden, builtinDelete.Code, builtinDelete.Body.String())

	deleted := do(t, server, http.MethodDelete, "/api/v1/permissions/"+strconv.FormatInt(createdBody.ID, 10),
		adminToken, "")
	require.Equal(t, http.StatusOK, deleted.Code, deleted.Body.String())
}

// TestPermissionAssignmentRoutes 验证权限目录选项对角色分配权限开放，无权限账号被拒绝。
func TestPermissionAssignmentRoutes(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	assignPermissionID := permissionIDByCode(t, server, adminToken, "system:role:assign-permission")
	assignerRole := createRoleRoute(t, server, adminToken, "assigner", []int64{assignPermissionID})
	createAdminAccountRoute(t, server, adminToken, "assigner", assignerRole)
	assignerToken := loginAs(t, server, "assigner", "assigner123")

	options := fetchPermissionOptions(t, server, assignerToken)
	var codes []string
	for _, item := range options {
		codes = append(codes, item.Code)
	}
	assert.Equal(t, []string{"system:role:assign-permission"}, codes, "非超管只能看到自己拥有的权限")

	// 没有权限管理权限时被拒绝。
	deniedList := do(t, server, http.MethodGet, "/api/v1/permissions", assignerToken, "")
	assert.Equal(t, http.StatusForbidden, deniedList.Code, deniedList.Body.String())
	createDenied := do(t, server, http.MethodPost, "/api/v1/permissions", assignerToken,
		`{"code":"sneaky:demo:list","name":"越权"}`)
	assert.Equal(t, http.StatusForbidden, createDenied.Code, createDenied.Body.String())

	// 授予 system:permission:list 后可以查看权限目录与分组，但不能新增权限。
	permListID := permissionIDByCode(t, server, adminToken, "system:permission:list")
	permViewerRole := createRoleRoute(t, server, adminToken, "perm-viewer", []int64{permListID})
	createAdminAccountRoute(t, server, adminToken, "perm-viewer", permViewerRole)
	permViewerToken := loginAs(t, server, "perm-viewer", "perm-viewer123")
	permList := do(t, server, http.MethodGet, "/api/v1/permissions", permViewerToken, "")
	require.Equal(t, http.StatusOK, permList.Code, permList.Body.String())
	permGroups := do(t, server, http.MethodGet, "/api/v1/permission-groups", permViewerToken, "")
	require.Equal(t, http.StatusOK, permGroups.Code, permGroups.Body.String())
	permCreateDenied := do(t, server, http.MethodPost, "/api/v1/permissions", permViewerToken,
		`{"code":"sneaky:demo:list","name":"越权"}`)
	assert.Equal(t, http.StatusForbidden, permCreateDenied.Code, permCreateDenied.Body.String())
	groupCreateDenied := do(t, server, http.MethodPost, "/api/v1/permission-groups", permViewerToken,
		`{"name":"越权分组","sort":1}`)
	assert.Equal(t, http.StatusForbidden, groupCreateDenied.Code, groupCreateDenied.Body.String())

	groupCreateID := permissionIDByCode(t, server, adminToken, "system:permission-group:create")
	groupCreatorRole := createRoleRoute(t, server, adminToken, "group-creator", []int64{groupCreateID})
	createAdminAccountRoute(t, server, adminToken, "group-creator", groupCreatorRole)
	groupCreatorToken := loginAs(t, server, "group-creator", "group-creator123")
	groupCreated := do(t, server, http.MethodPost, "/api/v1/permission-groups", groupCreatorToken,
		`{"name":"普通账号分组","sort":1}`)
	require.Equal(t, http.StatusCreated, groupCreated.Code, groupCreated.Body.String())

	// 没有任何权限的账号连权限选项接口也被拒绝。
	viewerRole := createRoleRoute(t, server, adminToken, "viewer", nil)
	createAdminAccountRoute(t, server, adminToken, "viewer", viewerRole)
	viewerToken := loginAs(t, server, "viewer", "viewer123")
	denied := do(t, server, http.MethodGet, "/api/v1/permissions/options", viewerToken, "")
	assert.Equal(t, http.StatusForbidden, denied.Code, denied.Body.String())
}

// formatInt64s 把 ID 列表编码成 JSON 数组文本。
func formatInt64s(ids []int64) string {
	if len(ids) == 0 {
		return "[]"
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// TestUserManagementRoutes 验证用户与用户组的后台管理接口。
func TestUserManagementRoutes(t *testing.T) {
	server := newTestServer(t)
	token := login(t, server)

	groupResp := do(t, server, http.MethodPost, "/api/v1/user-groups", token,
		`{"name":"普通用户","sort":1}`)
	require.Equal(t, http.StatusCreated, groupResp.Code, groupResp.Body.String())
	var group struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(groupResp.Body.Bytes(), &group))
	require.NotZero(t, group.ID)

	userResp := do(t, server, http.MethodPost, "/api/v1/users", token,
		fmt.Sprintf(`{"username":"user001","password":"password123","groupId":%d}`, group.ID))
	require.Equal(t, http.StatusCreated, userResp.Code, userResp.Body.String())
	var user struct {
		ID       int64  `json:"id"`
		Password string `json:"password"`
	}
	require.NoError(t, json.Unmarshal(userResp.Body.Bytes(), &user))
	require.NotZero(t, user.ID)
	assert.Empty(t, user.Password)

	list := do(t, server, http.MethodGet, "/api/v1/users", token, "")
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())
	assert.Contains(t, list.Body.String(), "user001")

	status := do(t, server, http.MethodPut,
		fmt.Sprintf("/api/v1/users/%d/status", user.ID), token, `{"status":0}`)
	require.Equal(t, http.StatusOK, status.Code, status.Body.String())

	// 组下还有用户时不能删除。
	blocked := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/user-groups/%d", group.ID), token, "")
	assert.Equal(t, http.StatusConflict, blocked.Code, blocked.Body.String())

	deletedUser := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/users/%d", user.ID), token, "")
	require.Equal(t, http.StatusOK, deletedUser.Code, deletedUser.Body.String())

	deletedGroup := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/user-groups/%d", group.ID), token, "")
	require.Equal(t, http.StatusOK, deletedGroup.Code, deletedGroup.Body.String())
}

// TestUserAssetAdjustRoutes 验证后台资产调账接口（余额/积分）。
func TestUserAssetAdjustRoutes(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	userResp := do(t, server, http.MethodPost, "/api/v1/users", adminToken,
		`{"username":"asset-target","password":"password123"}`)
	require.Equal(t, http.StatusCreated, userResp.Code, userResp.Body.String())
	var createdUser struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(userResp.Body.Bytes(), &createdUser))
	require.NotZero(t, createdUser.ID)

	assetPath := fmt.Sprintf("/api/v1/users/%d/asset", createdUser.ID)
	assetsOf := func() (int64, int64) {
		t.Helper()
		recorder := do(t, server, http.MethodGet,
			fmt.Sprintf("/api/v1/users/%d", createdUser.ID), adminToken, "")
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		var response struct {
			Data struct {
				Balance int64 `json:"balance"`
				Points  int64 `json:"points"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
		return response.Data.Balance, response.Data.Points
	}

	balanceCredit := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"balance","amount":10000,"reason":"后台充值"}`)
	require.Equal(t, http.StatusOK, balanceCredit.Code, balanceCredit.Body.String())
	assert.Contains(t, balanceCredit.Body.String(), `"assetType":"balance"`)
	assert.Contains(t, balanceCredit.Body.String(), `"afterAmount":10000`)

	balanceDebit := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"balance","amount":-2500,"reason":"后台扣减"}`)
	require.Equal(t, http.StatusOK, balanceDebit.Code, balanceDebit.Body.String())
	assert.Contains(t, balanceDebit.Body.String(), `"afterAmount":7500`)
	assert.Contains(t, balanceDebit.Body.String(), `"changeAmount":-2500`)

	insufficientBalance := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"balance","amount":-999999,"reason":"余额不足"}`)
	assert.Equal(t, http.StatusConflict, insufficientBalance.Code, insufficientBalance.Body.String())
	assert.Contains(t, insufficientBalance.Body.String(), "余额不足")

	pointsCredit := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"points","amount":100,"reason":"积分补偿"}`)
	require.Equal(t, http.StatusOK, pointsCredit.Code, pointsCredit.Body.String())
	assert.Contains(t, pointsCredit.Body.String(), `"assetType":"points"`)
	assert.Contains(t, pointsCredit.Body.String(), `"afterAmount":100`)

	pointsDebit := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"points","amount":-30,"reason":"积分扣减"}`)
	require.Equal(t, http.StatusOK, pointsDebit.Code, pointsDebit.Body.String())
	assert.Contains(t, pointsDebit.Body.String(), `"afterAmount":70`)
	assert.Contains(t, pointsDebit.Body.String(), `"changeAmount":-30`)

	insufficientPoints := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"points","amount":-999,"reason":"积分不足"}`)
	assert.Equal(t, http.StatusConflict, insufficientPoints.Code, insufficientPoints.Body.String())
	assert.Contains(t, insufficientPoints.Body.String(), "积分不足")

	invalidAssetType := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"gold","amount":100,"reason":"测试"}`)
	assert.Equal(t, http.StatusBadRequest, invalidAssetType.Code, invalidAssetType.Body.String())

	invalidAmount := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"balance","amount":0,"reason":"测试"}`)
	assert.Equal(t, http.StatusBadRequest, invalidAmount.Code, invalidAmount.Body.String())

	missingReason := do(t, server, http.MethodPut, assetPath, adminToken,
		`{"assetType":"balance","amount":100}`)
	assert.Equal(t, http.StatusBadRequest, missingReason.Code, missingReason.Body.String())

	idempotentBody := `{"assetType":"balance","amount":500,"reason":"幂等测试","idempotencyKey":"adj-001"}`
	first := do(t, server, http.MethodPut, assetPath, adminToken, idempotentBody)
	require.Equal(t, http.StatusOK, first.Code, first.Body.String())
	second := do(t, server, http.MethodPut, assetPath, adminToken, idempotentBody)
	require.Equal(t, http.StatusOK, second.Code, second.Body.String())

	balance, points := assetsOf()
	assert.EqualValues(t, 8000, balance)
	assert.EqualValues(t, 70, points)

	balanceLogs := do(t, server, http.MethodGet,
		fmt.Sprintf("/api/v1/users/%d/asset-logs?assetType=2", createdUser.ID), adminToken, "")
	require.Equal(t, http.StatusOK, balanceLogs.Code, balanceLogs.Body.String())
	assert.Contains(t, balanceLogs.Body.String(), "后台充值")
	assert.Contains(t, balanceLogs.Body.String(), `"bizType":"admin_adjust"`)

	pointsLogs := do(t, server, http.MethodGet,
		fmt.Sprintf("/api/v1/users/%d/asset-logs?assetType=1", createdUser.ID), adminToken, "")
	require.Equal(t, http.StatusOK, pointsLogs.Code, pointsLogs.Body.String())
	assert.Contains(t, pointsLogs.Body.String(), "积分补偿")
}

// TestUserAssetAdjustPermission 验证资产调账权限码与角色授权。
func TestUserAssetAdjustPermission(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	// 超级管理员的 profile 需要标记 super，前端据此与后端一致地放行按钮。
	adminProfile := do(t, server, http.MethodGet, "/api/v1/auth/profile", adminToken, "")
	require.Equal(t, http.StatusOK, adminProfile.Code, adminProfile.Body.String())
	var adminProfileBody struct {
		Data struct {
			Super bool `json:"super"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(adminProfile.Body.Bytes(), &adminProfileBody))
	assert.True(t, adminProfileBody.Data.Super)

	userResp := do(t, server, http.MethodPost, "/api/v1/users", adminToken,
		`{"username":"asset-perm-target","password":"password123"}`)
	require.Equal(t, http.StatusCreated, userResp.Code, userResp.Body.String())
	var target struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(userResp.Body.Bytes(), &target))
	require.NotZero(t, target.ID)

	adjustPermissionID := permissionIDByCode(t, server, adminToken, "system:user:asset-adjust")

	// 只授予资产调账权限：接口放行。
	adjusterRole := createRoleRoute(t, server, adminToken, "asset-adjuster", []int64{adjustPermissionID})
	createAdminAccountRoute(t, server, adminToken, "asset-adjuster", adjusterRole)
	adjusterToken := loginAs(t, server, "asset-adjuster", "asset-adjuster123")
	granted := do(t, server, http.MethodPut,
		fmt.Sprintf("/api/v1/users/%d/asset", target.ID), adjusterToken,
		`{"assetType":"points","amount":100,"reason":"授权调账"}`)
	require.Equal(t, http.StatusOK, granted.Code, granted.Body.String())
	assert.Contains(t, granted.Body.String(), `"assetType":"points"`)
	assert.Contains(t, granted.Body.String(), `"afterAmount":100`)

	// 没有任何相关权限：接口拒绝。
	viewerRole := createRoleRoute(t, server, adminToken, "asset-viewer", nil)
	createAdminAccountRoute(t, server, adminToken, "asset-viewer", viewerRole)
	viewerToken := loginAs(t, server, "asset-viewer", "asset-viewer123")
	viewerProfile := do(t, server, http.MethodGet, "/api/v1/auth/profile", viewerToken, "")
	require.Equal(t, http.StatusOK, viewerProfile.Code, viewerProfile.Body.String())
	var viewerProfileBody struct {
		Data struct {
			Super bool `json:"super"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(viewerProfile.Body.Bytes(), &viewerProfileBody))
	assert.False(t, viewerProfileBody.Data.Super)

	denied := do(t, server, http.MethodPut,
		fmt.Sprintf("/api/v1/users/%d/asset", target.ID), viewerToken,
		`{"assetType":"points","amount":100,"reason":"越权调账"}`)
	assert.Equal(t, http.StatusForbidden, denied.Code, denied.Body.String())
}

// TestUserAttachmentUploadRoute 验证 C 端用户上传和后台附件隔离。
func TestUserAttachmentUploadRoute(t *testing.T) {
	server := newTestServer(t)
	adminToken := login(t, server)

	png, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	require.NoError(t, err)

	register := do(t, server, http.MethodPost, "/api/v1/user/auth/register", "",
		`{"username":"upload-user","password":"password123","nickname":"上传用户"}`)
	require.Equal(t, http.StatusOK, register.Code, register.Body.String())
	var registered struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(register.Body.Bytes(), &registered))

	loginResp := do(t, server, http.MethodPost, "/api/v1/user/auth/login", "",
		`{"username":"upload-user","password":"password123"}`)
	require.Equal(t, http.StatusOK, loginResp.Code, loginResp.Body.String())
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginResp.Body.Bytes(), &loginBody))
	userToken := loginBody.Data.Token

	request := attachmentUploadRequestTo(t, "/api/v1/attachments/upload", userToken, "avatar.png", png)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
	var uploaded struct {
		ID           int64  `json:"id"`
		UploaderType int8   `json:"uploaderType"`
		UploaderID   int64  `json:"uploaderId"`
		UploaderName string `json:"uploaderName"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &uploaded))
	assert.EqualValues(t, 2, uploaded.UploaderType)
	assert.Equal(t, registered.Data.ID, uploaded.UploaderID)
	assert.Equal(t, "upload-user", uploaded.UploaderName)

	adminList := do(t, server, http.MethodGet, "/api/v1/attachments", adminToken, "")
	require.Equal(t, http.StatusOK, adminList.Code, adminList.Body.String())
	assert.Contains(t, adminList.Body.String(), `"total":1`)
	assert.Contains(t, adminList.Body.String(), "上传用户")

	adminDelete := do(t, server, http.MethodDelete,
		fmt.Sprintf("/api/v1/attachments/%d", uploaded.ID), adminToken, "")
	require.Equal(t, http.StatusOK, adminDelete.Code, adminDelete.Body.String())
}
