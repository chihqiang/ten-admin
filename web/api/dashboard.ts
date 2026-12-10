/**
 * 仪表盘 API。
 *
 * 获取首页汇总数据与运行时系统状态；日志类型复用审计模块。
 */

import { client } from "@/lib/client";
import type { LoginLog, OperationLog } from "@/api/audit";

export type { LoginLog, OperationLog };

/** 账号统计。 */
export interface AccountStats {
  /** 账号总数。 */
  total: number;
  /** 启用账号数。 */
  enabled: number;
  /** 禁用账号数。 */
  disabled: number;
}

/** 定时任务统计。 */
export interface TaskStats {
  /** 任务总数。 */
  total: number;
  /** 启用任务数。 */
  enabled: number;
}

/** 登录结果统计。 */
export interface LoginStats {
  /** 成功次数。 */
  success: number;
  /** 失败次数。 */
  failed: number;
}

/** 单日登录趋势。 */
export interface LoginTrendPoint {
  /** 日期，格式 YYYY-MM-DD。 */
  date: string;
  /** 成功次数。 */
  success: number;
  /** 失败次数。 */
  failed: number;
}

/** C 端用户统计。 */
export interface UserStats {
  /** 用户总数。 */
  total: number;
  /** 启用用户数。 */
  enabled: number;
  /** 禁用用户数。 */
  disabled: number;
  /** 今日新增用户数。 */
  todayNew: number;
}

/** 仪表盘汇总数据。 */
export interface DashboardSummary {
  /** 账号统计。 */
  accounts: AccountStats;
  /** C 端用户统计。 */
  users: UserStats;
  /** 角色总数。 */
  roles: number;
  /** 部门总数。 */
  depts: number;
  /** 菜单总数。 */
  menus: number;
  /** 附件总数。 */
  attachments: number;
  /** 定时任务统计。 */
  tasks: TaskStats;
  /** 当前后台账号在线会话数。 */
  onlineSessions: number;
  /** 当前用户在线会话数。 */
  userOnlineSessions: number;
  /** 今日后台账号登录统计。 */
  today: LoginStats;
  /** 今日登录用户数。 */
  userTodayLogins: number;
  /** 最近登录趋势。 */
  loginTrend: LoginTrendPoint[];
  /** 最近操作日志。 */
  recentOperations: OperationLog[];
  /** 最近登录日志。 */
  recentLogins: LoginLog[];
}

/** Go 运行时内存统计。 */
export interface MemoryStats {
  /** 当前已分配内存，单位字节。 */
  alloc: number;
  /** 累计分配内存，单位字节。 */
  totalAlloc: number;
  /** 从系统获取的内存，单位字节。 */
  sys: number;
  /** 堆内存占用，单位字节。 */
  heapAlloc: number;
  /** 堆内存已使用，单位字节。 */
  heapInuse: number;
  /** 堆对象数量。 */
  heapObjects: number;
  /** GC 次数。 */
  numGc: number;
}

/** 数据库连接池状态。 */
export interface DBStatus {
  /** 最大打开连接数。 */
  maxOpenConnections: number;
  /** 当前打开连接数。 */
  openConnections: number;
  /** 使用中的连接数。 */
  inUse: number;
  /** 空闲连接数。 */
  idle: number;
  /** 等待连接的次数。 */
  waitCount: number;
  /** 等待连接总耗时，单位毫秒。 */
  waitDurationMs: number;
  /** 连接池错误信息。 */
  error?: string;
}

/** Redis 状态。 */
export interface RedisStatus {
  /** 是否启用 Redis。 */
  enabled: boolean;
  /** 健康检查是否通过。 */
  ok: boolean;
  /** 健康检查耗时，单位毫秒。 */
  latencyMs: number;
  /** 错误信息。 */
  error?: string;
}

/** 运行时系统状态。 */
export interface SystemStatus {
  /** 服务启动时间。 */
  startedAt: string;
  /** 已运行秒数。 */
  uptimeSeconds: number;
  /** Go 版本。 */
  goVersion: string;
  /** CPU 逻辑核数。 */
  numCpu: number;
  /** 当前 goroutine 数。 */
  goroutines: number;
  /** 内存统计。 */
  memory: MemoryStats;
  /** 数据库状态。 */
  db: DBStatus;
  /** Redis 状态。 */
  redis: RedisStatus;
  /** 当前存储驱动。 */
  storage: string;
}

/** 获取仪表盘汇总数据。 */
export function getDashboardSummary() {
  return client.get<DashboardSummary>("dashboard");
}

/** 获取运行时系统状态。 */
export function getSystemStatus() {
  return client.get<SystemStatus>("dashboard/system");
}
