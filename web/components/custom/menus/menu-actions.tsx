"use client";

import { PERMISSIONS } from "@/types/auth";
import { Pencil, Plus, Trash2 } from "lucide-react";

import type { MenuOption } from "@/api/menus";
import { MenuType } from "@/api/menus";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface MenuActionsProps {
  menu: MenuOption;
  onAddChild: (menu: MenuOption) => void;
  onEdit: (menu: MenuOption) => void;
  onDelete: (menu: MenuOption) => void;
}

export function MenuActions({ menu, onAddChild, onEdit, onDelete }: MenuActionsProps) {
  const canCreate = usePermission(PERMISSIONS.menuCreate);
  const canUpdate = usePermission(PERMISSIONS.menuUpdate);
  const canDelete = usePermission(PERMISSIONS.menuDelete);
  const hasChildren = (menu.childrenCount ?? 0) > 0 || Boolean(menu.children?.length);
  const actions: RowAction[] = [];
  if (canCreate && menu.type === MenuType.Menu) actions.push({ label: "新增子菜单", icon: Plus, onClick: () => onAddChild(menu) });
  if (canUpdate) actions.push({ label: "编辑", icon: Pencil, onClick: () => onEdit(menu) });
  if (canDelete) actions.push({ label: hasChildren ? "请先删除子菜单" : "删除", icon: Trash2, destructive: true, disabled: hasChildren, onClick: () => onDelete(menu) });
  return <RowActions actions={actions} />;
}
