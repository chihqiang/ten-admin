"use client";

import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { assignAccountRoles, resetAccountPassword } from "@/api/accounts";
import type { AccountItem } from "@/api/accounts";
import type { RoleOption } from "@/api/roles";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { ApiError } from "@/lib/client";

/** 账号操作弹窗公共参数。 */
interface AccountDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  account: AccountItem | null;
}

const passwordSchema = z.object({
  password: z.string().min(8, "新密码至少 8 位"),
});

type PasswordValues = z.infer<typeof passwordSchema>;

export function ResetPasswordDialog({ open, onOpenChange, account }: AccountDialogProps) {
  const queryClient = useQueryClient();
  const form = useForm<PasswordValues>({
    resolver: zodResolver(passwordSchema),
    defaultValues: { password: "" },
  });

  useEffect(() => {
    if (open) form.reset({ password: "" });
  }, [open, form]);

  const mutation = useMutation({
    mutationFn: (values: PasswordValues) => {
      if (!account) throw new Error("账号不存在");
      return resetAccountPassword(account.id, values.password);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["accounts"] });
      toast.success("密码已重置", {
        description: "该账号的现有会话已失效，需要使用新密码重新登录。",
      });
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "重置密码失败，请稍后重试";
      toast.error("重置密码失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>重置密码</DialogTitle>
          <DialogDescription>
            为账号 <span className="text-foreground font-medium">{account?.username}</span>{" "}
            设置新密码，保存后该账号的现有会话会失效。
          </DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <FormField
              control={form.control}
              name="password"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>新密码</FormLabel>
                  <FormControl>
                    <Input
                      type="password"
                      autoComplete="new-password"
                      placeholder="至少 8 位"
                      autoFocus
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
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
                确认重置
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}

const rolesSchema = z.object({
  roleIds: z.array(z.number()),
});

type RolesValues = z.infer<typeof rolesSchema>;

interface AssignRolesDialogProps extends AccountDialogProps {
  roleOptions: RoleOption[];
}

export function AssignRolesDialog({
  open,
  onOpenChange,
  account,
  roleOptions,
}: AssignRolesDialogProps) {
  const queryClient = useQueryClient();
  const form = useForm<RolesValues>({
    resolver: zodResolver(rolesSchema),
    defaultValues: { roleIds: [] },
  });

  useEffect(() => {
    if (open) {
      form.reset({ roleIds: account?.roles?.map((role) => role.id) ?? [] });
    }
  }, [open, account, form]);

  const mutation = useMutation({
    mutationFn: (values: RolesValues) => {
      if (!account) throw new Error("账号不存在");
      return assignAccountRoles(account.id, values.roleIds);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["accounts"] });
      toast.success("角色已更新");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存角色失败，请稍后重试";
      toast.error("保存角色失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>分配角色</DialogTitle>
          <DialogDescription>
            为账号 <span className="text-foreground font-medium">{account?.username}</span>{" "}
            选择角色，保存后立即生效。
          </DialogDescription>
        </DialogHeader>
        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <FormField
              control={form.control}
              name="roleIds"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>角色</FormLabel>
                  <div className="max-h-64 space-y-2 overflow-y-auto rounded-md border p-3">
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
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={mutation.isPending}
                onClick={() => onOpenChange(false)}
              >
                取消
              </Button>
              <Button type="submit" disabled={mutation.isPending || roleOptions.length === 0}>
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
