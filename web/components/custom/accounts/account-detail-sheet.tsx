"use client";

import { PERMISSIONS } from "@/types/auth";
import { useQuery } from "@tanstack/react-query";
import {
  Building2,
  CheckCircle2,
  KeyRound,
  Mail,
  Phone,
  RotateCw,
  ShieldAlert,
  UserRound,
} from "lucide-react";

import { getAccount } from "@/api/accounts";
import { listLogins, listOperations } from "@/api/audit";
import { AccountStatus } from "@/api/auth";
import { ApiError } from "@/lib/client";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { usePermission } from "@/hooks/use-permission";
import { formatDateTime, formatDuration, formatRelativeTime } from "@/lib/format";

interface AccountDetailSheetProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  accountId: number | null;
  deptNameById: Map<number, string>;
}

export function AccountDetailSheet({
  open,
  onOpenChange,
  accountId,
  deptNameById,
}: AccountDetailSheetProps) {
  const accountQuery = useQuery({
    queryKey: ["accounts", "detail", accountId],
    queryFn: () => getAccount(accountId!),
    enabled: open && Boolean(accountId),
  });

  const account = accountQuery.data;
  const canReadOperations = usePermission(PERMISSIONS.auditOperationList);
  const canReadLogins = usePermission(PERMISSIONS.auditLoginList);

  const operationsQuery = useQuery({
    queryKey: ["accounts", "detail", accountId, "operations"],
    queryFn: () =>
      listOperations({
        page: 1,
        size: 5,
        accountId: accountId!,
      }),
    enabled: open && Boolean(accountId) && canReadOperations,
  });

  const loginsQuery = useQuery({
    queryKey: ["accounts", "detail", accountId, "logins"],
    queryFn: () =>
      listLogins({
        page: 1,
        size: 5,
        username: account?.username,
      }),
    enabled: open && Boolean(account?.username) && canReadLogins,
  });

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="w-full overflow-y-auto p-0 sm:max-w-lg">
        <SheetHeader className="border-b p-6">
          <SheetTitle>账号详情</SheetTitle>
          <SheetDescription>查看账号资料、部门和角色信息。</SheetDescription>
        </SheetHeader>

        {accountQuery.isPending ? (
          <div className="space-y-4 p-6">
            <div className="flex items-center gap-3">
              <Skeleton className="size-14 rounded-full" />
              <div className="space-y-2">
                <Skeleton className="h-5 w-32" />
                <Skeleton className="h-4 w-24" />
              </div>
            </div>
            <Skeleton className="h-32 w-full" />
            <Skeleton className="h-24 w-full" />
          </div>
        ) : accountQuery.isError ? (
          <div className="flex flex-col items-center gap-3 p-10 text-center">
            <p className="text-muted-foreground text-sm">
              {accountQuery.error instanceof ApiError
                ? accountQuery.error.message
                : "账号详情加载失败"}
            </p>
            <Button type="button" variant="outline" size="sm" onClick={() => void accountQuery.refetch()}>
              <RotateCw className="size-4" />
              重试
            </Button>
          </div>
        ) : account ? (
          <div className="space-y-5 p-6">
            <div className="flex items-center gap-3">
              <Avatar className="size-14">
                {account.avatar ? <AvatarImage src={account.avatar} alt={account.username} /> : null}
                <AvatarFallback>
                  {(account.nickname || account.username).slice(0, 1).toUpperCase()}
                </AvatarFallback>
              </Avatar>
              <div className="min-w-0">
                <p className="truncate text-base font-semibold">
                  {account.nickname || account.username}
                </p>
                <p className="text-muted-foreground text-sm">@{account.username}</p>
              </div>
            </div>

            <div className="flex flex-wrap gap-2">
              <Badge variant={account.status === AccountStatus.Enabled ? "secondary" : "destructive"}>
                {account.status === AccountStatus.Enabled ? "启用" : "禁用"}
              </Badge>
              {account.mustChangePassword ? (
                <Badge variant="destructive" className="gap-1 font-normal">
                  <ShieldAlert className="size-3" />
                  需修改密码
                </Badge>
              ) : (
                <Badge variant="outline" className="gap-1 font-normal">
                  <CheckCircle2 className="size-3" />
                  密码正常
                </Badge>
              )}
              {account.roles?.map((role) => (
                <Badge key={role.id} variant="outline" className="font-normal">
                  {role.name || role.code}
                </Badge>
              ))}
            </div>

            <Tabs defaultValue="info" className="gap-4">
              <TabsList className="w-full">
                <TabsTrigger value="info">基本信息</TabsTrigger>
                {canReadOperations ? <TabsTrigger value="operations">最近操作</TabsTrigger> : null}
                {canReadLogins ? <TabsTrigger value="logins">最近登录</TabsTrigger> : null}
              </TabsList>

              <TabsContent value="info" className="space-y-5 pt-1">
                <dl className="space-y-4 text-sm">
                  <DetailRow icon={UserRound} label="账号 ID" value={`#${account.id}`} />
                  <DetailRow
                    icon={Building2}
                    label="部门"
                    value={deptNameById.get(account.deptId) ?? "未分配"}
                  />
                  <DetailRow icon={Mail} label="邮箱" value={account.email || "-"} />
                  <DetailRow icon={Phone} label="手机" value={account.phone || "-"} />
                  <DetailRow
                    icon={KeyRound}
                    label="密码修改时间"
                    value={formatDateTime(account.passwordChangedAt)}
                  />
                </dl>

                <dl className="space-y-3 border-t pt-4 text-sm">
                  <div className="flex items-center justify-between gap-3">
                    <dt className="text-muted-foreground">创建时间</dt>
                    <dd className="text-xs">{formatDateTime(account.createdAt)}</dd>
                  </div>
                  <div className="flex items-center justify-between gap-3">
                    <dt className="text-muted-foreground">更新时间</dt>
                    <dd className="text-xs">{formatDateTime(account.updatedAt)}</dd>
                  </div>
                </dl>
              </TabsContent>

              {canReadOperations ? (
                <TabsContent value="operations" className="pt-1">
                  {operationsQuery.isPending ? (
                    <div className="space-y-2">
                      <Skeleton className="h-9 w-full" />
                      <Skeleton className="h-9 w-full" />
                    </div>
                  ) : operationsQuery.isError ? (
                    <p className="text-muted-foreground py-6 text-center text-xs">
                      操作记录加载失败
                    </p>
                  ) : ((operationsQuery.data?.list ?? []).length) === 0 ? (
                    <p className="text-muted-foreground py-6 text-center text-xs">
                      暂无操作记录
                    </p>
                  ) : (
                    <ul className="space-y-2">
                      {operationsQuery.data?.list.map((operation) => (
                        <li key={operation.id} className="bg-muted/40 rounded-lg border p-3">
                          <div className="flex items-center gap-2">
                            <Badge variant="outline" className="font-mono text-[10px]">
                              {operation.method}
                            </Badge>
                            <span className="truncate text-xs">{operation.action}</span>
                            <Badge
                              variant={
                                operation.status >= 200 && operation.status < 300
                                  ? "secondary"
                                  : "destructive"
                              }
                              className="ml-auto text-[10px]"
                            >
                              {operation.status}
                            </Badge>
                          </div>
                          <p className="text-muted-foreground mt-1.5 text-[11px]">
                            {formatRelativeTime(operation.createdAt)}
                            {operation.durationMs ? ` · ${formatDuration(operation.durationMs)}` : ""}
                          </p>
                        </li>
                      ))}
                    </ul>
                  )}
                </TabsContent>
              ) : null}

              {canReadLogins ? (
                <TabsContent value="logins" className="pt-1">
                  {loginsQuery.isPending ? (
                    <div className="space-y-2">
                      <Skeleton className="h-9 w-full" />
                      <Skeleton className="h-9 w-full" />
                    </div>
                  ) : loginsQuery.isError ? (
                    <p className="text-muted-foreground py-6 text-center text-xs">
                      登录记录加载失败
                    </p>
                  ) : ((loginsQuery.data?.list ?? []).length) === 0 ? (
                    <p className="text-muted-foreground py-6 text-center text-xs">
                      暂无登录记录
                    </p>
                  ) : (
                    <ul className="space-y-2">
                      {loginsQuery.data?.list.map((login) => (
                        <li key={login.id} className="bg-muted/40 rounded-lg border p-3">
                          <div className="flex items-center gap-2">
                            <Badge variant={login.success ? "secondary" : "destructive"}>
                              {login.success ? "成功" : "失败"}
                            </Badge>
                            <span className="text-muted-foreground truncate text-xs">
                              {login.ip || "-"}
                            </span>
                            <span className="text-muted-foreground ml-auto text-[11px]">
                              {formatRelativeTime(login.createdAt)}
                            </span>
                          </div>
                          {!login.success && login.reason ? (
                            <p className="text-muted-foreground mt-1.5 text-[11px]">
                              {login.reason}
                            </p>
                          ) : null}
                        </li>
                      ))}
                    </ul>
                  )}
                </TabsContent>
              ) : null}
            </Tabs>
          </div>
        ) : null}
      </SheetContent>
    </Sheet>
  );
}

function DetailRow({
  icon: Icon,
  label,
  value,
}: {
  icon: typeof UserRound;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-start gap-3">
      <Icon className="text-muted-foreground mt-0.5 size-4 shrink-0" />
      <div className="min-w-0 flex-1">
        <dt className="text-muted-foreground text-xs">{label}</dt>
        <dd className="mt-0.5 break-words">{value}</dd>
      </div>
    </div>
  );
}
