"use client";

import { PERMISSIONS } from "@/types/auth";
import { Pencil, ShieldCheck, Trash2 } from "lucide-react";

import type { RoleItem } from "@/api/roles";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface RoleActionsProps {
  role: RoleItem;
  onEdit: (role: RoleItem) => void;
  onAssignMenus: (role: RoleItem) => void;
  onDelete: (role: RoleItem) => void;
}

export function RoleActions({ role, onEdit, onAssignMenus, onDelete }: RoleActionsProps) {
  const canUpdate = usePermission(PERMISSIONS.roleUpdate);
  const canDelete = usePermission(PERMISSIONS.roleDelete);
  const canAssignMenu = usePermission(PERMISSIONS.roleAssignMenu);
  const actions: RowAction[] = [];
  if (canUpdate) actions.push({ label: "编辑角色", icon: Pencil, onClick: () => onEdit(role) });
  if (canAssignMenu) actions.push({ label: "分配菜单", icon: ShieldCheck, onClick: () => onAssignMenus(role) });
  if (canDelete) actions.push({ label: role.code === "admin" ? "超级角色不可删除" : "删除角色", icon: Trash2, destructive: true, disabled: role.code === "admin", onClick: () => onDelete(role) });
  return <RowActions actions={actions} />;
}
