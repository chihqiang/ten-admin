package kit

import (
	"net"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
)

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
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
			ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
			return rest.NewStatusError(http.StatusBadRequest, "不允许导入内网地址")
		}
	}
	return nil
}
