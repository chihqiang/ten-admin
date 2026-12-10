package kit

import "time"

// SameUnixSecond 报告两个时间是否落在同一 Unix 秒。数据库可能截断秒以下
// 精度，比较密码修改时间时使用该函数。
func SameUnixSecond(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Unix() == b.Unix()
}
