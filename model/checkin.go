package model

import "time"

// 签到表名常量，供 TableName 和裸 SQL 共用。
const (
	TableCheckinRecords = "ten_checkin_records"
	TableCheckinStats   = "ten_checkin_stats"
)

// CheckinRecord 是一条签到记录，用户名是签到时的快照。
type CheckinRecord struct {
	ID          int64     `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	UserID      int64     `gorm:"not null;uniqueIndex:idx_checkin_user_date;comment:用户ID" json:"userId"`
	Username    string    `gorm:"size:64;comment:用户名快照" json:"username"`
	CheckinDate string    `gorm:"size:10;not null;uniqueIndex:idx_checkin_user_date;index;comment:签到日期" json:"checkinDate"`
	Streak      int       `gorm:"not null;comment:连续签到天数" json:"streak"`
	CreatedAt   time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回签到记录表名。
func (CheckinRecord) TableName() string { return TableCheckinRecords }

// CheckinStat 是用户的签到汇总。
type CheckinStat struct {
	UserID          int64     `gorm:"primaryKey;autoIncrement:false;comment:用户ID" json:"userId"`
	TotalDays       int64     `gorm:"not null;default:0;comment:累计签到天数" json:"totalDays"`
	CurrentStreak   int       `gorm:"not null;default:0;comment:当前连续天数" json:"currentStreak"`
	MaxStreak       int       `gorm:"not null;default:0;comment:最高连续天数" json:"maxStreak"`
	LastCheckinDate string    `gorm:"size:10;comment:最后签到日期" json:"lastCheckinDate"`
	UpdatedAt       time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// TableName 返回签到统计表名。
func (CheckinStat) TableName() string { return TableCheckinStats }
