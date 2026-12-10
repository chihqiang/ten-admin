"use client";

import { LogIn, ScrollText } from "lucide-react";

import type { LoginLog, OperationLog } from "@/api/audit";
import { Badge } from "@/components/ui/badge";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { formatDateTime, formatDuration } from "@/lib/format";

interface OperationLogDetailDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  log: OperationLog | null;
}

export function OperationLogDetailDialog({
  open,
  onOpenChange,
  log,
}: OperationLogDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <ScrollText className="size-4" />
            操作日志详情
          </DialogTitle>
          <DialogDescription>完整的请求、目标和执行结果信息。</DialogDescription>
        </DialogHeader>

        {log ? (
          <div className="space-y-4">
            <div className="flex flex-wrap gap-2">
              <Badge variant="outline" className="font-mono">
                {log.method}
              </Badge>
              <Badge variant={log.status >= 200 && log.status < 300 ? "secondary" : "destructive"}>
                {log.status}
              </Badge>
              <Badge variant="outline">耗时 {formatDuration(log.durationMs)}</Badge>
            </div>

            <dl className="grid gap-3 text-sm">
              <Detail label="操作账号" value={`${log.username || "-"} (#${log.accountId})`} />
              <Detail label="操作时间" value={formatDateTime(log.createdAt)} />
              <Detail label="路由动作" value={log.action || "-"} mono />
              <Detail
                label="操作目标"
                value={
                  log.targetType
                    ? `${log.targetType}${log.targetId ? ` #${log.targetId}` : ""}`
                    : "-"
                }
              />
              <Detail label="IP 地址" value={log.ip || "-"} mono />
              <Detail label="Request ID" value={log.requestId || "-"} mono />
              <Detail label="User-Agent" value={log.userAgent || "-"} />
              {log.requestBody ? (
                <div className="space-y-1">
                  <dt className="text-muted-foreground text-xs">提交内容</dt>
                  <dd>
                    <pre className="bg-muted max-h-60 overflow-auto rounded-md p-2 font-mono text-xs whitespace-pre-wrap break-words">
                      {formatRequestBody(log.requestBody)}
                    </pre>
                  </dd>
                </div>
              ) : null}
              {log.error ? (
                <div className="space-y-1">
                  <dt className="text-muted-foreground text-xs">错误信息</dt>
                  <dd className="bg-destructive/10 text-destructive rounded-md p-2 text-xs break-words">
                    {log.error}
                  </dd>
                </div>
              ) : null}
            </dl>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}

interface LoginLogDetailDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  log: LoginLog | null;
}

export function LoginLogDetailDialog({
  open,
  onOpenChange,
  log,
}: LoginLogDetailDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <LogIn className="size-4" />
            登录日志详情
          </DialogTitle>
          <DialogDescription>登录尝试的账号、来源和结果信息。</DialogDescription>
        </DialogHeader>

        {log ? (
          <div className="space-y-4">
            <Badge variant={log.success ? "secondary" : "destructive"}>
              {log.success ? "登录成功" : "登录失败"}
            </Badge>
            <dl className="grid gap-3 text-sm">
              <Detail label="账号" value={`${log.username || "-"} (#${log.accountId})`} />
              <Detail label="登录时间" value={formatDateTime(log.createdAt)} />
              <Detail label="IP 地址" value={log.ip || "-"} mono />
              <Detail label="失败原因" value={log.reason || "正常登录"} />
              <Detail label="Request ID" value={log.requestId || "-"} mono />
              <Detail label="User-Agent" value={log.userAgent || "-"} />
            </dl>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}

function Detail({
  label,
  value,
  mono = false,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div className="grid gap-1 border-b pb-3 last:border-0">
      <dt className="text-muted-foreground text-xs">{label}</dt>
      <dd className={`break-words ${mono ? "font-mono text-xs" : ""}`}>{value}</dd>
    </div>
  );
}

// formatRequestBody 尽量把脱敏后的 JSON 格式化展示；解析失败时按原文显示。
function formatRequestBody(value: string) {
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}
