package task

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chihqiang/ten-go/core/logger"
	coreservice "github.com/chihqiang/ten-go/core/service"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/kit"
	corescheduler "chihqiang/ten-admin/core/scheduler"
	"chihqiang/ten-admin/model"
)

// Locker 是任务执行使用的分布式锁。Redis 不可用时为 nil。
type Locker interface {
	TryLock(ctx context.Context, key string, ttl time.Duration) (unlock func(), err error)
}

// Config 是执行器的保留策略与分布式锁配置。
type Config struct {
	RunRetention   time.Duration
	MaxRunsPerTask int
	Locker         Locker
	// InstanceID 标识当前进程实例；为空时由 NewScheduler 生成默认值。
	InstanceID string
}

var _ coreservice.Service = (*Scheduler)(nil)

// Scheduler 负责加载启用任务并按 cron 执行。
type Scheduler struct {
	db             *gorm.DB
	handlers       *Handlers
	cron           *corescheduler.Scheduler
	locker         Locker
	runRetention   time.Duration
	maxRunsPerTask int
	instanceID     string

	// execCtx 在 Stop 时取消，让运行中的任务可以及时退出。
	execCtx context.Context
	cancel  context.CancelFunc
	// running 是进程内互斥，保证同一任务在单实例上不会因 cron 重叠而并发执行；
	// Redis 锁只负责跨实例互斥。
	runMu   sync.Mutex
	running map[int64]struct{}
}

// NewScheduler 创建调度器；Start 之前也可以增删任务。
func NewScheduler(database *gorm.DB, handlers *Handlers, cfg Config) *Scheduler {
	execCtx, cancel := context.WithCancel(context.Background())
	instanceID := strings.TrimSpace(cfg.InstanceID)
	if instanceID == "" {
		instanceID = defaultInstanceID()
	}
	return &Scheduler{
		db:             database,
		handlers:       handlers,
		cron:           corescheduler.New(),
		locker:         cfg.Locker,
		runRetention:   cfg.RunRetention,
		maxRunsPerTask: cfg.MaxRunsPerTask,
		instanceID:     instanceID,
		execCtx:        execCtx,
		cancel:         cancel,
		running:        make(map[int64]struct{}),
	}
}

// defaultInstanceID 生成进程实例标识。单机多实例时应由调用方显式配置
// Config.InstanceID（例如 host:port），避免启动时互相回收执行记录。
func defaultInstanceID() string {
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		return "unknown"
	}
	return host
}

// Start 启动 cron 并加载启用任务。
func (s *Scheduler) Start() {
	// 进程重启后，上次执行到一半的记录会永远停在 running；启动时先标记失败。
	s.recoverInterruptedRuns(context.Background())
	s.cron.Start()
	ctx := context.Background()
	s.Reload(ctx)
	s.cleanupAllRuns(ctx)
}

// Stop 停止调度并等待正在执行的任务结束。
func (s *Scheduler) Stop() {
	s.cancel()
	// 底层 scheduler.Stop 会等待运行中的任务，最多 10 秒。
	s.cron.Stop()
}

// recoverInterruptedRuns 把进程重启前遗留的 running 记录标记为失败。
func (s *Scheduler) recoverInterruptedRuns(ctx context.Context) {
	failed := map[string]any{
		"status":      "failed",
		"message":     "进程重启，执行被中断",
		"finished_at": time.Now(),
	}
	// 同一实例重启后，之前标记为该实例的 running 记录一定已中断，立即回收，
	// 不依赖固定的回看窗口。
	if s.instanceID != "" {
		if err := s.db.WithContext(ctx).Model(&model.TaskRun{}).
			Where("status = ? AND instance_id = ?", "running", s.instanceID).
			Updates(failed).Error; err != nil {
			logger.WarnCtx(ctx, "task: 恢复本实例中断执行记录失败", logger.Err(err))
		}
	}
	// 兼容旧版本没有 instance_id 的记录，以及无法确认实例归属的历史数据。
	cutoff := time.Now().Add(-5 * time.Minute)
	if err := s.db.WithContext(ctx).Model(&model.TaskRun{}).
		Where("status = ? AND (instance_id IS NULL OR instance_id = '') AND started_at < ?", "running", cutoff).
		Updates(failed).Error; err != nil {
		logger.WarnCtx(ctx, "task: 恢复中断执行记录失败", logger.Err(err))
	}
}

