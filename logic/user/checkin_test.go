package user

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestCheckinLogic(t *testing.T) (*CheckinLogic, *gorm.DB, *time.Time) {
	t.Helper()
	database, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:checkin_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(database) })
	require.NoError(t, database.AutoMigrate(&model.CheckinRecord{}, &model.CheckinStat{}))

	current := time.Date(2026, 11, 25, 10, 0, 0, 0, time.Local)
	checkin := NewCheckinLogic(&svc.ServiceContext{DB: database})
	checkin.now = func() time.Time { return current }
	return checkin, database, &current
}

func TestCheckinStreakAndStatus(t *testing.T) {
	checkin, _, current := newTestCheckinLogic(t)
	ctx := context.Background()

	first, err := checkin.CheckIn(ctx, 7, "member")
	require.NoError(t, err)
	assert.Equal(t, "2026-11-25", first.CheckinDate)
	assert.Equal(t, 1, first.Streak)
	assert.EqualValues(t, 1, first.TotalDays)

	_, err = checkin.CheckIn(ctx, 7, "member")
	assert.ErrorIs(t, err, ErrCheckinAlreadyDone)

	*current = current.AddDate(0, 0, 1)
	second, err := checkin.CheckIn(ctx, 7, "member")
	require.NoError(t, err)
	assert.Equal(t, 2, second.Streak)

	*current = current.AddDate(0, 0, 2)
	third, err := checkin.CheckIn(ctx, 7, "member")
	require.NoError(t, err)
	assert.Equal(t, 1, third.Streak, "断签后应从 1 重新开始")

	status, err := checkin.Status(ctx, 7)
	require.NoError(t, err)
	assert.True(t, status.CheckedInToday)
	assert.Equal(t, 1, status.CurrentStreak)
	assert.EqualValues(t, 2, status.MaxStreak)
	assert.Equal(t, "2026-11-28", status.LastCheckinDate)
}

func TestCheckinStatusResetsStaleStreak(t *testing.T) {
	checkin, database, _ := newTestCheckinLogic(t)
	require.NoError(t, database.Create(&model.CheckinStat{
		UserID: 7, TotalDays: 5, CurrentStreak: 5, MaxStreak: 5,
		LastCheckinDate: "2000-01-01",
	}).Error)

	status, err := checkin.Status(context.Background(), 7)
	require.NoError(t, err)
	assert.False(t, status.CheckedInToday)
	assert.Zero(t, status.CurrentStreak)
}

func TestCheckinRecords(t *testing.T) {
	checkin, database, _ := newTestCheckinLogic(t)
	ctx := context.Background()
	require.NoError(t, database.Create(&model.CheckinRecord{
		UserID: 7, Username: "member", CheckinDate: "2026-11-25", Streak: 1,
	}).Error)
	require.NoError(t, database.Create(&model.CheckinRecord{
		UserID: 7, Username: "member", CheckinDate: "2026-10-01", Streak: 1,
	}).Error)

	records, err := checkin.Records(ctx, 7, "2026-11")
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "2026-11-25", records[0].CheckinDate)

	_, err = checkin.Records(ctx, 7, "2026/11")
	assert.ErrorIs(t, err, ErrCheckinInvalidMonth)
}
