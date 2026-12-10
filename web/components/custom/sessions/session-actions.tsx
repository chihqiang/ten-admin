"use client";

import { PERMISSIONS } from "@/types/auth";
import { LogOut, Users } from "lucide-react";

import type { SessionItem } from "@/api/sessions";
import { Badge } from "@/components/ui/badge";
import { RowActions } from "@/components/common/row-actions";
import type { RowAction } from "@/components/common/row-actions";
import { usePermission } from "@/hooks/use-permission";

interface SessionActionsProps {
  session: SessionItem;
  isCurrentSession: boolean;
  isCurrentAccount: boolean;
  onRevoke: (session: SessionItem) => void;
  onRevokeAccount: (session: SessionItem) => void;
}

export function SessionActions({ session, isCurrentSession, isCurrentAccount, onRevoke, onRevokeAccount }: SessionActionsProps) {
  const canDelete = usePermission(PERMISSIONS.sessionDelete);
  if (!canDelete) return <span className="text-muted-foreground">-</span>;
  if (isCurrentSession) return <Badge variant="secondary">当前会话</Badge>;

  const actions: RowAction[] = [
    { label: "强制下线", icon: LogOut, destructive: true, onClick: () => onRevoke(session) },
    { label: isCurrentAccount ? "当前账号不可全部下线" : "该账号全部下线", icon: Users, destructive: true, disabled: isCurrentAccount, onClick: () => onRevokeAccount(session) },
  ];
  return <RowActions actions={actions} />;
}
