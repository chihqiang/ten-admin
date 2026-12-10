"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createDept, updateDept } from "@/api/depts";
import type { DeptItem } from "@/api/depts";
import {
  collectDeptDescendantIds,
  flattenDeptOptions,
  formatDeptLabel,
} from "@/api/depts";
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
  parentId: z.string(),
  name: z.string().trim().min(1, "请输入部门名称"),
  leader: z.string().trim(),
  sort: z.string().regex(/^\d+$/, "排序必须是非负整数"),
  status: z.string(),
});

type FormValues = z.infer<typeof schema>;

interface DeptFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  dept: DeptItem | null;
  initialParentId: number;
  tree: DeptItem[];
}

function defaultValues(dept: DeptItem | null, initialParentId: number): FormValues {
  return {
    parentId: String(dept?.parentId ?? initialParentId ?? 0),
    name: dept?.name ?? "",
    leader: dept?.leader ?? "",
    sort: String(dept?.sort ?? 0),
    status: String(dept?.status ?? 1),
  };
}

export function DeptFormDialog({
  open,
  onOpenChange,
  dept,
  initialParentId,
  tree,
}: DeptFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = dept === null;
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(dept, initialParentId),
  });

  const parentOptions = useMemo(() => {
    const excluded = dept ? new Set(collectDeptDescendantIds(tree, dept.id)) : new Set<number>();
    return flattenDeptOptions(tree).filter((option) => !excluded.has(option.id));
  }, [tree, dept]);

  useEffect(() => {
    if (open) form.reset(defaultValues(dept, initialParentId));
  }, [open, dept, initialParentId, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      const payload = {
        parentId: Number(values.parentId),
        name: values.name,
        leader: values.leader,
        sort: Number(values.sort),
        status: Number(values.status),
      };
      if (dept) return updateDept(dept.id, payload);
      return createDept(payload);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["depts"] });
      toast.success(dept ? "部门已更新" : "部门已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存部门失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增部门" : "编辑部门"}</DialogTitle>
          <DialogDescription>
            {isCreate ? "新增部门后可以继续添加下级部门。" : "调整部门信息或移动到其他上级部门。"}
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
              name="parentId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>上级部门</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className="w-full">
                        <SelectValue placeholder="顶级部门" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="0">顶级部门</SelectItem>
                      {parentOptions.map((option) => (
                        <SelectItem key={option.id} value={String(option.id)}>
                          {formatDeptLabel(option)}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>部门名称</FormLabel>
                    <FormControl>
                      <Input placeholder="例如 研发部" autoFocus {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="leader"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>负责人</FormLabel>
                    <FormControl>
                      <Input placeholder="可选" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="sort"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>排序</FormLabel>
                    <FormControl>
                      <Input type="number" min={0} {...field} />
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
