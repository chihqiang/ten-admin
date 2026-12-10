"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { deleteUserGroup } from "@/api/users";
import type { UserGroupItem } from "@/api/users";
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

interface DeleteUserGroupDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  group: UserGroupItem | null;
}

export function DeleteUserGroupDialog({
  open,
  onOpenChange,
  group,
}: DeleteUserGroupDialogProps) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => {
      if (!group) throw new Error("用户组不存在");
      return deleteUserGroup(group.id);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["user-groups"] });
      void queryClient.invalidateQueries({ queryKey: ["users"] });
      toast.success("用户组已删除");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "删除用户组失败，请稍后重试";
      toast.error("删除失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除用户组</AlertDialogTitle>
          <AlertDialogDescription>
            确定删除用户组{" "}
            <span className="text-foreground font-medium">{group?.name}</span> 吗？
            组内仍有用户时无法删除。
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
