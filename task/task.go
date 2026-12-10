package task

import (
	"context"

	"chihqiang/ten-admin/svc"
	"chihqiang/ten-admin/task/register"
)

// Registrar 是任务注册器接口。
type Registrar interface {
	Register()
}

// Task 负责注册系统内置任务。
type Task struct {
	ctx        context.Context
	core       *svc.ServiceContext
	registrars []Registrar
}

// NewTask 创建任务注册器。
func NewTask(ctx context.Context, core *svc.ServiceContext) *Task {
	return &Task{
		ctx:  ctx,
		core: core,
		registrars: []Registrar{
			register.NewSessionCleanup(core),
			register.NewAuditCleanup(core),
			register.NewAttachmentCleanup(core),
			register.NewOAuthCleanup(core),
		},
	}
}

// Start 注册任务并启动调度器。
func (t *Task) Start() {
	for _, registrar := range t.registrars {
		registrar.Register()
	}
	t.core.Scheduler.Start()
	go func() {
		<-t.ctx.Done()
		t.core.Scheduler.Stop()
	}()
}

// Stop 停止调度器。
func (t *Task) Stop() {
	t.core.Scheduler.Stop()
}
