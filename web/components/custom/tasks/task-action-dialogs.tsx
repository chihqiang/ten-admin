"use client";

import { useRef } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { deleteTask, runTask, updateTaskStatus } from "@/api/tasks";
import type { ScheduledTask } from "@/api/tasks";
import { Textarea } from "@/components/ui/textarea";
import { ApiError } from "@/lib/client";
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

interface TaskDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  task: ScheduledTask | null;
}

export function RunTaskDialog({ open, onOpenChange, task }: TaskDialogProps) {
  const queryClient = useQueryClient();
  const paramsRef = useRef<HTMLTextAreaElement>(null);
  const mutation = useMutation({
    mutationFn: (params?: string) => {
      if (!task) throw new Error("任务不存在");
      return runTask(task.id, params);
    },
    onSuccess: (run) => {
      void queryClient.invalidateQueries({ queryKey: ["tasks"] });
      void queryClient.invalidateQueries({ queryKey: ["task-runs"] });
      if (run.status === "success") {
        toast.success("任务执行成功", {
          description: run.message || `耗时 ${run.durationMs} ms`,
        });
      } else {
        toast.error("任务执行失败", { description: run.message || "查看执行记录了解详情。" });
      }
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "执行任务失败，请稍后重试";
      toast.error("执行失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>立即执行任务</AlertDialogTitle>
          <AlertDialogDescription>
            确定立即执行任务{" "}
            <span className="text-foreground font-medium">{task?.name}</span> 吗？
            本次可以临时覆盖任务参数，执行结果会记录到执行历史中。
          </AlertDialogDescription>
        </AlertDialogHeader>

        <div className="space-y-2">
          <label
            htmlFor="run-task-params"
            className="text-muted-foreground text-xs font-medium"
          >
            本次执行参数
          </label>
          <Textarea
            key={task?.id}
            ref={paramsRef}
            id="run-task-params"
            defaultValue={task?.params ?? ""}
            placeholder='JSON 格式，留空使用任务默认参数，例如 {"days": 30}'
            className="min-h-24 font-mono text-xs"
          />
          <p className="text-muted-foreground text-[11px]">
            留空使用任务默认参数；填写时必须为合法 JSON。
          </p>
        </div>

        <AlertDialogFooter>
          <AlertDialogCancel disabled={mutation.isPending}>取消</AlertDialogCancel>
          <AlertDialogAction
            disabled={mutation.isPending}
            onClick={(event) => {
              event.preventDefault();
              const params = paramsRef.current?.value.trim() ?? "";
              if (params) {
                try {
                  JSON.parse(params);
                } catch {
                  toast.error("参数格式错误", { description: "执行参数必须是合法 JSON。" });
                  return;
                }
              }
              mutation.mutate(params || undefined);
            }}
          >
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            执行
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

interface TaskStatusDialogProps extends TaskDialogProps {
  nextStatus: number | null;
}

export function TaskStatusDialog({
  open,
  onOpenChange,
  task,
  nextStatus,
}: TaskStatusDialogProps) {
  const queryClient = useQueryClient();
  const enabling = nextStatus === 1;
  const mutation = useMutation({
    mutationFn: () => {
      if (!task || nextStatus === null) throw new Error("任务不存在");
      return updateTaskStatus(task.id, nextStatus);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["tasks"] });
      toast.success(enabling ? "任务已启用" : "任务已禁用");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "更新任务状态失败，请稍后重试";
      toast.error("操作失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{enabling ? "启用任务" : "禁用任务"}</AlertDialogTitle>
          <AlertDialogDescription>
            确定{enabling ? "启用" : "禁用"}任务{" "}
            <span className="text-foreground font-medium">{task?.name}</span> 吗？
            {enabling ? "启用后会重新加载 cron 调度。" : "禁用后任务不再自动调度，手动执行不受影响。"}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={mutation.isPending}>取消</AlertDialogCancel>
          <AlertDialogAction
            disabled={mutation.isPending}
            className={enabling ? undefined : "bg-destructive text-white hover:bg-destructive/90"}
            onClick={(event) => {
              event.preventDefault();
              mutation.mutate();
            }}
          >
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            确认{enabling ? "启用" : "禁用"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

export function DeleteTaskDialog({ open, onOpenChange, task }: TaskDialogProps) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => {
      if (!task) throw new Error("任务不存在");
      return deleteTask(task.id);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["tasks"] });
      toast.success("任务已删除");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "删除任务失败，请稍后重试";
      toast.error("删除失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除任务</AlertDialogTitle>
          <AlertDialogDescription>
            确定删除任务{" "}
            <span className="text-foreground font-medium">{task?.name}</span> 吗？
            删除后执行历史仍会保留，但任务不再调度。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={mutation.isPending}>取消</AlertDialogCancel>
          <AlertDialogAction
            disabled={mutation.isPending}
            className="bg-destructive text-white hover:bg-destructive/90"
            onClick={(event) => {
              event.preventDefault();
              mutation.mutate();
            }}
          >
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
