package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/task"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrTaskNotFound 表示任务不存在。
	ErrTaskNotFound = task.ErrNotFound
	// ErrTaskCronInvalid 表示 cron 表达式非法。
	ErrTaskCronInvalid = rest.NewStatusError(http.StatusBadRequest, "cron 表达式非法")
	// ErrTaskHandlerUnknown 表示任务处理器未注册。
	ErrTaskHandlerUnknown = task.ErrHandlerUnknown
	// ErrTaskRunning 表示任务正在被其他实例或本次手动执行占用。
	ErrTaskRunning = task.ErrRunning
)

// TaskLogic 负责任务的增删改查与执行记录查询。
type TaskLogic struct {
	db        *gorm.DB
	scheduler *task.Scheduler
	handlers  *task.Handlers
}

// NewTaskLogic 创建 TaskLogic。
func NewTaskLogic(core *svc.ServiceContext) *TaskLogic {
	return &TaskLogic{db: core.DB, scheduler: core.Scheduler, handlers: core.TaskHandlers}
}

// Register 注册一个定时任务处理器。
func (l *TaskLogic) Register(key, name string, fn task.Func) {
	l.handlers.Register(key, name, fn)
}

// Handlers 返回可选任务处理器。
func (l *TaskLogic) Handlers() []task.HandlerInfo {
	return l.handlers.Handlers()
}

// ListTasksQuery 是任务列表查询条件。
type ListTasksQuery struct {
	Page    int
	Size    int
	Keyword string
	Status  *int8
}

// List 分页查询任务。
func (l *TaskLogic) List(ctx context.Context, query ListTasksQuery) (*httpx.PageResult[model.ScheduledTask], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	db := l.db.WithContext(ctx).Model(&model.ScheduledTask{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("name LIKE ? OR handler LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("task: 统计任务失败: %w", err)
	}
	var tasks []model.ScheduledTask
	if err := db.Order("id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("task: 查询任务失败: %w", err)
	}
	if tasks == nil {
		tasks = []model.ScheduledTask{}
	}
	return &httpx.PageResult[model.ScheduledTask]{List: tasks, Page: page, Size: size, Total: total}, nil
}

// Get 按 ID 查询任务。
func (l *TaskLogic) Get(ctx context.Context, id int64) (*model.ScheduledTask, error) {
	var task model.ScheduledTask
	if err := l.db.WithContext(ctx).First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("task: 查询任务失败: %w", err)
	}
	return &task, nil
}

// CreateTaskRequest 是新增任务的入参。
type CreateTaskRequest struct {
	Name     string `json:"name"`
	CronExpr string `json:"cronExpr"`
	Handler  string `json:"handler"`
	Params   string `json:"params"`
	Remark   string `json:"remark"`
	Status   *int8  `json:"status"`
}

// Create 新增任务。
func (l *TaskLogic) Create(ctx context.Context, req *CreateTaskRequest) (*model.ScheduledTask, error) {
	name := strings.TrimSpace(req.Name)
	cronExpr := strings.TrimSpace(req.CronExpr)
	handler := strings.TrimSpace(req.Handler)
	params := strings.TrimSpace(req.Params)
	if err := l.validate(name, cronExpr, handler, params); err != nil {
		return nil, err
	}
	if !kit.WithinRunes(strings.TrimSpace(req.Remark), 255) {
		return nil, ErrFieldTooLong
	}
	status := model.StatusEnabled
	if req.Status != nil {
		if !model.ValidStatus(*req.Status) {
			return nil, rest.ErrBadRequest
		}
		status = *req.Status
	}
	task := model.ScheduledTask{
		Name: name, CronExpr: cronExpr, Handler: handler,
		Params: params, Remark: strings.TrimSpace(req.Remark), Status: status,
	}
	if err := l.db.WithContext(ctx).Create(&task).Error; err != nil {
		return nil, fmt.Errorf("task: 创建任务失败: %w", err)
	}
	l.reload(ctx)
	return l.Get(ctx, task.ID)
}

// UpdateTaskRequest 是编辑任务的入参。nil 字段表示不修改。
type UpdateTaskRequest struct {
	Name     *string `json:"name"`
	CronExpr *string `json:"cronExpr"`
	Handler  *string `json:"handler"`
	Params   *string `json:"params"`
	Remark   *string `json:"remark"`
	Status   *int8   `json:"status"`
}

// Validate 校验编辑任务的字段长度。
func (r *UpdateTaskRequest) Validate() error {
	if r.Name != nil && !kit.WithinRunes(strings.TrimSpace(*r.Name), 64) {
		return ErrFieldTooLong
	}
	if r.CronExpr != nil && !kit.WithinRunes(strings.TrimSpace(*r.CronExpr), 64) {
		return ErrFieldTooLong
	}
	if r.Handler != nil && !kit.WithinRunes(strings.TrimSpace(*r.Handler), 64) {
		return ErrFieldTooLong
	}
	if r.Params != nil && !kit.WithinRunes(strings.TrimSpace(*r.Params), 1024) {
		return ErrFieldTooLong
	}
	if r.Remark != nil && !kit.WithinRunes(strings.TrimSpace(*r.Remark), 255) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑任务。
func (l *TaskLogic) Update(ctx context.Context, id int64, req *UpdateTaskRequest) (*model.ScheduledTask, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	task, err := l.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, rest.ErrBadRequest
		}
		updates["name"] = name
		task.Name = name
	}
	if req.CronExpr != nil {
		cronExpr := strings.TrimSpace(*req.CronExpr)
		if _, err := cron.ParseStandard(cronExpr); err != nil {
			return nil, ErrTaskCronInvalid
		}
		updates["cron_expr"] = cronExpr
		task.CronExpr = cronExpr
	}
	if req.Handler != nil {
		handler := strings.TrimSpace(*req.Handler)
		if _, ok := l.handlers.Get(handler); !ok {
			return nil, ErrTaskHandlerUnknown
		}
		updates["handler"] = handler
		task.Handler = handler
	}
	if req.Params != nil {
		params := strings.TrimSpace(*req.Params)
		if err := l.validateTaskParams(params); err != nil {
			return nil, err
		}
		updates["params"] = params
		task.Params = params
	}
	if req.Remark != nil {
		updates["remark"] = strings.TrimSpace(*req.Remark)
	}
	if req.Status != nil {
		if !model.ValidStatus(*req.Status) {
			return nil, rest.ErrBadRequest
		}
		updates["status"] = *req.Status
	}
	if len(updates) > 0 {
		if err := l.db.WithContext(ctx).Model(&model.ScheduledTask{}).
			Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("task: 更新任务失败: %w", err)
		}
	}
	l.reload(ctx)
	return l.Get(ctx, id)
}

