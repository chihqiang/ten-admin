package task

import (
	"context"
	"strings"
)

// Func 是任务处理函数。params 是任务配置里的 JSON 字符串。
type Func func(ctx context.Context, params string) (string, error)

// HandlerInfo 是可供前端选择的任务处理器。
type HandlerInfo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// Handlers 保存可执行任务处理器。
type Handlers struct {
	handlers map[string]Func
	names    map[string]string
	order    []string
}

// NewHandlers 创建空的任务注册表。
func NewHandlers() *Handlers {
	return &Handlers{
		handlers: make(map[string]Func),
		names:    make(map[string]string),
	}
}

// Register 注册任务处理器；重复 key 会覆盖。
func (r *Handlers) Register(key, name string, fn Func) {
	key = strings.TrimSpace(key)
	if key == "" || fn == nil {
		return
	}
	if _, exists := r.handlers[key]; !exists {
		r.order = append(r.order, key)
	}
	r.handlers[key] = fn
	r.names[key] = name
}

// Get 返回处理器。
func (r *Handlers) Get(key string) (Func, bool) {
	fn, ok := r.handlers[key]
	return fn, ok
}

// Handlers 返回处理器列表，保持注册顺序。
func (r *Handlers) Handlers() []HandlerInfo {
	out := make([]HandlerInfo, 0, len(r.order))
	for _, key := range r.order {
		out = append(out, HandlerInfo{Key: key, Name: r.names[key]})
	}
	return out
}
