package kit

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/chihqiang/ten-go/rest"
)

// nonPublicIPNets 是 Go 的 IsGlobalUnicast 仍视为公网、但不应作为外部抓取
// 目标的保留地址段：共享/CGNAT（含部分云元数据地址）、基准测试、文档与保留段。
var nonPublicIPNets = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("fe80::/10"),
}

// CheckPublicHost 检查主机名是否解析到公网地址，阻止 SSRF 访问本机或内网。
func CheckPublicHost(host string) error {
	if host == "" || strings.EqualFold(host, "localhost") {
		return rest.NewStatusError(http.StatusBadRequest, "不允许导入本地地址")
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return rest.NewStatusError(http.StatusBadRequest, "图片域名无法解析")
	}
	for _, ip := range ips {
		if !isPublicIP(ip) {
			return rest.NewStatusError(http.StatusBadRequest, "不允许导入内网地址")
		}
	}
	return nil
}

// isPublicIP 报告地址是否为可访问的公网单播地址。
func isPublicIP(ip net.IP) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	addr = addr.Unmap()
	for _, prefix := range nonPublicIPNets {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}
