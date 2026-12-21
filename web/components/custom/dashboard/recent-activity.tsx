import { LogIn, ScrollText } from "lucide-react";

import type { LoginLog, OperationLog } from "@/api/dashboard";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { formatDuration, formatRelativeTime } from "@/lib/format";

export function RecentActivity({
  operations,
  logins,
}: {
  operations: OperationLog[];
  logins: LoginLog[];
}) {
  return (
    <div className="grid gap-6 xl:grid-cols-2">
      <Card className="gap-3">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <ScrollText className="size-4" />
            最近操作
          </CardTitle>
          <CardDescription>最新 10 条写操作审计记录。</CardDescription>
        </CardHeader>
        <CardContent>
          {operations.length === 0 ? (
            <Empty text="暂无操作记录" />
          ) : (
            <ul className="-mx-2 divide-y">
              {operations.map((operation) => (
                <li key={operation.id} className="group flex items-start gap-3 rounded-lg px-2 py-3 transition-colors first:pt-2 last:pb-2 hover:bg-muted/40">
                  <div className="bg-muted text-muted-foreground group-hover:bg-primary/10 group-hover:text-primary mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg transition-colors">
                    <ScrollText className="size-3.5" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <p className="truncate text-sm font-medium">{operation.username || "未知账号"}</p>
                      <Badge variant={operation.status < 400 ? "secondary" : "destructive"}>
                        {operation.status}
                      </Badge>
                    </div>
                    <p className="text-muted-foreground mt-1 truncate text-xs">
                      {operation.action || operation.method}
                    </p>
                    <p className="text-muted-foreground mt-1 text-[11px]">
                      {formatRelativeTime(operation.createdAt)}
                      {operation.durationMs ? ` · ${formatDuration(operation.durationMs)}` : ""}
                    </p>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>

      <Card className="gap-3">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <LogIn className="size-4" />
            最近登录
          </CardTitle>
          <CardDescription>最新 10 条登录尝试记录。</CardDescription>
        </CardHeader>
        <CardContent>
          {logins.length === 0 ? (
            <Empty text="暂无登录记录" />
          ) : (
            <ul className="-mx-2 divide-y">
              {logins.map((login) => (
                <li key={login.id} className="group flex items-start gap-3 rounded-lg px-2 py-3 transition-colors first:pt-2 last:pb-2 hover:bg-muted/40">
                  <div className="bg-muted text-muted-foreground group-hover:bg-primary/10 group-hover:text-primary mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg transition-colors">
                    <LogIn className="size-3.5" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <p className="truncate text-sm font-medium">{login.username || "未知账号"}</p>
                      <Badge variant={login.success ? "secondary" : "destructive"}>
                        {login.success ? "成功" : "失败"}
                      </Badge>
                    </div>
                    <p className="text-muted-foreground mt-1 truncate text-xs">
                      {login.ip || "-"} · {login.reason || "正常登录"}
                    </p>
                    <p className="text-muted-foreground mt-1 text-[11px]">
                      {formatRelativeTime(login.createdAt)}
                    </p>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

function Empty({ text }: { text: string }) {
  return (
    <div className="text-muted-foreground flex h-32 items-center justify-center text-sm">
      {text}
    </div>
  );
}
