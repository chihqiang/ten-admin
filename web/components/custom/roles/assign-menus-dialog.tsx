"use client";

import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { assignRoleMenus, type RoleItem } from "@/api/roles";
import { flattenMenuOptions } from "@/api/menus";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { LazyMenuTreeSelect } from "@/components/custom/roles/lazy-menu-tree-select";
import { ApiError } from "@/lib/client";

const schema = z.object({
  menuIds: z.array(z.number()),
});

type FormValues = z.infer<typeof schema>;

interface AssignMenusDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  role: RoleItem | null;
}

export function AssignMenusDialog({
  open,
  onOpenChange,
  role,
}: AssignMenusDialogProps) {
  const queryClient = useQueryClient();
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { menuIds: [] },
  });

  // 角色已有的菜单（含祖先与下级）直接作为初始勾选值。
  useEffect(() => {
    if (open) {
      form.reset({
        menuIds: flattenMenuOptions(role?.menus ?? []).map((menu) => menu.id),
      });
    }
  }, [open, role, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      if (!role) throw new Error("角色不存在");
      return assignRoleMenus(role.id, values.menuIds);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      void queryClient.invalidateQueries({ queryKey: ["auth", "profile"] });
      toast.success("菜单权限已更新");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存菜单权限失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>分配菜单</DialogTitle>
          <DialogDescription>
            为角色 <span className="text-foreground font-medium">{role?.name}</span>{" "}
            配置可访问的菜单和按钮权限。
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <FormField
              control={form.control}
              name="menuIds"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>菜单权限</FormLabel>
                  <FormControl>
                    <LazyMenuTreeSelect
                      value={field.value}
                      onChange={field.onChange}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={mutation.isPending}
                onClick={() => onOpenChange(false)}
              >
                取消
              </Button>
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
                保存
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
