package kit

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// NewPublicHTTPClient 创建只访问公网地址的 HTTP 客户端。
//
// 普通做法的“先解析检查、再交给 http.Client 请求”存在 DNS rebinding 窗口：
// 两次解析可能得到不同地址。这里在拨号阶段重新解析，只连接校验通过的 IP，
// 并从校验结果直接建立连接，不再给第二次解析留下机会。
func NewPublicHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	transport := &http.Transport{
		// 不使用环境变量代理，避免目标地址被代理改写到内网。
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil || len(ips) == 0 {
				return nil, fmt.Errorf("kit: 解析主机 %q 失败: %w", host, err)
			}
			var lastErr error
			for _, item := range ips {
				if !isPublicIP(item.IP) {
					lastErr = fmt.Errorf("kit: 拒绝访问内网地址 %s", item.IP)
					continue
				}
				conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(item.IP.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			return nil, lastErr
		},
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2: true,
		IdleConnTimeout:   30 * time.Second,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("kit: 重定向次数过多")
			}
			return CheckPublicHost(req.URL.Hostname())
		},
	}
}