// Reload 重新加载启用任务。任务增删改后调用。
func (s *Scheduler) Reload(ctx context.Context) {
	var tasks []model.ScheduledTask
	if err := s.db.WithContext(ctx).
		Where("status = ?", model.StatusEnabled).
		Find(&tasks).Error; err != nil {
		logger.WarnCtx(ctx, "task: 加载任务失败", logger.Err(err))
		return
	}
	jobs := make(map[int64]corescheduler.Job, len(tasks))
	for _, task := range tasks {
		taskID := task.ID
		jobs[taskID] = corescheduler.Job{
			Expr: task.CronExpr,
			Run: func() {
				// 使用可取消的 execCtx：进程关闭时数据库操作也能及时退出。
				if _, err := s.run(s.execCtx, taskID, "cron", nil); err != nil && !errors.Is(err, ErrRunning) {
					logger.Warn("task: cron 执行失败", logger.Int64("task_id", taskID), logger.Err(err))
				}
			},
		}
	}
	for _, err := range s.cron.Replace(jobs) {
		logger.WarnCtx(ctx, "task: 注册 cron 失败", logger.Err(err))
	}
}

// RunNow 手动执行任务。执行失败会体现在返回的 TaskRun.Status 中。
func (s *Scheduler) RunNow(ctx context.Context, taskID int64) (*model.TaskRun, error) {
	return s.run(ctx, taskID, "manual", nil)
}

// RunNowWithParams 使用本次执行参数覆盖任务默认参数后手动执行。
func (s *Scheduler) RunNowWithParams(ctx context.Context, taskID int64, params *string) (*model.TaskRun, error) {
	return s.run(ctx, taskID, "manual", params)
}

// run 执行一次任务并记录结果。
func (s *Scheduler) run(ctx context.Context, taskID int64, trigger string, paramsOverride *string) (*model.TaskRun, error) {
	if !s.acquire(taskID) {
		return nil, ErrRunning
	}
	defer s.release(taskID)

	// 数据库写入不能跟随请求取消：手动执行时 ctx 是 HTTP 请求上下文，客户端
	// 断开后若继续用它落库，执行记录会永久停留在 running。
	dbCtx := context.WithoutCancel(ctx)

	var task model.ScheduledTask
	if err := s.db.WithContext(dbCtx).First(&task, taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("task: 查询任务失败: %w", err)
	}
	fn, ok := s.handlers.Get(task.Handler)
	if !ok {
		return nil, ErrHandlerUnknown
	}

	if s.locker != nil {
		unlock, err := s.locker.TryLock(ctx, fmt.Sprintf("task:%d", taskID), 10*time.Minute)
		if err != nil {
			return nil, err
		}
		defer unlock()
	}

	run := model.TaskRun{
		TaskID: task.ID, TaskName: task.Name, Trigger: trigger,
		Status: "running", StartedAt: time.Now(),
		InstanceID: s.instanceID,
	}
	if err := s.db.WithContext(dbCtx).Create(&run).Error; err != nil {
		return nil, fmt.Errorf("task: 创建执行记录失败: %w", err)
	}

	// 任务执行不随请求取消而中止，但会随进程关闭（execCtx 取消）而结束。
	execCtx, cancel := context.WithTimeout(s.execCtx, 5*time.Minute)
	defer cancel()
	taskParams := task.Params
	if paramsOverride != nil {
		taskParams = *paramsOverride
	}
	message, execErr := s.callTask(execCtx, fn, taskParams)
	finished := time.Now()
	status := "success"
	if execErr != nil {
		status = "failed"
		if message == "" {
			message = execErr.Error()
		}
	}

	run.Status = status
	run.Message = kit.TruncateString(message, 1024)
	run.FinishedAt = finished
	run.DurationMs = finished.Sub(run.StartedAt).Milliseconds()
	if err := s.db.WithContext(dbCtx).Save(&run).Error; err != nil {
		logger.WarnCtx(dbCtx, "task: 更新执行记录失败", logger.Err(err))
	}
	if err := s.db.WithContext(dbCtx).Model(&model.ScheduledTask{}).Where("id = ?", task.ID).
		Updates(map[string]any{
			"last_run_at":  finished,
			"last_status":  status,
			"last_message": kit.TruncateString(message, 512),
		}).Error; err != nil {
		logger.WarnCtx(dbCtx, "task: 更新任务状态失败", logger.Err(err))
	}
	s.cleanupRuns(dbCtx, task.ID)
	return &run, nil
}

