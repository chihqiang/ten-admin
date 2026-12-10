"use client";

import { PERMISSIONS } from "@/types/auth";
import { Pencil, Plus, Trash2 } from "lucide-react";

import type { DeptItem } from "@/api/depts";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface DeptActionsProps {
  dept: DeptItem;
  onAddChild: (dept: DeptItem) => void;
  onEdit: (dept: DeptItem) => void;
  onDelete: (dept: DeptItem) => void;
}

export function DeptActions({ dept, onAddChild, onEdit, onDelete }: DeptActionsProps) {
  const canCreate = usePermission(PERMISSIONS.deptCreate);
  const canUpdate = usePermission(PERMISSIONS.deptUpdate);
  const canDelete = usePermission(PERMISSIONS.deptDelete);
  const hasChildren = Boolean(dept.children?.length);
  const actions: RowAction[] = [];
  if (canCreate) actions.push({ label: "新增子部门", icon: Plus, onClick: () => onAddChild(dept) });
  if (canUpdate) actions.push({ label: "编辑部门", icon: Pencil, onClick: () => onEdit(dept) });
  if (canDelete) actions.push({ label: hasChildren ? "请先删除子部门" : "删除部门", icon: Trash2, destructive: true, disabled: hasChildren, onClick: () => onDelete(dept) });
  return <RowActions actions={actions} />;
}
