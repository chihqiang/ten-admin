package kit

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIsPublicIP 验证内网、回环、链路本地地址都会被判定为非公网。
func TestIsPublicIP(t *testing.T) {
	for _, value := range []string{
		"127.0.0.1", "10.0.0.1", "192.168.1.1", "172.16.0.1",
		"169.254.169.254", "::1", "fc00::1", "fe80::1",
	} {
		assert.False(t, isPublicIP(net.ParseIP(value)), value)
	}
	for _, value := range []string{"1.1.1.1", "8.8.8.8", "2606:4700:4700::1111"} {
		assert.True(t, isPublicIP(net.ParseIP(value)), value)
	}
}

// TestPublicHTTPClientRejectsLoopback 验证拨号阶段会拒绝回环地址，
// 即使调用方漏掉了 CheckPublicHost 也拿不到内网响应。
func TestPublicHTTPClientRejectsLoopback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client := NewPublicHTTPClient(time.Second)
	response, err := client.Get(server.URL)
	if response != nil {
		_ = response.Body.Close()
	}
	require.Error(t, err, "拨号阶段必须拒绝回环地址")
}
