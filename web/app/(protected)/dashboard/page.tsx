"use client";

import { PERMISSIONS } from "@/types/auth";
import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  Activity,
  Building2,
  Clock3,
  ListChecks,
  LogIn,
  Menu as MenuIcon,
  Paperclip,
  Pause,
  Play,
  Radio,
  RefreshCw,
  ScrollText,
  ShieldCheck,
  UserCheck,
  UserPlus,
  UserRound,
  Users,
} from "lucide-react";

import { getDashboardSummary, getSystemStatus } from "@/api/dashboard";
import { LoginTrendChart } from "@/components/custom/dashboard/login-trend-chart";
import { MetricTrends } from "@/components/custom/dashboard/metric-trends";
import { RecentActivity } from "@/components/custom/dashboard/recent-activity";
import { StatCard } from "@/components/custom/dashboard/stat-card";
import { SystemStatusCard } from "@/components/custom/dashboard/system-status";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError } from "@/lib/client";
import { useAnyPermission, usePermission } from "@/hooks/use-permission";
import { ROUTES } from "@/types/route";
import { formatNumber } from "@/lib/format";

export default function DashboardPage() {
  const [autoRefresh, setAutoRefresh] = useState(true);
  const canAccounts = usePermission(PERMISSIONS.accountList);
  const canTasks = usePermission(PERMISSIONS.taskList);
  const canAudit = useAnyPermission([
    PERMISSIONS.auditOperationList,
    PERMISSIONS.auditLoginList,
  ]);

  const summaryQuery = useQuery({
    queryKey: ["dashboard", "summary"],
    queryFn: getDashboardSummary,
    refetchInterval: autoRefresh ? 10_000 : false,
    refetchIntervalInBackground: false,
  });
  const systemQuery = useQuery({
    queryKey: ["dashboard", "system"],
    queryFn: getSystemStatus,
    refetchInterval: autoRefresh ? 10_000 : false,
    refetchIntervalInBackground: false,
  });

  const refresh = () => {
    void summaryQuery.refetch();
    void systemQuery.refetch();
  };

  if (summaryQuery.isPending) {
    return <DashboardSkeleton />;
  }

  if (summaryQuery.isError && !summaryQuery.data) {
    const message =
      summaryQuery.error instanceof ApiError
        ? summaryQuery.error.message
        : "仪表盘数据加载失败，请稍后重试。";
    return (
      <div className="space-y-4">
        <Alert variant="destructive">
          <Activity className="size-4" />
          <AlertTitle>数据加载失败</AlertTitle>
          <AlertDescription className="flex flex-col items-start gap-3">
            <span>{message}</span>
            <Button type="button" size="sm" variant="outline" onClick={refresh}>
              <RefreshCw className="size-4" />
              重新加载
            </Button>
          </AlertDescription>
        </Alert>
      </div>
    );
  }

  const summary = summaryQuery.data;
  const todayTotal = summary.today.success + summary.today.failed;
  const lastUpdated = new Date(summaryQuery.dataUpdatedAt).toLocaleTimeString("zh-CN", {
    hour12: false,
  });
  const hasQuickLinks = canAccounts || canTasks || canAudit;

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
        <div className="flex flex-col items-start gap-2 sm:items-end">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline" className="gap-1.5 font-normal">
              最后更新 {lastUpdated}
            </Badge>
            <Button
              type="button"
              variant={autoRefresh ? "outline" : "default"}
              size="sm"
              onClick={() => setAutoRefresh((current) => !current)}
            >
              {autoRefresh ? <Pause className="size-4" /> : <Play className="size-4" />}
              {autoRefresh ? "暂停刷新" : "开启刷新"}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={summaryQuery.isFetching || systemQuery.isFetching}
              onClick={refresh}
            >
              <RefreshCw
                className={`size-4 ${summaryQuery.isFetching || systemQuery.isFetching ? "animate-spin" : ""}`}
              />
              刷新
            </Button>
          </div>
          {hasQuickLinks ? (
            <div className="flex flex-wrap items-center gap-1.5">
              {canAccounts ? (
                <Button asChild variant="ghost" size="sm">
                  <Link href={ROUTES.accounts}>
                    <Users className="size-4" />
                    账号管理
                  </Link>
                </Button>
              ) : null}
              {canTasks ? (
                <Button asChild variant="ghost" size="sm">
                  <Link href={ROUTES.tasks}>
                    <Clock3 className="size-4" />
                    定时任务
                  </Link>
                </Button>
              ) : null}
              {canAudit ? (
                <Button asChild variant="ghost" size="sm">
                  <Link href={ROUTES.operation}>
                    <ScrollText className="size-4" />
                    操作日志
                  </Link>
                </Button>
              ) : null}
            </div>
          ) : null}
        </div>
      </div>

      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard
          title="账号总数"
          value={formatNumber(summary.accounts.total)}
          description={`启用 ${summary.accounts.enabled} · 禁用 ${summary.accounts.disabled}`}
          icon={Users}
          tone="blue"
        />
        <StatCard
          title="用户总数"
          value={formatNumber(summary.users.total)}
          description={`启用 ${summary.users.enabled} · 禁用 ${summary.users.disabled}`}
          icon={UserRound}
          tone="emerald"
        />
        <StatCard
          title="账号在线会话"
          value={formatNumber(summary.onlineSessions)}
          description="当前有效的后台登录会话"
          icon={Radio}
          tone="violet"
        />
        <StatCard
          title="用户在线会话"
          value={formatNumber(summary.userOnlineSessions)}
          description="当前有效的用户登录会话"
          icon={UserCheck}
          tone="cyan"
        />
        <StatCard
          title="账号今日登录"
          value={formatNumber(todayTotal)}
          description={`成功 ${summary.today.success} · 失败 ${summary.today.failed}`}
          icon={LogIn}
          tone="amber"
        />
        <StatCard
          title="用户今日登录"
          value={formatNumber(summary.userTodayLogins)}
          description="今日有登录行为的用户"
          icon={UserCheck}
          tone="orange"
        />
        <StatCard
          title="今日新增用户"
          value={formatNumber(summary.users.todayNew)}
          description="今日注册的用户"
          icon={UserPlus}
          tone="rose"
        />
        <StatCard
          title="启用任务"
          value={formatNumber(summary.tasks.enabled)}
          description={`任务总数 ${summary.tasks.total}`}
          icon={ListChecks}
          tone="slate"
        />
      </div>

      <div className="space-y-3">
        <div>
          <h2 className="text-lg font-semibold tracking-tight">实时指标</h2>
          <p className="text-muted-foreground mt-0.5 text-xs">
            页面打开期间采样，自动刷新间隔 10 秒。
          </p>
        </div>
        {systemQuery.data ? (
          <MetricTrends
            status={systemQuery.data}
            dataUpdatedAt={systemQuery.dataUpdatedAt}
          />
        ) : (
          <div className="grid gap-4 sm:grid-cols-3">
            <Skeleton className="h-28 rounded-xl" />
            <Skeleton className="h-28 rounded-xl" />
            <Skeleton className="h-28 rounded-xl" />
          </div>
        )}
      </div>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1.35fr)_minmax(320px,0.65fr)]">
        <LoginTrendChart data={summary.loginTrend ?? []} />

        {systemQuery.data ? (
          <SystemStatusCard status={systemQuery.data} />
        ) : (
          <Card>
            <CardHeader>
              <CardTitle>系统状态</CardTitle>
              <CardDescription>运行时、数据库连接池与 Redis。</CardDescription>
            </CardHeader>
            <CardContent>
              {systemQuery.isError && !systemQuery.data ? (
                <div className="text-muted-foreground flex h-56 flex-col items-center justify-center gap-3 text-sm">
                  系统状态加载失败
                  <Button type="button" size="sm" variant="outline" onClick={() => void systemQuery.refetch()}>
                    重试
                  </Button>
                </div>
              ) : (
                <div className="space-y-3">
                  <Skeleton className="h-4 w-2/3" />
                  <Skeleton className="h-4 w-1/2" />
                  <Skeleton className="h-24 w-full" />
                </div>
              )}
            </CardContent>
          </Card>
        )}
      </div>

      <Card className="gap-4">
        <CardHeader>
          <CardTitle>资源概览</CardTitle>
          <CardDescription>当前系统内的主要资源数量。</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
            <ResourceItem label="角色" value={summary.roles} icon={ShieldCheck} />
            <ResourceItem label="部门" value={summary.depts} icon={Building2} />
            <ResourceItem label="菜单" value={summary.menus} icon={MenuIcon} />
            <ResourceItem label="附件" value={summary.attachments} icon={Paperclip} />
          </div>
        </CardContent>
      </Card>

      <RecentActivity
        operations={summary.recentOperations ?? []}
        logins={summary.recentLogins ?? []}
      />
    </div>
  );
}

function ResourceItem({
  label,
  value,
  icon: Icon,
}: {
  label: string;
  value: number;
  icon: typeof Users;
}) {
  return (
    <div className="bg-muted/50 flex items-center gap-3 rounded-lg border p-4">
      <div className="bg-background flex size-9 items-center justify-center rounded-lg border">
        <Icon className="size-4" />
      </div>
      <div>
        <p className="text-muted-foreground text-xs">{label}</p>
        <p className="text-lg font-semibold">{formatNumber(value)}</p>
      </div>
    </div>
  );
}

function DashboardSkeleton() {
  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <Skeleton className="h-8 w-32" />
        <Skeleton className="h-4 w-72" />
      </div>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {Array.from({ length: 4 }).map((_, index) => (
          <Skeleton key={index} className="h-32 rounded-xl" />
        ))}
      </div>
      <div className="grid gap-6 xl:grid-cols-2">
        <Skeleton className="h-[360px] rounded-xl" />
        <Skeleton className="h-[360px] rounded-xl" />
      </div>
    </div>
  );
}
