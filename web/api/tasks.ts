/**
 * 定时任务 API。
 *
 * 管理任务定义、处理器列表、启停、手动执行和执行记录。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 定时任务定义。 */
export interface ScheduledTask {
  /** 任务 ID。 */
  id: number;
  /** 任务名称。 */
  name: string;
  /** Cron 表达式。 */
  cronExpr: string;
  /** 处理器 key。 */
  handler: string;
  /** 处理器参数，通常为 JSON 字符串。 */
  params: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 备注。 */
  remark: string;
  /** 最近执行时间；从未执行为 null。 */
  lastRunAt: string | null;
  /** 最近执行状态。 */
  lastStatus: string;
  /** 最近执行消息。 */
  lastMessage: string;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 任务执行记录。 */
export interface TaskRun {
  /** 执行记录 ID。 */
  id: number;
  /** 任务 ID。 */
  taskId: number;
  /** 任务名称快照。 */
  taskName: string;
  /** 触发方式，例如 cron / manual。 */
  trigger: string;
  /** 执行状态。 */
  status: string;
  /** 执行消息。 */
  message: string;
  /** 开始时间。 */
  startedAt: string;
  /** 结束时间。 */
  finishedAt: string;
  /** 执行耗时，单位毫秒。 */
  durationMs: number;
}

/** 可注册的任务处理器。 */
export interface TaskHandlerInfo {
  /** 处理器 key。 */
  key: string;
  /** 处理器名称。 */
  name: string;
}

/** 任务列表查询参数。 */
export interface TaskListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配任务名称。 */
  keyword?: string;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
}

/** 任务执行记录查询参数。 */
export interface TaskRunListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 按执行状态筛选。 */
  status?: string;
}

/** 创建定时任务请求。 */
export interface CreateTaskPayload {
  /** 任务名称。 */
  name: string;
  /** Cron 表达式。 */
  cronExpr: string;
  /** 处理器 key。 */
  handler: string;
  /** 处理器参数，通常为 JSON 字符串。 */
  params: string;
  /** 备注。 */
  remark: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
}

/** 更新定时任务请求，字段与创建一致。 */
export type UpdateTaskPayload = CreateTaskPayload;

/** 分页查询定时任务。 */
export function listTasks(params: TaskListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  return client.get<PageResult<ScheduledTask>>(`tasks?${searchParams.toString()}`);
}

/** 获取可注册的任务处理器。 */
export function getTaskHandlers() {
  return client.get<TaskHandlerInfo[]>("tasks/handlers");
}

/** 创建定时任务。 */
export function createTask(payload: CreateTaskPayload) {
  return client.post<ScheduledTask>("tasks", payload);
}

/** 更新定时任务。 */
export function updateTask(id: number, payload: UpdateTaskPayload) {
  return client.put<ScheduledTask>(`tasks/${id}`, payload);
}

/** 删除定时任务。 */
export function deleteTask(id: number) {
  return client.delete<{ ok: boolean }>(`tasks/${id}`);
}

/** 手动执行定时任务。 */
export function runTask(id: number, params?: string) {
  if (params === undefined) {
    return client.post<TaskRun>(`tasks/${id}/run`);
  }
  return client.post<TaskRun>(`tasks/${id}/run`, { params });
}

/** 启用或禁用定时任务。 */
export function updateTaskStatus(id: number, status: number) {
  return client.put<ScheduledTask>(`tasks/${id}`, { status });
}

/** 分页查询任务执行记录。 */
export function listTaskRuns(id: number, params: TaskRunListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.status) searchParams.set("status", params.status);
  return client.get<PageResult<TaskRun>>(`tasks/${id}/runs?${searchParams.toString()}`);
}
