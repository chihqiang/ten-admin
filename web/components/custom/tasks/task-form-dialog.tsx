"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createTask, updateTask } from "@/api/tasks";
import type { ScheduledTask, TaskHandlerInfo } from "@/api/tasks";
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
import { Textarea } from "@/components/ui/textarea";
import { formatCronRun, nextCronRuns } from "@/lib/cron";

const optionalJson = z.string().refine(
  (value) => {
    if (!value.trim()) return true;
    try {
      JSON.parse(value);
      return true;
    } catch {
      return false;
    }
  },
  "参数必须是合法 JSON"
);

const schema = z.object({
  name: z.string().trim().min(1, "请输入任务名称"),
  cronExpr: z.string().trim().min(1, "请输入 cron 表达式"),
  handler: z.string().min(1, "请选择任务处理器"),
  params: optionalJson,
  remark: z.string(),
  status: z.string(),
});

type FormValues = z.infer<typeof schema>;

interface TaskFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  task: ScheduledTask | null;
  handlers: TaskHandlerInfo[];
}

function defaultValues(task: ScheduledTask | null): FormValues {
  return {
    name: task?.name ?? "",
    cronExpr: task?.cronExpr ?? "",
    handler: task?.handler ?? "",
    params: task?.params ?? "",
    remark: task?.remark ?? "",
    status: String(task?.status ?? 1),
  };
}

export function TaskFormDialog({
  open,
  onOpenChange,
  task,
  handlers,
}: TaskFormDialogProps) {
  const queryClient = useQueryClient();
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(task),
  });
  const cronExpr = useWatch({ control: form.control, name: "cronExpr" });
  const nextRuns = useMemo(() => nextCronRuns(cronExpr, 3), [cronExpr]);

  useEffect(() => {
    if (open) form.reset(defaultValues(task));
  }, [open, task, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      const payload = {
        name: values.name,
        cronExpr: values.cronExpr,
        handler: values.handler,
        params: values.params,
        remark: values.remark,
        status: Number(values.status),
      };
      if (task) return updateTask(task.id, payload);
      return createTask(payload);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["tasks"] });
      toast.success(task ? "任务已更新" : "任务已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存任务失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{task ? "编辑任务" : "新增任务"}</DialogTitle>
          <DialogDescription>
            Cron 表达式使用标准 5 段格式，例如每天凌晨 3 点：0 3 * * *。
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
                  <FormLabel>任务名称</FormLabel>
                  <FormControl>
                    <Input placeholder="例如 清理过期会话" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="cronExpr"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Cron 表达式</FormLabel>
                    <FormControl>
                      <Input placeholder="0 3 * * *" className="font-mono" {...field} />
                    </FormControl>
                    {cronExpr ? (
                      nextRuns.length > 0 ? (
                        <div className="text-muted-foreground space-y-1 text-[11px]">
                          <p>接下来 3 次：</p>
                          <p className="font-mono">
                            {nextRuns.map((run) => formatCronRun(run)).join(" · ")}
                          </p>
                        </div>
                      ) : (
                        <p className="text-destructive text-[11px]">Cron 表达式不合法</p>
                      )
                    ) : null}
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
              name="handler"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>任务处理器</FormLabel>
                  <Select value={field.value} onValueChange={field.onChange}>
                    <FormControl>
                      <SelectTrigger className="w-full">
                        <SelectValue placeholder="选择处理器" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {handlers.map((handler) => (
                        <SelectItem key={handler.key} value={handler.key}>
                          {handler.name}（{handler.key}）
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
              name="params"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>参数</FormLabel>
                  <FormControl>
                    <Textarea
                      placeholder='可选，JSON 格式，例如 {"days": 30}'
                      className="min-h-20 font-mono text-xs"
                      {...field}
                    />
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
                    <Textarea placeholder="可选" rows={2} {...field} />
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
