"use client";

import { PERMISSIONS } from "@/types/auth";
import { Pencil, Plus, Trash2 } from "lucide-react";

import type { RegionItem } from "@/api/regions";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface RegionActionsProps {
  region: RegionItem;
  onAddChild: (region: RegionItem) => void;
  onEdit: (region: RegionItem) => void;
  onDelete: (region: RegionItem) => void;
}

export function RegionActions({ region, onAddChild, onEdit, onDelete }: RegionActionsProps) {
  const canCreate = usePermission(PERMISSIONS.regionCreate);
  const canUpdate = usePermission(PERMISSIONS.regionUpdate);
  const canDelete = usePermission(PERMISSIONS.regionDelete);
  const hasChildren = Boolean(region.children?.length);
  const actions: RowAction[] = [];
  if (canCreate && region.level < 3 && region.status === 1) actions.push({ label: "新增下级", icon: Plus, onClick: () => onAddChild(region) });
  if (canUpdate) actions.push({ label: "编辑", icon: Pencil, onClick: () => onEdit(region) });
  if (canDelete) actions.push({ label: hasChildren ? "请先删除下级" : "删除", icon: Trash2, destructive: true, disabled: hasChildren, onClick: () => onDelete(region) });
  return <RowActions actions={actions} />;
}
