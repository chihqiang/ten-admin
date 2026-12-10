package kit

import (
	"mime"
	"strings"
)

// AllowedMimeTypes 把配置的 MIME 列表转换为 MIME -> 扩展名映射。
func AllowedMimeTypes(configured []string) map[string]string {
	known := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}
	if len(configured) == 0 {
		return known
	}
	allowed := make(map[string]string, len(configured))
	for _, raw := range configured {
		contentType := strings.ToLower(strings.TrimSpace(raw))
		if ext, ok := known[contentType]; ok {
			allowed[contentType] = ext
			continue
		}
		if exts, err := mime.ExtensionsByType(contentType); err == nil && len(exts) > 0 {
			allowed[contentType] = exts[0]
		}
	}
	if len(allowed) == 0 {
		return known
	}
	return allowed
}
