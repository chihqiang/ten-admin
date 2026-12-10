"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createUser, updateUser } from "@/api/users";
import type { UserGroupItem, UserItem } from "@/api/users";
import { ApiError } from "@/lib/client";
import { Button } from "@/components/ui/button";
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

const emailSchema = z.union([z.literal(""), z.email("邮箱格式不正确")]);

function buildSchema(isCreate: boolean) {
  return z
    .object({
      username: z.string().trim().optional(),
      password: z.string().optional(),
      nickname: z.string().trim(),
      phone: z.string().trim(),
      email: emailSchema,
      groupId: z.string(),
      status: z.string(),
    })
    .superRefine((values, ctx) => {
      if (!isCreate) return;
      const length = (values.username ?? "").trim().length;
      if (length < 2 || length > 64) {
        ctx.addIssue({ code: "custom", path: ["username"], message: "账号长度需为 2-64 位" });
      }
      if (!values.password || values.password.length < 8) {
        ctx.addIssue({ code: "custom", path: ["password"], message: "初始密码至少 8 位" });
      }
    });
}

type FormValues = z.infer<ReturnType<typeof buildSchema>>;

interface UserFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: UserItem | null;
  groupOptions: UserGroupItem[];
}

function defaultValues(user: UserItem | null): FormValues {
  return {
    username: user?.username ?? "",
    password: "",
    nickname: user?.nickname ?? "",
    phone: user?.phone ?? "",
    email: user?.email ?? "",
    groupId: String(user?.groupId ?? 0),
    status: String(user?.status ?? 1),
  };
}

export function UserFormDialog({ open, onOpenChange, user, groupOptions }: UserFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = user === null;
  const schema = useMemo(() => buildSchema(isCreate), [isCreate]);
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(user),
  });

  useEffect(() => {
    if (open) form.reset(defaultValues(user));
  }, [open, user, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      if (user) {
        return updateUser(user.id, {
          nickname: values.nickname,
          avatar: user.avatar ?? "",
          phone: values.phone,
          email: values.email,
          groupId: Number(values.groupId),
          status: Number(values.status),
        });
      }
      return createUser({
        username: (values.username ?? "").trim(),
        password: values.password ?? "",
        nickname: values.nickname,
        avatar: "",
        phone: values.phone,
        email: values.email,
        groupId: Number(values.groupId),
        status: Number(values.status),
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["users"] });
      toast.success(user ? "用户已更新" : "用户已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存用户失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增用户" : "编辑用户"}</DialogTitle>
          <DialogDescription>
            {isCreate ? "创建 C 端用户账号并归属到用户组。" : "修改用户的资料、用户组或状态。"}
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <div className="grid gap-4 sm:grid-cols-2">
              {isCreate ? (
                <FormField
                  control={form.control}
                  name="username"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>账号</FormLabel>
                      <FormControl>
                        <Input placeholder="2-64 位" autoComplete="off" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              ) : null}

              {isCreate ? (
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
              ) : null}

              <FormField
                control={form.control}
                name="nickname"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>昵称</FormLabel>
                    <FormControl>
                      <Input placeholder="选填" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="groupId"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>用户组</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue placeholder="选择用户组" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="0">无用户组</SelectItem>
                        {groupOptions.map((group) => (
                          <SelectItem key={group.id} value={String(group.id)}>
                            {group.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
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
                      <Input placeholder="选填" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="email"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>邮箱</FormLabel>
                    <FormControl>
                      <Input placeholder="选填" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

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
                        <SelectItem value="1">启用</SelectItem>
                        <SelectItem value="0">禁用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={mutation.isPending}
                onClick={() => onOpenChange(false)}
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