// Delete 删除任务并保留历史执行记录。
func (l *TaskLogic) Delete(ctx context.Context, id int64) error {
	if _, err := l.Get(ctx, id); err != nil {
		return err
	}
	if err := l.db.WithContext(ctx).Delete(&model.ScheduledTask{}, id).Error; err != nil {
		return fmt.Errorf("task: 删除任务失败: %w", err)
	}
	l.reload(ctx)
	return nil
}

// Run 手动执行任务。
func (l *TaskLogic) Run(ctx context.Context, id int64) (*model.TaskRun, error) {
	return l.RunWithParams(ctx, id, nil)
}

// RunWithParams 使用可选参数覆盖任务默认参数后手动执行。
func (l *TaskLogic) RunWithParams(ctx context.Context, id int64, params *string) (*model.TaskRun, error) {
	if l.scheduler == nil {
		return nil, rest.ErrServerUnavailable
	}
	if params != nil {
		trimmed := strings.TrimSpace(*params)
		if err := l.validateTaskParams(trimmed); err != nil {
			return nil, err
		}
		params = &trimmed
	}
	return l.scheduler.RunNowWithParams(ctx, id, params)
}

// ListRunsQuery 是执行记录查询条件。
type ListRunsQuery struct {
	Page   int
	Size   int
	TaskID int64
	Status string
}

// ListRuns 分页查询执行记录。
func (l *TaskLogic) ListRuns(ctx context.Context, query ListRunsQuery) (*httpx.PageResult[model.TaskRun], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	db := l.db.WithContext(ctx).Model(&model.TaskRun{})
	if query.TaskID > 0 {
		db = db.Where("task_id = ?", query.TaskID)
	}
	if status := strings.TrimSpace(query.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("task: 统计执行记录失败: %w", err)
	}
	var runs []model.TaskRun
	if err := db.Order("id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&runs).Error; err != nil {
		return nil, fmt.Errorf("task: 查询执行记录失败: %w", err)
	}
	if runs == nil {
		runs = []model.TaskRun{}
	}
	return &httpx.PageResult[model.TaskRun]{List: runs, Page: page, Size: size, Total: total}, nil
}

func (l *TaskLogic) reload(ctx context.Context) {
	if l.scheduler != nil {
		l.scheduler.Reload(ctx)
	}
}

// validate 校验任务必填字段、cron 与处理器。
func (l *TaskLogic) validate(name, cronExpr, handler, params string) error {
	if name == "" || cronExpr == "" || handler == "" {
		return rest.ErrBadRequest
	}
	if !kit.WithinRunes(name, 64) || !kit.WithinRunes(cronExpr, 64) ||
		!kit.WithinRunes(handler, 64) || !kit.WithinRunes(params, 1024) {
		return ErrFieldTooLong
	}
	if _, err := cron.ParseStandard(cronExpr); err != nil {
		return ErrTaskCronInvalid
	}
	if _, ok := l.handlers.Get(handler); !ok {
		return ErrTaskHandlerUnknown
	}
	return l.validateTaskParams(params)
}

// validateTaskParams 要求参数为空或合法 JSON。
func (l *TaskLogic) validateTaskParams(params string) error {
	if params == "" {
		return nil
	}
	if !json.Valid([]byte(params)) {
		return rest.NewStatusError(http.StatusBadRequest, "任务参数必须是合法 JSON")
	}
	return nil
}
