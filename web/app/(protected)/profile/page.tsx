"use client";

import { PERMISSIONS } from "@/types/auth";
import { useMemo, useState } from "react";
import Link from "next/link";
import { useRouter } from "nextjs-toploader/app";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowRight,
  Camera,
  KeyRound,
  Loader2,
  LogOut,
  Monitor,
  Save,
} from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { logout, logoutAll, updateProfile } from "@/api/auth";
import type { ProfileResult } from "@/api/auth";
import { uploadAttachment } from "@/api/attachments";
import { listSessions, revokeSession } from "@/api/sessions";
import type { SessionItem } from "@/api/sessions";
import { ApiError } from "@/lib/client";
import { resetAuthSession } from "@/lib/session";
import { ChangePasswordDialog } from "@/components/custom/auth/change-password-dialog";
import { PasskeySettings } from "@/components/custom/auth/passkey-settings";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Skeleton } from "@/components/ui/skeleton";
import { ROUTES } from "@/types/route";
import { formatDateTime, formatRelativeTime } from "@/lib/format";
import { cn } from "@/lib/utils";
import { getSessionId } from "@/lib/jwt";
import { usePermission } from "@/hooks/use-permission";
import { useAuthStore } from "@/lib/stores";
import { ImageUploadButton } from "@/components/common/image-upload-button";

const profileSchema = z.object({
  nickname: z.string().trim().max(64, "昵称不能超过 64 个字符"),
  email: z.union([z.literal(""), z.email("邮箱格式不正确")]),
  phone: z.string().trim().max(32, "手机号不能超过 32 个字符"),
  avatar: z.string(),
});

type FormValues = z.infer<typeof profileSchema>;

