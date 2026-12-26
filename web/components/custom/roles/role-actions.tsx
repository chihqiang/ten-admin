"use client";

import { Database, Pencil, ShieldCheck, Trash2 } from "lucide-react";

import type { RoleItem } from "@/api/roles";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface RoleActionsProps {
  role: RoleItem;
  onEdit: (role: RoleItem) => void;
  onAssignPermissions: (role: RoleItem) => void;
  onAssignDataScope: (role: RoleItem) => void;
  onDelete: (role: RoleItem) => void;
}

export function RoleActions({
  role,
  onEdit,
  onAssignPermissions,
  onAssignDataScope,
  onDelete,
}: RoleActionsProps) {
  const canUpdate = usePermission("system:role:update");
  const canDelete = usePermission("system:role:delete");
  const canAssignPermission = usePermission("system:role:assign-permission");
  const actions: RowAction[] = [];
  if (canUpdate) actions.push({ label: "编辑角色", icon: Pencil, onClick: () => onEdit(role) });
  if (canAssignPermission) actions.push({ label: "分配权限", icon: ShieldCheck, onClick: () => onAssignPermissions(role) });
  if (canUpdate) actions.push({ label: "数据范围", icon: Database, onClick: () => onAssignDataScope(role) });
  if (canDelete) actions.push({ label: role.code === "admin" ? "超级角色不可删除" : "删除角色", icon: Trash2, destructive: true, disabled: role.code === "admin", onClick: () => onDelete(role) });
  return <RowActions actions={actions} />;
}
