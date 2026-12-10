package httpx

import (
	"fmt"
	"net/http"
	"net/netip"

	"github.com/chihqiang/ten-go/rest"
)

// IPResolver 按可信代理列表解析客户端 IP。零值表示不信任任何代理。
type IPResolver struct {
	trusted []netip.Prefix
}

// NewIPResolver 创建 Resolver。trusted 支持 IP 与 CIDR，空白项会被忽略。
func NewIPResolver(trusted []string) (*IPResolver, error) {
	prefixes, err := rest.ParseTrustedProxies(trusted)
	if err != nil {
		return nil, err
	}
	return &IPResolver{trusted: prefixes}, nil
}

// ClientIP 返回请求的真实客户端 IP。
func (r *IPResolver) ClientIP(req *http.Request) string {
	if r == nil || len(r.trusted) == 0 {
		return rest.ClientIP(req)
	}
	return rest.ClientIPTrusted(req, r.trusted)
}

// ParseIPNet 把单个 IP 或 CIDR 解析为可信代理网段。
func ParseIPNet(raw string) (netip.Prefix, error) {
	if raw == "" {
		return netip.Prefix{}, fmt.Errorf("clientip: 空的代理地址")
	}
	prefixes, err := rest.ParseTrustedProxies([]string{raw})
	if err != nil {
		return netip.Prefix{}, err
	}
	if len(prefixes) != 1 {
		return netip.Prefix{}, fmt.Errorf("clientip: 非法的代理地址 %q", raw)
	}
	return prefixes[0], nil
}
