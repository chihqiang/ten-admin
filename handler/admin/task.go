package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// TaskHandler 处理定时任务接口。
type TaskHandler struct {
	tasks *logicadmin.TaskLogic
}

// NewTaskHandler 创建 TaskHandler。
func NewTaskHandler(tasks *logicadmin.TaskLogic) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

// List 处理 GET /api/v1/tasks。
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicadmin.ListTasksQuery{
		Page:    httpx.QueryInt(r, "page"),
		Size:    httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"),
	}
	if status, ok := httpx.QueryStatus(r); ok {
		query.Status = &status
	}
	result, err := h.tasks.List(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Get 处理 GET /api/v1/tasks/{id}。
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	task, err := h.tasks.Get(ctx, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, task)
}

// Create 处理 POST /api/v1/tasks。
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.CreateTaskRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	task, err := h.tasks.Create(ctx, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, task)
}

// Update 处理 PUT /api/v1/tasks/{id}。
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicadmin.UpdateTaskRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	task, err := h.tasks.Update(ctx, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, task)
}

// Delete 处理 DELETE /api/v1/tasks/{id}。
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.tasks.Delete(ctx, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

type runTaskRequest struct {
	Params *string `json:"params"`
}

// Run 处理 POST /api/v1/tasks/{id}/run，可选 JSON 参数覆盖任务默认参数。
func (h *TaskHandler) Run(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req runTaskRequest
	if r.ContentLength > 0 {
		if err := rest.Bind(r, &req); err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, err)
			return
		}
	}

	run, err := h.tasks.RunWithParams(ctx, id, req.Params)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, run)
}

// Runs 处理 GET /api/v1/tasks/{id}/runs。
func (h *TaskHandler) Runs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	query := logicadmin.ListRunsQuery{
		Page:   httpx.QueryInt(r, "page"),
		Size:   httpx.QueryInt(r, "size"),
		TaskID: id,
		Status: rest.QueryParam(r, "status"),
	}
	result, err := h.tasks.ListRuns(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Handlers 处理 GET /api/v1/tasks/handlers。
func (h *TaskHandler) Handlers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = rest.OkJSONCtx(ctx, w, h.tasks.Handlers())
}
