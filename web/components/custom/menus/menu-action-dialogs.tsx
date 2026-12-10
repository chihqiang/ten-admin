"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { deleteMenu } from "@/api/menus";
import type { MenuOption } from "@/api/menus";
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

interface DeleteMenuDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  menu: MenuOption | null;
}

export function DeleteMenuDialog({ open, onOpenChange, menu }: DeleteMenuDialogProps) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => {
      if (!menu) throw new Error("菜单不存在");
      return deleteMenu(menu.id);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["menus"] });
      void queryClient.invalidateQueries({ queryKey: ["auth", "profile"] });
      toast.success("菜单已删除");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "删除菜单失败，请稍后重试";
      toast.error("删除失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除菜单</AlertDialogTitle>
          <AlertDialogDescription>
            确定删除菜单{" "}
            <span className="text-foreground font-medium">{menu?.name}</span> 吗？
            删除后角色关联的该菜单权限也会被解除。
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
