"use client";

import { PERMISSIONS } from "@/types/auth";
import { History, Pause, Pencil, Play, Power, Trash2 } from "lucide-react";

import type { ScheduledTask } from "@/api/tasks";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface TaskActionsProps {
  task: ScheduledTask;
  onRun: (task: ScheduledTask) => void;
  onToggleStatus: (task: ScheduledTask, nextStatus: number) => void;
  onShowRuns: (task: ScheduledTask) => void;
  onEdit: (task: ScheduledTask) => void;
  onDelete: (task: ScheduledTask) => void;
}

export function TaskActions({ task, onRun, onToggleStatus, onShowRuns, onEdit, onDelete }: TaskActionsProps) {
  const canRun = usePermission(PERMISSIONS.taskRun);
  const canUpdate = usePermission(PERMISSIONS.taskUpdate);
  const canDelete = usePermission(PERMISSIONS.taskDelete);
  const actions: RowAction[] = [];
  if (canRun) actions.push({ label: "立即执行", icon: Play, onClick: () => onRun(task) });
  actions.push({ label: "执行记录", icon: History, onClick: () => onShowRuns(task) });
  if (canUpdate) {
    actions.push({ label: task.status === 1 ? "禁用任务" : "启用任务", icon: task.status === 1 ? Pause : Power, onClick: () => onToggleStatus(task, task.status === 1 ? 0 : 1) });
    actions.push({ label: "编辑任务", icon: Pencil, onClick: () => onEdit(task) });
  }
  if (canDelete) actions.push({ label: "删除任务", icon: Trash2, destructive: true, onClick: () => onDelete(task) });
  return <RowActions actions={actions} />;
}
