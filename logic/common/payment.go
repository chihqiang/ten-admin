package common

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"
)

var (
	// ErrInvalidToken 表示支付令牌无效。
	ErrInvalidToken = rest.NewStatusError(http.StatusBadRequest, "支付链接无效")
	// ErrTokenExpired 表示支付令牌已过期。
	ErrTokenExpired = rest.NewStatusError(http.StatusGone, "支付链接已过期")
	// ErrIntentNotFound 表示支付意图不存在。
	ErrIntentNotFound = rest.NewStatusError(http.StatusNotFound, "支付单不存在")
	// ErrIntentNotPayable 表示支付意图不可支付。
	ErrIntentNotPayable = rest.NewStatusError(http.StatusConflict, "支付单当前不可支付")
	// ErrInvalidAmount 表示金额不合法。
	ErrInvalidAmount = rest.NewStatusError(http.StatusBadRequest, "支付金额不合法")
	// ErrInvalidBiz 表示业务参数不合法。
	ErrInvalidBiz = rest.NewStatusError(http.StatusBadRequest, "支付业务参数不合法")
)

// 支付意图的付款人类型。
const (
	PayerTypeUser    int8 = 1
	PayerTypeAccount int8 = 2
)
