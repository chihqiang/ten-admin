"use client";

import { PERMISSIONS } from "@/types/auth";
import { Eye, Fingerprint, KeyRound, Pencil, ShieldCheck, Trash2, UserCheck, UserX } from "lucide-react";

import type { AccountItem } from "@/api/accounts";
import { AccountStatus } from "@/api/auth";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface AccountActionsProps {
  account: AccountItem;
  currentAccountId?: number;
  onView: (account: AccountItem) => void;
  onEdit: (account: AccountItem) => void;
  onAssignRoles: (account: AccountItem) => void;
  onResetPassword: (account: AccountItem) => void;
  onResetPasskey: (account: AccountItem) => void;
  onToggleStatus: (account: AccountItem, nextStatus: number) => void;
  onDelete: (account: AccountItem) => void;
}

export function AccountActions({
  account,
  currentAccountId,
  onView,
  onEdit,
  onAssignRoles,
  onResetPassword,
  onResetPasskey,
  onToggleStatus,
  onDelete,
}: AccountActionsProps) {
  const canRead = usePermission(PERMISSIONS.accountRead);
  const canUpdate = usePermission(PERMISSIONS.accountUpdate);
  const canDelete = usePermission(PERMISSIONS.accountDelete);
  const canResetPassword = usePermission(PERMISSIONS.accountResetPassword);
  const canResetPasskey = usePermission(PERMISSIONS.accountResetPasskey);
  const canAssignRole = usePermission(PERMISSIONS.accountAssignRole);
  const isSelf = currentAccountId === account.id;
  const nextStatus = account.status === AccountStatus.Enabled ? AccountStatus.Disabled : AccountStatus.Enabled;
  const enabling = nextStatus === AccountStatus.Enabled;

  const actions: RowAction[] = [];
  if (canRead) actions.push({ label: "查看详情", icon: Eye, onClick: () => onView(account) });
  if (canUpdate) actions.push({ label: "编辑资料", icon: Pencil, onClick: () => onEdit(account) });
  if (canAssignRole) actions.push({ label: "分配角色", icon: ShieldCheck, onClick: () => onAssignRoles(account) });
  if (canResetPassword && !isSelf) actions.push({ label: "重置密码", icon: KeyRound, onClick: () => onResetPassword(account) });
  if (canResetPasskey && !isSelf) actions.push({ label: "重置 Passkey", icon: Fingerprint, onClick: () => onResetPasskey(account) });
  if (canUpdate) actions.push({
    label: isSelf ? "不能禁用自己" : enabling ? "启用账号" : "禁用账号",
    icon: enabling ? UserCheck : UserX,
    disabled: isSelf,
    onClick: () => onToggleStatus(account, nextStatus),
  });
  if (canDelete) actions.push({
    label: isSelf ? "不能删除自己" : "删除账号",
    icon: Trash2,
    destructive: true,
    disabled: isSelf,
    onClick: () => onDelete(account),
  });

  return <RowActions actions={actions} />;
}
