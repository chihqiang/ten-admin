package admin

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/repository/task"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestTaskLogic(t *testing.T) (*TaskLogic, *int) {
	t.Helper()
	database := newTestDB(t)
	handlers := task.NewHandlers()
	calls := 0
	handlers.Register("test.echo", "测试任务", func(context.Context, string) (string, error) {
		calls++
		return "ok", nil
	})
	scheduler := task.NewScheduler(database, handlers, task.Config{})
	return newTestTaskLogicWith(t, database, scheduler, handlers), &calls
}

// newTestTaskLogicWith 使用指定依赖组装 TaskLogic。
func newTestTaskLogicWith(t *testing.T, database *gormDB, scheduler *task.Scheduler, handlers *task.Handlers) *TaskLogic {
	t.Helper()
	return NewTaskLogic(&svc.ServiceContext{DB: database, Scheduler: scheduler, TaskHandlers: handlers})
}

func TestTaskCreateAndRun(t *testing.T) {
	ctx := context.Background()
	tasks, calls := newTestTaskLogic(t)

	_, err := tasks.Create(ctx, &CreateTaskRequest{
		Name: "bad cron", CronExpr: "not-a-cron", Handler: "test.echo",
	})
	assert.ErrorIs(t, err, ErrTaskCronInvalid)

	_, err = tasks.Create(ctx, &CreateTaskRequest{
		Name: "unknown handler", CronExpr: "@every 1h", Handler: "missing",
	})
	assert.ErrorIs(t, err, ErrTaskHandlerUnknown)

	task, err := tasks.Create(ctx, &CreateTaskRequest{
		Name: "测试任务", CronExpr: "@every 1h", Handler: "test.echo", Params: `{"x":1}`,
	})
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusEnabled), task.Status)

	page, err := tasks.List(ctx, ListTasksQuery{Page: 1, Size: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), page.Total)

	run, err := tasks.Run(ctx, task.ID)
	require.NoError(t, err)
	assert.Equal(t, "success", run.Status)
	assert.Equal(t, "ok", run.Message)
	assert.Equal(t, "manual", run.Trigger)
	assert.Equal(t, 1, *calls)

	updated, err := tasks.Get(ctx, task.ID)
	require.NoError(t, err)
	assert.Equal(t, "success", updated.LastStatus)
	require.NotNil(t, updated.LastRunAt)

	runs, err := tasks.ListRuns(ctx, ListRunsQuery{TaskID: task.ID, Page: 1, Size: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), runs.Total)

	disabled := model.StatusDisabled
	updated, err = tasks.Update(ctx, task.ID, &UpdateTaskRequest{Status: &disabled})
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusDisabled), updated.Status)

	require.NoError(t, tasks.Delete(ctx, task.ID))
	_, err = tasks.Get(ctx, task.ID)
	assert.ErrorIs(t, err, ErrTaskNotFound)
}

func TestTaskRunHistoryFilter(t *testing.T) {
	ctx := context.Background()
	tasks, _ := newTestTaskLogic(t)
	task, err := tasks.Create(ctx, &CreateTaskRequest{
		Name: "任务", CronExpr: "@every 1h", Handler: "test.echo",
	})
	require.NoError(t, err)
	_, err = tasks.Run(ctx, task.ID)
	require.NoError(t, err)

	success := "success"
	runs, err := tasks.ListRuns(ctx, ListRunsQuery{TaskID: task.ID, Status: success})
	require.NoError(t, err)
	assert.Equal(t, int64(1), runs.Total)

	failed, err := tasks.ListRuns(ctx, ListRunsQuery{TaskID: task.ID, Status: "failed"})
	require.NoError(t, err)
	assert.Zero(t, failed.Total)
}

func TestTaskRunRetention(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	handlers := task.NewHandlers()
	handlers.Register("test.echo", "测试任务", func(context.Context, string) (string, error) {
		return "ok", nil
	})
	scheduler := task.NewScheduler(database, handlers, task.Config{MaxRunsPerTask: 2})
	tasks := newTestTaskLogicWith(t, database, scheduler, handlers)
	task, err := tasks.Create(ctx, &CreateTaskRequest{
		Name: "保留策略", CronExpr: "@every 1h", Handler: "test.echo",
	})
	require.NoError(t, err)

	for i := 0; i < 3; i++ {
		_, err := tasks.Run(ctx, task.ID)
		require.NoError(t, err)
	}
	runs, err := tasks.ListRuns(ctx, ListRunsQuery{TaskID: task.ID, Page: 1, Size: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), runs.Total)
}

type lockedTaskLocker struct{}

func (lockedTaskLocker) TryLock(context.Context, string, time.Duration) (func(), error) {
	return nil, ErrTaskRunning
}

func TestTaskRunLocked(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	handlers := task.NewHandlers()
	handlers.Register("test.echo", "测试任务", func(context.Context, string) (string, error) {
		return "ok", nil
	})
	scheduler := task.NewScheduler(database, handlers, task.Config{Locker: lockedTaskLocker{}})
	tasks := newTestTaskLogicWith(t, database, scheduler, handlers)
	task, err := tasks.Create(ctx, &CreateTaskRequest{
		Name: "锁任务", CronExpr: "@every 1h", Handler: "test.echo",
	})
	require.NoError(t, err)

	_, err = tasks.Run(ctx, task.ID)
	assert.ErrorIs(t, err, ErrTaskRunning)

	runs, err := tasks.ListRuns(ctx, ListRunsQuery{TaskID: task.ID, Page: 1, Size: 10})
	require.NoError(t, err)
	assert.Zero(t, runs.Total)
}
