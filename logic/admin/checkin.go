package admin

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrCheckinInvalidDate 表示日期格式不合法。
	ErrCheckinInvalidDate = rest.NewStatusError(http.StatusBadRequest, "日期格式应为 YYYY-MM-DD")
)

// CheckinOverview 是后台签到概览。
type CheckinOverview struct {
	TodayCount int64 `json:"todayCount"`
	TotalCount int64 `json:"totalCount"`
	UserCount  int64 `json:"userCount"`
}

// CheckinRecordsQuery 是后台签到记录查询条件。
type CheckinRecordsQuery struct {
	Page      int
	Size      int
	Keyword   string
	UserID    int64
	StartDate string
	EndDate   string
}

// CheckinLogic 封装后台签到概览与记录查询。
type CheckinLogic struct {
	db  *gorm.DB
	now func() time.Time
}

// NewCheckinLogic 创建后台签到逻辑。
func NewCheckinLogic(core *svc.ServiceContext) *CheckinLogic {
	return &CheckinLogic{db: core.DB, now: time.Now}
}

func (l *CheckinLogic) today() string { return l.now().Format("2006-01-02") }

// Overview 返回后台签到概览。
func (l *CheckinLogic) Overview(ctx context.Context) (*CheckinOverview, error) {
	today := l.today()
	var result CheckinOverview
	if err := l.db.WithContext(ctx).Model(&model.CheckinRecord{}).Where("checkin_date = ?", today).
		Count(&result.TodayCount).Error; err != nil {
		return nil, fmt.Errorf("checkin: 统计今日签到失败: %w", err)
	}
	if err := l.db.WithContext(ctx).Model(&model.CheckinRecord{}).Count(&result.TotalCount).Error; err != nil {
		return nil, fmt.Errorf("checkin: 统计签到总数失败: %w", err)
	}
	if err := l.db.WithContext(ctx).Model(&model.CheckinRecord{}).Distinct("user_id").
		Count(&result.UserCount).Error; err != nil {
		return nil, fmt.Errorf("checkin: 统计签到用户失败: %w", err)
	}
	return &result, nil
}

// AdminRecords 分页查询签到记录。
func (l *CheckinLogic) AdminRecords(ctx context.Context, query CheckinRecordsQuery) (*httpx.PageResult[model.CheckinRecord], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 20)
	db := l.db.WithContext(ctx).Model(&model.CheckinRecord{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		db = db.Where("username LIKE ?", "%"+keyword+"%")
	}
	if query.UserID > 0 {
		db = db.Where("user_id = ?", query.UserID)
	}
	if query.StartDate != "" {
		if _, err := time.Parse("2006-01-02", query.StartDate); err != nil {
			return nil, ErrCheckinInvalidDate
		}
		db = db.Where("checkin_date >= ?", query.StartDate)
	}
	if query.EndDate != "" {
		if _, err := time.Parse("2006-01-02", query.EndDate); err != nil {
			return nil, ErrCheckinInvalidDate
		}
		db = db.Where("checkin_date <= ?", query.EndDate)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("checkin: 统计签到记录失败: %w", err)
	}
	var records []model.CheckinRecord
	if err := db.Order("checkin_date DESC, id DESC").
		Offset((page - 1) * size).Limit(size).Find(&records).Error; err != nil {
		return nil, fmt.Errorf("checkin: 查询签到记录失败: %w", err)
	}
	if records == nil {
		records = []model.CheckinRecord{}
	}
	return &httpx.PageResult[model.CheckinRecord]{List: records, Page: page, Size: size, Total: total}, nil
}
