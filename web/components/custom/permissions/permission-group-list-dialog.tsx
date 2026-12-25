"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";

import {
  deletePermissionGroup,
  getPermissionGroups,
  type PermissionGroup,
} from "@/api/permissions";
import { PermissionGroupFormDialog } from "@/components/custom/permissions/permission-group-form-dialog";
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
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { usePermission } from "@/hooks/use-permission";
import { ApiError } from "@/lib/client";

interface PermissionGroupListDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/** 权限分组管理弹窗：查看、编辑、删除分组。 */
export function PermissionGroupListDialog({
  open,
  onOpenChange,
}: PermissionGroupListDialogProps) {
  const queryClient = useQueryClient();
  const canCreate = usePermission("system:permission-group:create");
  const canUpdate = usePermission("system:permission-group:update");
  const canDelete = usePermission("system:permission-group:delete");

  const [formOpen, setFormOpen] = useState(false);
  const [editingGroup, setEditingGroup] = useState<PermissionGroup | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<PermissionGroup | null>(null);

  const groupsQuery = useQuery({
    queryKey: ["permissions", "groups"],
    queryFn: getPermissionGroups,
    enabled: open,
  });

  const deleteMutation = useMutation({
    mutationFn: (group: PermissionGroup) => deletePermissionGroup(group.id),
    onSuccess: (_result, group) => {
      void queryClient.invalidateQueries({ queryKey: ["permissions"] });
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      toast.success("分组已删除");
      setDeleteTarget(null);
      if (editingGroup?.id === group.id) setEditingGroup(null);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "删除分组失败，请稍后重试";
      toast.error("删除失败", { description: message });
    },
  });

  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>分组管理</DialogTitle>
            <DialogDescription>分组下存在权限时不可删除。</DialogDescription>
          </DialogHeader>

          {canCreate ? (
            <div>
              <Button
                type="button"
                size="sm"
                onClick={() => {
                  setEditingGroup(null);
                  setFormOpen(true);
                }}
              >
                <Plus className="size-4" />
                新增分组
              </Button>
            </div>
          ) : null}

          <div className="max-h-72 space-y-1 overflow-y-auto rounded-md border p-1.5">
            {groupsQuery.isPending ? (
              <div className="text-muted-foreground flex h-20 items-center justify-center gap-2 text-sm">
                <Loader2 className="size-4 animate-spin" />
                正在加载分组...
              </div>
            ) : groupsQuery.isError ? (
              <p className="text-destructive py-6 text-center text-sm">分组加载失败</p>
            ) : (groupsQuery.data ?? []).length === 0 ? (
              <p className="text-muted-foreground py-6 text-center text-sm">暂无分组</p>
            ) : (
              (groupsQuery.data ?? []).map((group) => (
                <div
                  key={group.id}
                  className="hover:bg-accent/50 flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm"
                >
                  <div className="min-w-0">
                    <p className="truncate font-medium">{group.name}</p>
                    <p className="text-muted-foreground text-xs">排序 {group.sort}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-0.5">
                    {canUpdate ? (
                      <Button
                        type="button"
                        size="icon"
                        variant="ghost"
                        className="size-8"
                        title="编辑分组"
                        aria-label="编辑分组"
                        onClick={() => {
                          setEditingGroup(group);
                          setFormOpen(true);
                        }}
                      >
                        <Pencil className="size-4" />
                      </Button>
                    ) : null}
                    {canDelete ? (
                      <Button
                        type="button"
                        size="icon"
                        variant="ghost"
                        className="text-destructive size-8"
                        title="删除分组"
                        aria-label="删除分组"
                        onClick={() => setDeleteTarget(group)}
                      >
                        <Trash2 className="size-4" />
                      </Button>
                    ) : null}
                  </div>
                </div>
              ))
            )}
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              关闭
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {formOpen ? (
        <PermissionGroupFormDialog
          key={editingGroup?.id ?? "new"}
          open={formOpen}
          onOpenChange={setFormOpen}
          group={editingGroup}
        />
      ) : null}

      <AlertDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) setDeleteTarget(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>删除分组</AlertDialogTitle>
            <AlertDialogDescription>
              确定删除分组{" "}
              <span className="text-foreground font-medium">{deleteTarget?.name}</span> 吗？
              分组下存在权限时无法删除。
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>取消</AlertDialogCancel>
            <AlertDialogAction
              disabled={deleteMutation.isPending}
              className="bg-destructive text-white hover:bg-destructive/90"
              onClick={(event) => {
                event.preventDefault();
                if (deleteTarget) deleteMutation.mutate(deleteTarget);
              }}
            >
              {deleteMutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
