package task

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"
)

var (
	// ErrNotFound 表示任务不存在。
	ErrNotFound = rest.NewStatusError(http.StatusNotFound, "任务不存在")
	// ErrHandlerUnknown 表示任务处理器未注册。
	ErrHandlerUnknown = rest.NewStatusError(http.StatusBadRequest, "任务处理器不存在")
	// ErrRunning 表示任务正在被其他实例或本次手动执行占用。
	ErrRunning = rest.NewStatusError(http.StatusConflict, "任务正在执行")
)