// acquire 尝试占用任务的进程内执行权。
func (s *Scheduler) acquire(taskID int64) bool {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if _, exists := s.running[taskID]; exists {
		return false
	}
	s.running[taskID] = struct{}{}
	return true
}

// release 释放任务的进程内执行权。
func (s *Scheduler) release(taskID int64) {
	s.runMu.Lock()
	delete(s.running, taskID)
	s.runMu.Unlock()
}

// cleanupAllRuns 在启动时清理所有任务的历史记录，包括已停用的任务。
func (s *Scheduler) cleanupAllRuns(ctx context.Context) {
	if s.runRetention > 0 {
		cutoff := time.Now().Add(-s.runRetention)
		if err := s.db.WithContext(ctx).
			Where("started_at < ?", cutoff).
			Delete(&model.TaskRun{}).Error; err != nil {
			logger.WarnCtx(ctx, "task: 清理过期执行记录失败", logger.Err(err))
		}
	}
	if s.maxRunsPerTask <= 0 {
		return
	}
	var taskIDs []int64
	if err := s.db.WithContext(ctx).Model(&model.TaskRun{}).
		Distinct("task_id").Pluck("task_id", &taskIDs).Error; err != nil {
		logger.WarnCtx(ctx, "task: 查询任务历史失败", logger.Err(err))
		return
	}
	for _, taskID := range taskIDs {
		s.cleanupRuns(ctx, taskID)
	}
}

// cleanupRuns 按保留时长与每任务最大条数清理执行记录。
func (s *Scheduler) cleanupRuns(ctx context.Context, taskID int64) {
	if s.runRetention > 0 {
		cutoff := time.Now().Add(-s.runRetention)
		if err := s.db.WithContext(ctx).
			Where("task_id = ? AND started_at < ?", taskID, cutoff).
			Delete(&model.TaskRun{}).Error; err != nil {
			logger.WarnCtx(ctx, "task: 清理过期执行记录失败", logger.Err(err))
		}
	}
	if s.maxRunsPerTask <= 0 {
		return
	}
	var ids []int64
	if err := s.db.WithContext(ctx).Model(&model.TaskRun{}).
		Where("task_id = ?", taskID).
		Order("id DESC").Offset(s.maxRunsPerTask).Limit(1).
		Pluck("id", &ids).Error; err != nil {
		logger.WarnCtx(ctx, "task: 查询待清理执行记录失败", logger.Err(err))
		return
	}
	if len(ids) == 0 {
		return
	}
	if err := s.db.WithContext(ctx).
		Where("task_id = ? AND id <= ?", taskID, ids[0]).
		Delete(&model.TaskRun{}).Error; err != nil {
		logger.WarnCtx(ctx, "task: 清理超出保留数的执行记录失败", logger.Err(err))
	}
}

// callTask 执行处理器并捕获 panic。
func (s *Scheduler) callTask(ctx context.Context, fn Func, params string) (message string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("task panic: %v", recovered)
		}
	}()
	return fn(ctx, params)
}