export default function ProfilePage() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const account = useAuthStore((state) => state.account);
  const roles = useAuthStore((state) => state.roles);
  const token = useAuthStore((state) => state.token);
  const setAccount = useAuthStore((state) => state.setAccount);
  const [passwordOpen, setPasswordOpen] = useState(false);
  const [logoutAllOpen, setLogoutAllOpen] = useState(false);
  const [revokeTarget, setRevokeTarget] = useState<SessionItem | null>(null);
  const canReadSessions = usePermission(PERMISSIONS.sessionList);
  const canRevokeSessions = usePermission(PERMISSIONS.sessionDelete);
  const currentSessionId = useMemo(() => getSessionId(token), [token]);

  const form = useForm<FormValues>({
    resolver: zodResolver(profileSchema),
    values: account
      ? {
          nickname: account.nickname ?? "",
          email: account.email ?? "",
          phone: account.phone ?? "",
          avatar: account.avatar ?? "",
        }
      : undefined,
  });
  const avatar = useWatch({ control: form.control, name: "avatar" });

  // 头像先上传拿到 URL，再随资料一起保存。
  const uploadMutation = useMutation({
    mutationFn: uploadAttachment,
    onSuccess: (attachment) => {
      form.setValue("avatar", attachment.url, { shouldDirty: true });
      toast.success("头像已上传", { description: "保存资料后生效。" });
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "头像上传失败，请稍后重试";
      toast.error("上传失败", { description: message });
    },
  });

  const updateMutation = useMutation({
    mutationFn: updateProfile,
    onSuccess: (updated) => {
      // 同步更新本地账号状态与 profile 查询缓存，避免页面出现两份不一致的数据。
      setAccount(updated);
      if (token) {
        queryClient.setQueryData<ProfileResult>(
          ["auth", "profile", token],
          (current) => (current ? { ...current, account: updated } : current)
        );
      }
      void queryClient.invalidateQueries({ queryKey: ["auth", "profile"] });
      form.reset({
        nickname: updated.nickname ?? "",
        email: updated.email ?? "",
        phone: updated.phone ?? "",
        avatar: updated.avatar ?? "",
      });
      toast.success("个人资料已更新");
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存资料失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  // 退出全部会话后本地状态与缓存一起清空，再回到登录页。
  const logoutAllMutation = useMutation({
    mutationFn: logoutAll,
    onSuccess: () => {
      resetAuthSession();
      setLogoutAllOpen(false);
      toast.success("已退出全部会话", { description: "请重新登录。" });
      router.replace(ROUTES.login);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "退出全部会话失败，请稍后重试";
      toast.error("操作失败", { description: message });
    },
  });

  // 退出单个登录设备；退出当前设备时同步清理本地登录态并回到登录页。
  const revokeSessionMutation = useMutation({
    mutationFn: (target: SessionItem) =>
      target.sessionId === currentSessionId ? logout() : revokeSession(target.sessionId),
    onSuccess: (_result, target) => {
      setRevokeTarget(null);
      if (target.sessionId === currentSessionId) {
        resetAuthSession();
        toast.success("已退出当前设备", { description: "请重新登录。" });
        router.replace(ROUTES.login);
        return;
      }
      toast.success("已退出该设备", { description: "该设备需要重新登录。" });
      void queryClient.invalidateQueries({ queryKey: ["profile", "sessions"] });
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "退出设备失败，请稍后重试";
      toast.error("操作失败", { description: message });
    },
  });

  // 最近登录设备只有具备会话查看权限时才请求。
  const sessionsQuery = useQuery({
    queryKey: ["profile", "sessions", account?.id],
    queryFn: () =>
      listSessions({
        page: 1,
        size: 5,
        accountId: account!.id,
      }),
    enabled: canReadSessions && Boolean(account?.id),
  });

  if (!account) return null;

  const displayName = account.nickname || account.username;
  const initials = displayName.slice(0, 1).toUpperCase();


  return (
    <div className="space-y-5">
      <div className="grid gap-5 lg:grid-cols-[320px_minmax(0,1fr)]">
        <Card className="h-fit">
          <CardContent className="flex flex-col items-center pt-6 text-center">
            <Avatar className="size-24">
              {avatar ? <AvatarImage src={avatar} alt={displayName} /> : null}
              <AvatarFallback className="text-2xl">{initials}</AvatarFallback>
            </Avatar>
            <h2 className="mt-4 text-lg font-semibold">{displayName}</h2>
            <p className="text-muted-foreground text-sm">@{account.username}</p>

            <div className="mt-3 flex flex-wrap justify-center gap-1.5">
              {roles.length > 0 ? (
                roles.map((role) => (
                  <Badge key={role} variant="secondary" className="font-normal">
                    {role}
                  </Badge>
                ))
              ) : (
                <Badge variant="outline" className="font-normal">
                  无角色
                </Badge>
              )}
            </div>

            <Separator className="my-5" />

            <dl className="w-full space-y-3 text-left text-sm">
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">账号 ID</dt>
                <dd className="font-mono text-xs">#{account.id}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">邮箱</dt>
                <dd className="truncate">{account.email || "-"}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">手机</dt>
                <dd className="truncate">{account.phone || "-"}</dd>
              </div>
              <div className="flex items-center justify-between gap-3">
                <dt className="text-muted-foreground">创建时间</dt>
                <dd className="text-xs">{formatDateTime(account.createdAt)}</dd>
              </div>
            </dl>
          </CardContent>
        </Card>

        <Tabs defaultValue="profile" className="gap-4">
          <TabsList className="w-full">
            <TabsTrigger value="profile">个人资料</TabsTrigger>
            <TabsTrigger value="security">账号安全</TabsTrigger>
            {canReadSessions ? <TabsTrigger value="devices">登录设备</TabsTrigger> : null}
          </TabsList>

          <TabsContent value="profile">
          <Card>
            <CardContent className="pt-6">
              <p className="text-muted-foreground mb-5 text-sm">
                更新昵称、邮箱、手机号和个人头像。
              </p>
              <Form {...form}>
                <form
                  className="space-y-5"
                  onSubmit={form.handleSubmit((values) => updateMutation.mutate(values))}
                  noValidate
                >
                  <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
                    <Avatar className="size-16">
                      {avatar ? <AvatarImage src={avatar} alt={displayName} /> : null}
                      <AvatarFallback className="text-lg">{initials}</AvatarFallback>
                    </Avatar>
                    <div className="flex flex-wrap items-center gap-2">
                      <ImageUploadButton
                        label="更换头像"
                        icon={<Camera className="size-4" />}
                        uploading={uploadMutation.isPending}
                        variant="outline"
                        onFile={(file) => uploadMutation.mutate(file)}
                      />
                    </div>
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <FormField
                      control={form.control}
                      name="nickname"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>昵称</FormLabel>
                          <FormControl>
                            <Input placeholder="显示名称" {...field} />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    <FormField
                      control={form.control}
                      name="phone"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>手机</FormLabel>
                          <FormControl>
                            <Input placeholder="可选" {...field} />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </div>

                  <FormField
                    control={form.control}
                    name="email"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>邮箱</FormLabel>
                        <FormControl>
                          <Input type="email" placeholder="可选" {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <Button type="submit" disabled={updateMutation.isPending}>
                    {updateMutation.isPending ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : (
                      <Save className="size-4" />
                    )}
                    保存资料
                  </Button>
                </form>
              </Form>
            </CardContent>
          </Card>
          </TabsContent>

          <TabsContent value="security">
          <Card>
            <CardContent className="space-y-1 pt-6">
              <p className="text-muted-foreground mb-2 text-sm">
                修改密码或管理 Passkey 等登录方式。
              </p>
              <div className="flex flex-col justify-between gap-3 py-3 sm:flex-row sm:items-center">
                <div>
                  <p className="text-sm font-medium">修改密码</p>
                  <p className="text-muted-foreground mt-1 text-xs">
                    修改成功后需要重新登录。
                  </p>
                </div>
                <Button type="button" variant="outline" size="sm" onClick={() => setPasswordOpen(true)}>
                  <KeyRound className="size-4" />
                  修改密码
                </Button>
              </div>
              <Separator />
              <PasskeySettings />
            </CardContent>
          </Card>
          </TabsContent>

          {canReadSessions ? (
            <TabsContent value="devices">
            <Card className="gap-0 overflow-hidden py-0">
              <CardHeader className="border-b border-border/60 px-5 py-5 sm:px-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div className="space-y-1">
                    <CardTitle className="flex items-center gap-2.5">
                      <span className="bg-primary/10 text-primary flex size-8 items-center justify-center rounded-lg">
                        <Monitor className="size-4" />
                      </span>
                      最近登录设备
                    </CardTitle>
                    <CardDescription className="sm:pl-10.5">
                      当前账号最近活跃的登录会话；可在此退出所有已登录设备。
                    </CardDescription>
                  </div>
                  <div className="flex flex-wrap items-center gap-2 sm:pl-0">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      className="text-destructive hover:bg-destructive/10 hover:text-destructive border-destructive/25"
                      onClick={() => setLogoutAllOpen(true)}
                    >
                      <LogOut className="size-4" />
                      全部退出
                    </Button>
                    <Button asChild variant="ghost" size="sm">
                      <Link href={ROUTES.online}>
                        查看全部
                        <ArrowRight className="size-4" />
                      </Link>
                    </Button>
                  </div>
                </div>
              </CardHeader>
              <CardContent className="px-5 py-5 sm:px-6">
                {sessionsQuery.isPending ? (
                  <div className="space-y-2">
                    <Skeleton className="h-[76px] w-full rounded-xl" />
                    <Skeleton className="h-[76px] w-full rounded-xl" />
                  </div>
                ) : sessionsQuery.isError && !sessionsQuery.data ? (
                  <div className="flex flex-col items-center gap-2 rounded-xl border border-dashed py-10 text-center">
                    <p className="text-muted-foreground text-sm">登录设备加载失败</p>
                    <Button type="button" variant="outline" size="sm" onClick={() => void sessionsQuery.refetch()}>
                      重新加载
                    </Button>
                  </div>
                ) : ((sessionsQuery.data?.list ?? []).length) === 0 ? (
                  <div className="flex flex-col items-center gap-2 rounded-xl border border-dashed py-10 text-center">
                    <Monitor className="text-muted-foreground/50 size-5" />
                    <p className="text-muted-foreground text-sm">暂无登录设备</p>
                  </div>
                ) : (
                  <ul className="space-y-2">
                    {sessionsQuery.data?.list.map((session) => {
                      const current = session.sessionId === currentSessionId;
                      return (
                        <li
                          key={session.sessionId}
                          className={cn(
                            "relative flex items-start gap-3 overflow-hidden rounded-xl border px-4 py-3.5 transition-colors",
                            current
                              ? "border-primary/45 bg-primary/[0.07] shadow-primary/10 pr-5 shadow-sm ring-1 ring-primary/15"
                              : "border-border/60 bg-muted/20 hover:bg-muted/40"
                          )}
                        >
                          {current ? (
                            <span
                              aria-hidden
                              className="bg-primary absolute inset-y-3 left-0 w-1 rounded-r-full"
                            />
                          ) : null}
                          <div
                            className={cn(
                              "mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg",
                              current
                                ? "bg-primary text-primary-foreground shadow-primary/20 shadow-sm"
                                : "bg-muted text-muted-foreground"
                            )}
                          >
                            <Monitor className="size-4" />
                          </div>
                          <div className="min-w-0 flex-1">
                            <div className="flex flex-wrap items-center gap-2">
                              <span
                                className={cn(
                                  "font-mono text-sm",
                                  current ? "text-foreground font-semibold" : "font-medium"
                                )}
                              >
                                {session.ip || "-"}
                              </span>
                              {current ? (
                                <Badge className="border-primary/25 bg-primary/12 text-primary gap-1.5 text-[10px] font-semibold">
                                  <span className="bg-primary size-1.5 rounded-full" />
                                  当前设备
                                </Badge>
                              ) : null}
                            </div>
                            <p
                              className="text-muted-foreground mt-1 truncate text-xs"
                              title={session.userAgent}
                            >
                              {session.userAgent || "未知客户端"}
                            </p>
                            <div className="text-muted-foreground mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px]">
                              <span>最近活跃 {formatRelativeTime(session.lastSeenAt)}</span>
                              <span>登录于 {formatDateTime(session.createdAt)}</span>
                            </div>
                          </div>
                          {current || canRevokeSessions ? (
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className="text-muted-foreground hover:bg-destructive/10 hover:text-destructive shrink-0 gap-1.5 self-center"
                              aria-label={`退出 ${session.ip || "该设备"}`}
                              onClick={() => setRevokeTarget(session)}
                            >
                              <LogOut className="size-3.5" />
                              退出
                            </Button>
                          ) : null}
                        </li>
                      );
                    })}
                  </ul>
                )}
              </CardContent>
            </Card>
            </TabsContent>
          ) : null}
        </Tabs>
      </div>

      <ChangePasswordDialog open={passwordOpen} onOpenChange={setPasswordOpen} />

      <AlertDialog
        open={Boolean(revokeTarget)}
        onOpenChange={(open) => {
          if (!open && !revokeSessionMutation.isPending) setRevokeTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {revokeTarget?.sessionId === currentSessionId ? "退出当前设备" : "退出该设备"}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {revokeTarget?.sessionId === currentSessionId
                ? "退出后当前设备将返回登录页，需要重新登录。"
                : "退出后该设备上的登录会话将立即失效，需要重新登录。"}
              {revokeTarget ? (
                <span className="text-muted-foreground mt-2 block truncate font-mono text-xs">
                  {revokeTarget.ip || "-"} · {formatDateTime(revokeTarget.createdAt)}
                </span>
              ) : null}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={revokeSessionMutation.isPending}>取消</AlertDialogCancel>
            <AlertDialogAction
              disabled={revokeSessionMutation.isPending}
              className="bg-destructive text-white hover:bg-destructive/90"
              onClick={(event) => {
                event.preventDefault();
                if (revokeTarget) revokeSessionMutation.mutate(revokeTarget);
              }}
            >
              {revokeSessionMutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
              确认退出
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      <AlertDialog open={logoutAllOpen} onOpenChange={setLogoutAllOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>退出全部会话</AlertDialogTitle>
            <AlertDialogDescription>
              将强制下线当前账号的所有在线会话，包括当前设备。操作后需要重新登录。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={logoutAllMutation.isPending}>取消</AlertDialogCancel>
            <AlertDialogAction
              disabled={logoutAllMutation.isPending}
              className="bg-destructive text-white hover:bg-destructive/90"
              onClick={(event) => {
                event.preventDefault();
                logoutAllMutation.mutate();
              }}
            >
              {logoutAllMutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
              全部退出
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
