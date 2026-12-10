"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createAccount, updateAccount } from "@/api/accounts";
import type { AccountItem } from "@/api/accounts";
import { AccountStatus } from "@/api/auth";
import type { RoleOption } from "@/api/roles";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ApiError } from "@/lib/client";
import type { FlatDeptOption } from "@/api/depts";
import { formatDeptLabel } from "@/api/depts";

const emailSchema = z.union([z.literal(""), z.email("邮箱格式不正确")]);

function buildSchema(isCreate: boolean) {
  return z
    .object({
      username: z.string().trim().optional(),
      password: z.string().optional(),
      nickname: z.string().trim(),
      email: emailSchema,
      phone: z.string().trim(),
      status: z.string(),
      deptId: z.string(),
      roleIds: z.array(z.number()),
      mustChangePassword: z.boolean(),
    })
    .superRefine((values, ctx) => {
      if (!isCreate) return;
      if (!values.username) {
        ctx.addIssue({ code: "custom", path: ["username"], message: "请输入账号" });
      }
      if (!values.password || values.password.length < 8) {
        ctx.addIssue({ code: "custom", path: ["password"], message: "初始密码至少 8 位" });
      }
    });
}

type FormValues = z.infer<ReturnType<typeof buildSchema>>;

interface AccountFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  account: AccountItem | null;
  deptOptions: FlatDeptOption[];
  roleOptions: RoleOption[];
}

function defaultValues(account: AccountItem | null): FormValues {
  return {
    username: account?.username ?? "",
    password: "",
    nickname: account?.nickname ?? "",
    email: account?.email ?? "",
    phone: account?.phone ?? "",
    status: String(account?.status ?? AccountStatus.Enabled),
    deptId: String(account?.deptId ?? 0),
    roleIds: account?.roles?.map((role) => role.id) ?? [],
    mustChangePassword: true,
  };
}

export function AccountFormDialog({
  open,
  onOpenChange,
  account,
  deptOptions,
  roleOptions,
}: AccountFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = account === null;
  const formSchema = useMemo(() => buildSchema(isCreate), [isCreate]);
  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: defaultValues(account),
  });

  useEffect(() => {
    if (open) form.reset(defaultValues(account));
  }, [open, account, form]);

  const mutation = useMutation({
    mutationFn: async (values: FormValues) => {
      if (account) {
        return updateAccount(account.id, {
          nickname: values.nickname,
          email: values.email,
          phone: values.phone,
          status: Number(values.status) as AccountStatus,
          deptId: Number(values.deptId),
        });
      }
      return createAccount({
        username: values.username ?? "",
        password: values.password ?? "",
        nickname: values.nickname,
        email: values.email,
        phone: values.phone,
        status: Number(values.status) as AccountStatus,
        deptId: Number(values.deptId),
        roleIds: values.roleIds,
        mustChangePassword: values.mustChangePassword,
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["accounts"] });
      toast.success(account ? "账号已更新" : "账号已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存账号失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增账号" : "编辑账号"}</DialogTitle>
          <DialogDescription>
            {isCreate
              ? "创建账号后可继续分配角色和调整部门。"
              : "编辑账号的基础资料和状态，角色请使用“分配角色”。"}
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            {isCreate ? (
              <>
                <FormField
                  control={form.control}
                  name="username"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>账号</FormLabel>
                      <FormControl>
                        <Input autoComplete="off" placeholder="登录账号" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="password"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>初始密码</FormLabel>
                      <FormControl>
                        <Input
                          type="password"
                          autoComplete="new-password"
                          placeholder="至少 8 位"
                          {...field}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </>
            ) : null}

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

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>状态</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value={String(AccountStatus.Enabled)}>启用</SelectItem>
                        <SelectItem value={String(AccountStatus.Disabled)}>禁用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="deptId"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>部门</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue placeholder="未分配" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="0">未分配</SelectItem>
                        {deptOptions.map((dept) => (
                          <SelectItem key={dept.id} value={String(dept.id)}>
                            {formatDeptLabel(dept)}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {isCreate ? (
              <>
                <FormField
                  control={form.control}
                  name="roleIds"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>角色</FormLabel>
                      <div className="max-h-36 space-y-2 overflow-y-auto rounded-md border p-3">
                        {roleOptions.length === 0 ? (
                          <p className="text-muted-foreground text-xs">暂无可分配角色</p>
                        ) : (
                          roleOptions.map((role) => {
                            const checked = field.value.includes(role.id);
                            return (
                              <label
                                key={role.id}
                                className="flex cursor-pointer items-center gap-2 text-sm"
                              >
                                <Checkbox
                                  checked={checked}
                                  onCheckedChange={(value) =>
                                    field.onChange(
                                      value === true
                                        ? [...field.value, role.id]
                                        : field.value.filter((id) => id !== role.id)
                                    )
                                  }
                                />
                                <span>{role.name}</span>
                                <span className="text-muted-foreground text-xs">{role.code}</span>
                              </label>
                            );
                          })
                        )}
                      </div>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={form.control}
                  name="mustChangePassword"
                  render={({ field }) => (
                    <FormItem className="flex flex-row items-center gap-2 space-y-0">
                      <FormControl>
                        <Checkbox
                          checked={field.value}
                          onCheckedChange={(value) => field.onChange(value === true)}
                        />
                      </FormControl>
                      <FormLabel className="cursor-pointer font-normal">
                        首次登录需要修改密码
                      </FormLabel>
                    </FormItem>
                  )}
                />
              </>
            ) : null}

            <DialogFooter className="pt-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={mutation.isPending}
              >
                取消
              </Button>
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
                保存
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
