"use client";

import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createUserGroup, updateUserGroup } from "@/api/users";
import type { UserGroupItem } from "@/api/users";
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

const schema = z.object({
  name: z.string().trim().min(1, "请输入名称").max(64, "名称不能超过 64 个字符"),
  status: z.string(),
  sort: z.string().regex(/^\d+$/, "请输入非负整数"),
  remark: z.string().trim(),
});

type FormValues = z.infer<typeof schema>;

interface UserGroupFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  group: UserGroupItem | null;
}

function defaultValues(group: UserGroupItem | null): FormValues {
  return {
    name: group?.name ?? "",
    status: String(group?.status ?? 1),
    sort: String(group?.sort ?? 0),
    remark: group?.remark ?? "",
  };
}

export function UserGroupFormDialog({ open, onOpenChange, group }: UserGroupFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = group === null;
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(group),
  });

  useEffect(() => {
    if (open) form.reset(defaultValues(group));
  }, [open, group, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      const payload = {
        name: values.name,
        status: Number(values.status),
        sort: Number(values.sort),
        remark: values.remark,
      };
      return group ? updateUserGroup(group.id, payload) : createUserGroup(payload);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["user-groups"] });
      void queryClient.invalidateQueries({ queryKey: ["users"] });
      toast.success(group ? "用户组已更新" : "用户组已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存用户组失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增用户组" : "编辑用户组"}</DialogTitle>
          <DialogDescription>
            用户组用于归类 C 端用户，删除前需要先移出组内用户。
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
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>名称</FormLabel>
                  <FormControl>
                    <Input placeholder="例如：普通用户" {...field} />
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
                        <SelectItem value="1">启用</SelectItem>
                        <SelectItem value="0">禁用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="sort"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>排序</FormLabel>
                    <FormControl>
                      <Input type="number" min={0} step={1} {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="remark"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>备注</FormLabel>
                  <FormControl>
                    <Input placeholder="选填" {...field} />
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
                保存
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
