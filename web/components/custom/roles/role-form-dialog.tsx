"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createRole, updateRole, DataScope, dataScopeOptions, type RoleItem } from "@/api/roles";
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
import { Textarea } from "@/components/ui/textarea";
import { PermissionSelect } from "@/components/custom/roles/permission-select";
import { ApiError } from "@/lib/client";

function buildSchema(isCreate: boolean) {
  return z
    .object({
      code: z.string().trim().optional(),
      name: z.string().trim().min(1, "请输入角色名称"),
      remark: z.string(),
      status: z.string(),
      dataScope: z.string(),
      permissionIds: z.array(z.number()),
    })
    .superRefine((values, ctx) => {
      if (isCreate && !values.code) {
        ctx.addIssue({ code: "custom", path: ["code"], message: "请输入角色编码" });
      }
    });
}

type FormValues = z.infer<ReturnType<typeof buildSchema>>;

interface RoleFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  role: RoleItem | null;
}

function defaultValues(role: RoleItem | null): FormValues {
  return {
    code: role?.code ?? "",
    name: role?.name ?? "",
    remark: role?.remark ?? "",
    status: String(role?.status ?? 1),
    dataScope: role?.dataScope ?? DataScope.Self,
    permissionIds: (role?.permissions ?? []).map((item) => item.id),
  };
}

export function RoleFormDialog({
  open,
  onOpenChange,
  role,
}: RoleFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = role === null;
  const schema = useMemo(() => buildSchema(isCreate), [isCreate]);
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(role),
  });
  useEffect(() => {
    if (open) form.reset(defaultValues(role));
  }, [open, role, form]);

  const mutation = useMutation({
    mutationFn: async (values: FormValues) => {
      if (role) {
        return updateRole(role.id, {
          name: values.name,
          remark: values.remark,
          status: Number(values.status),
          dataScope: values.dataScope as DataScope,
        });
      }
      return createRole({
        code: values.code ?? "",
        name: values.name,
        remark: values.remark,
        status: Number(values.status),
        permissionIds: values.permissionIds,
        dataScope: values.dataScope as DataScope,
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      toast.success(role ? "角色已更新" : "角色已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存角色失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[90vh] flex-col overflow-hidden sm:max-w-2xl">
        <DialogHeader className="shrink-0">
          <DialogTitle>{isCreate ? "新增角色" : "编辑角色"}</DialogTitle>
          <DialogDescription>
            {isCreate
              ? "角色编码创建后不可修改，权限可在创建后继续调整。"
              : "修改角色基础信息与数据范围，权限使用“分配权限”。"}
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="flex min-h-0 flex-1 flex-col gap-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <div className="min-h-0 flex-1 space-y-4 overflow-y-auto pr-1">
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="code"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>角色编码</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="例如 ops"
                        disabled={!isCreate}
                        autoComplete="off"
                        {...field}
                      />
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

            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>角色名称</FormLabel>
                  <FormControl>
                    <Input placeholder="例如 运维人员" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="remark"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>备注</FormLabel>
                  <FormControl>
                    <Textarea placeholder="可选" rows={3} {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="dataScope"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>数据范围</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {dataScopeOptions.map((option) => (
                        <SelectItem key={option.value} value={option.value}>
                          {option.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            {isCreate ? (
              <FormField
                control={form.control}
                name="permissionIds"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>权限</FormLabel>
                    <PermissionSelect value={field.value} onChange={field.onChange} />
                    <FormMessage />
                  </FormItem>
                )}
              />
            ) : null}
            </div>

            <DialogFooter className="shrink-0 pt-2">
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
