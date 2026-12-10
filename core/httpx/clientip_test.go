package httpx

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// request 构造带指定对端地址与请求头的请求。
func request(remoteAddr string, headers map[string]string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remoteAddr
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	return req
}

func TestDirectClientIgnoresForwardedHeaders(t *testing.T) {
	resolver, err := NewIPResolver(nil)
	require.NoError(t, err)

	req := request("203.0.113.9:1234", map[string]string{
		"X-Forwarded-For": "1.2.3.4",
		"X-Real-IP":       "1.2.3.4",
	})
	assert.Equal(t, "203.0.113.9", resolver.ClientIP(req), "不可信来源不应读取代理头")
}

func TestTrustedProxyUsesForwardedChain(t *testing.T) {
	resolver, err := NewIPResolver([]string{"127.0.0.1", "10.0.0.0/8"})
	require.NoError(t, err)

	req := request("127.0.0.1:443", map[string]string{
		"X-Forwarded-For": "198.51.100.7, 10.0.0.5",
	})
	assert.Equal(t, "198.51.100.7", resolver.ClientIP(req))
}

func TestForwardedChainSkipsSpoofedLeftmostEntry(t *testing.T) {
	resolver, err := NewIPResolver([]string{"10.0.0.0/8"})
	require.NoError(t, err)

	// 攻击者可以伪造最左侧内容，但可信代理会把真实地址追加到右侧。
	req := request("10.0.0.5:443", map[string]string{
		"X-Forwarded-For": "9.9.9.9, 198.51.100.7",
	})
	assert.Equal(t, "198.51.100.7", resolver.ClientIP(req))
}

func TestTrustedProxyWithoutForwardedFallsBackToRemote(t *testing.T) {
	resolver, err := NewIPResolver([]string{"127.0.0.1"})
	require.NoError(t, err)

	req := request("127.0.0.1:443", nil)
	assert.Equal(t, "127.0.0.1", resolver.ClientIP(req))

	req = request("127.0.0.1:443", map[string]string{"X-Real-IP": "198.51.100.8"})
	assert.Equal(t, "198.51.100.8", resolver.ClientIP(req))
}

func TestNilResolverAndInvalidHeaders(t *testing.T) {
	var resolver *IPResolver
	req := request("203.0.113.9:80", map[string]string{"X-Forwarded-For": "1.2.3.4"})
	assert.Equal(t, "203.0.113.9", resolver.ClientIP(req))

	trusted, err := NewIPResolver([]string{"10.0.0.1"})
	require.NoError(t, err)
	req = request("10.0.0.1:80", map[string]string{
		"X-Forwarded-For": "not-an-ip",
		"X-Real-IP":       "also-not-an-ip",
	})
	assert.Equal(t, "10.0.0.1", trusted.ClientIP(req), "非法头值应回退到对端地址")
}

func TestNewRejectsInvalidEntries(t *testing.T) {
	_, err := NewIPResolver([]string{"nope"})
	require.Error(t, err)

	_, err = NewIPResolver([]string{"10.0.0.0/99"})
	require.Error(t, err)

	_, err = NewIPResolver([]string{""})
	require.NoError(t, err, "空项应被忽略")
}

func TestParseIPv4AndIPv6(t *testing.T) {
	v4, err := ParseIPNet("192.0.2.1")
	require.NoError(t, err)
	assert.True(t, v4.Contains(netip.MustParseAddr("192.0.2.1")))
	assert.False(t, v4.Contains(netip.MustParseAddr("192.0.2.2")))

	v6, err := ParseIPNet("2001:db8::/32")
	require.NoError(t, err)
	assert.True(t, v6.Contains(netip.MustParseAddr("2001:db8::1")))
}
