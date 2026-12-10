package user

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrCheckinAlreadyDone 表示今天已经签到。
	ErrCheckinAlreadyDone = rest.NewStatusError(http.StatusConflict, "今天已经签到过了")
	// ErrCheckinInvalidMonth 表示月份格式不合法。
	ErrCheckinInvalidMonth = rest.NewStatusError(http.StatusBadRequest, "月份格式应为 YYYY-MM")
)

// CheckinResult 是签到结果。
type CheckinResult struct {
	CheckinDate string `json:"checkinDate"`
	Streak      int    `json:"streak"`
	TotalDays   int64  `json:"totalDays"`
}

// CheckinStatus 是当前用户的签到状态。
type CheckinStatus struct {
	CheckedInToday  bool   `json:"checkedInToday"`
	CurrentStreak   int    `json:"currentStreak"`
	TotalDays       int64  `json:"totalDays"`
	MaxStreak       int    `json:"maxStreak"`
	LastCheckinDate string `json:"lastCheckinDate"`
}

// CheckinLogic 封装 C 端会员签到。
type CheckinLogic struct {
	db           *gorm.DB
	assets       *UserAssetLogic
	rewardPoints int
	now          func() time.Time
}

// NewCheckinLogic 创建用户签到逻辑。
func NewCheckinLogic(core *svc.ServiceContext) *CheckinLogic {
	return &CheckinLogic{
		db:           core.DB,
		assets:       NewUserAssetLogic(core),
		rewardPoints: core.Config.Checkin.RewardPoints,
		now:          time.Now,
	}
}

func (l *CheckinLogic) today() string { return l.now().Format("2006-01-02") }

func (l *CheckinLogic) previousDate(date string) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return ""
	}
	return parsed.AddDate(0, 0, -1).Format("2006-01-02")
}

// Today 返回当前业务日期。
func (l *CheckinLogic) Today() string { return l.today() }

// CheckIn 为当前用户执行签到并发放积分。
func (l *CheckinLogic) CheckIn(ctx context.Context, userID int64, username string) (*CheckinResult, error) {
	today := l.today()
	var result CheckinResult
	var recordID int64
	err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var stat model.CheckinStat
		err := tx.First(&stat, "user_id = ?", userID).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("checkin: 查询签到统计失败: %w", err)
		}
		streak := 1
		if stat.LastCheckinDate == l.previousDate(today) {
			streak = stat.CurrentStreak + 1
		}
		record := model.CheckinRecord{UserID: userID, Username: username, CheckinDate: today, Streak: streak}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		recordID = record.ID
		stat.UserID = userID
		stat.TotalDays++
		stat.CurrentStreak = streak
		if streak > stat.MaxStreak {
			stat.MaxStreak = streak
		}
		stat.LastCheckinDate = today
		if err := tx.Save(&stat).Error; err != nil {
			return fmt.Errorf("checkin: 更新签到统计失败: %w", err)
		}
		if l.rewardPoints > 0 && l.assets != nil {
			if err := l.assets.AddAssetTx(ctx, tx, commonlogic.AssetChange{
				UserID: userID, AssetType: model.AssetTypePoints, Amount: int64(l.rewardPoints),
				Reason: "每日签到", BizType: "checkin", BizID: fmt.Sprintf("%d", recordID),
				OperatorType: model.OperatorTypeUser, OperatorID: userID,
				IdempotencyKey: fmt.Sprintf("checkin:%d", recordID),
			}); err != nil {
				return fmt.Errorf("checkin: 发放签到积分失败: %w", err)
			}
		}
		result = CheckinResult{CheckinDate: today, Streak: streak, TotalDays: stat.TotalDays}
		return nil
	})
	if err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, ErrCheckinAlreadyDone
		}
		return nil, fmt.Errorf("checkin: 签到失败: %w", err)
	}
	return &result, nil
}

// Status 查询当前用户签到状态。
func (l *CheckinLogic) Status(ctx context.Context, userID int64) (*CheckinStatus, error) {
	var stat model.CheckinStat
	err := l.db.WithContext(ctx).First(&stat, "user_id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &CheckinStatus{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("checkin: 查询签到状态失败: %w", err)
	}
	today := l.today()
	streak := stat.CurrentStreak
	if stat.LastCheckinDate != today && stat.LastCheckinDate != l.previousDate(today) {
		streak = 0
	}
	return &CheckinStatus{
		CheckedInToday: stat.LastCheckinDate == today,
		CurrentStreak:  streak, TotalDays: stat.TotalDays,
		MaxStreak: stat.MaxStreak, LastCheckinDate: stat.LastCheckinDate,
	}, nil
}

// Records 查询当前用户某个月的签到记录。
func (l *CheckinLogic) Records(ctx context.Context, userID int64, month string) ([]model.CheckinRecord, error) {
	month = strings.TrimSpace(month)
	if month == "" {
		month = l.today()[:7]
	} else if _, err := time.Parse("2006-01", month); err != nil {
		return nil, ErrCheckinInvalidMonth
	}
	var records []model.CheckinRecord
	if err := l.db.WithContext(ctx).Where("user_id = ? AND checkin_date LIKE ?", userID, month+"-%").
		Order("checkin_date DESC").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("checkin: 查询签到记录失败: %w", err)
	}
	if records == nil {
		records = []model.CheckinRecord{}
	}
	return records, nil
}
