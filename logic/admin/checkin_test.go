package admin

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestCheckinLogic(t *testing.T) (*CheckinLogic, *time.Time) {
	t.Helper()
	database := newTestDB(t)
	current := time.Date(2026, 11, 25, 10, 0, 0, 0, time.Local)
	checkin := NewCheckinLogic(&svc.ServiceContext{DB: database})
	checkin.now = func() time.Time { return current }
	return checkin, &current
}

func TestCheckinAdminOverviewAndRecords(t *testing.T) {
	checkin, _ := newTestCheckinLogic(t)
	database := checkin.db
	ctx := context.Background()
	require.NoError(t, database.Create(&model.CheckinRecord{
		UserID: 7, Username: "member-a", CheckinDate: "2026-11-25", Streak: 1,
	}).Error)
	require.NoError(t, database.Create(&model.CheckinRecord{
		UserID: 8, Username: "member-b", CheckinDate: "2026-11-25", Streak: 1,
	}).Error)

	overview, err := checkin.Overview(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 2, overview.TodayCount)
	assert.EqualValues(t, 2, overview.TotalCount)
	assert.EqualValues(t, 2, overview.UserCount)

	page, err := checkin.AdminRecords(ctx, CheckinRecordsQuery{Page: 1, Size: 10, Keyword: "member"})
	require.NoError(t, err)
	assert.EqualValues(t, 2, page.Total)

	_, err = checkin.AdminRecords(ctx, CheckinRecordsQuery{StartDate: "2026/11/01"})
	assert.ErrorIs(t, err, ErrCheckinInvalidDate)
}
