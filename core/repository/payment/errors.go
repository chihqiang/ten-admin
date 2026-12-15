package payment

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"
)

var (
	ErrInvalidToken              = rest.NewStatusError(http.StatusBadRequest, "支付链接无效")
	ErrTokenExpired              = rest.NewStatusError(http.StatusGone, "支付链接已过期")
	ErrIntentNotFound            = rest.NewStatusError(http.StatusNotFound, "支付单不存在")
	ErrIntentNotPayable          = rest.NewStatusError(http.StatusConflict, "支付单当前不可支付")
	ErrInvalidAmount             = rest.NewStatusError(http.StatusBadRequest, "支付金额不合法")
	ErrInvalidBiz                = rest.NewStatusError(http.StatusBadRequest, "支付业务参数不合法")
	ErrIdempotencyConflict       = rest.NewStatusError(http.StatusConflict, "幂等键已用于其他支付请求")
	ErrIntentConflict            = rest.NewStatusError(http.StatusConflict, "业务单已有金额或付款人不一致的支付意图")
	ErrPaymentServiceUnavailable = rest.NewStatusError(http.StatusServiceUnavailable, "支付服务暂不可用")
)

const (
	PayerTypeUser    int8 = 1
	PayerTypeAccount int8 = 2
)
