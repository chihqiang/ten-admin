package admin

import "chihqiang/ten-admin/core/tenui"

// CheckinOverviewPage 构建签到概览协议页面。
type CheckinOverviewPage struct{}

// Build 构建签到概览页面。
func (CheckinOverviewPage) Build() tenui.Page {
	return tenui.NewPage("签到概括").
		Permission("checkin:overview").
		DataSource("/checkin/overview").
		Layout(tenui.Card(
			tenui.Stats(
				tenui.Stat{Label: "今日签到", Field: "todayCount", Format: "number"},
				tenui.Stat{Label: "累计签到", Field: "totalCount", Format: "number"},
				tenui.Stat{Label: "签到用户", Field: "userCount", Format: "number"},
			),
			tenui.Section(
				tenui.NewGrid("/checkin/records").
					PageSize(20).
					Filter("keyword", "关键字", "search").
					Filter("startDate", "开始日期", "date").
					Filter("endDate", "结束日期", "date").
					ColumnFormat("userId", "用户 ID", "userId").
					Column("username", "用户").
					ColumnFormat("checkinDate", "签到日期", "date").
					ColumnFormat("streak", "连续天数", "number").
					ColumnFormat("createdAt", "签到时间", "datetime"),
			),
		)).
		Build()
}
