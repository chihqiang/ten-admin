"use client";

import { useEffect } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { assignRolePermissions, type RoleItem } from "@/api/roles";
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
import { PermissionSelect } from "@/components/custom/roles/permission-select";
import { ApiError } from "@/lib/client";

const schema = z.object({
  permissionIds: z.array(z.number()),
});

type FormValues = z.infer<typeof schema>;

interface AssignPermissionsDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  role: RoleItem | null;
}

export function AssignPermissionsDialog({
  open,
  onOpenChange,
  role,
}: AssignPermissionsDialogProps) {
  const queryClient = useQueryClient();
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { permissionIds: [] },
  });

  useEffect(() => {
    if (open) {
      form.reset({
        permissionIds: (role?.permissions ?? []).map((item) => item.id),
      });
    }
  }, [open, role, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      if (!role) throw new Error("角色不存在");
      return assignRolePermissions(role.id, values.permissionIds);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      void queryClient.invalidateQueries({ queryKey: ["auth", "profile"] });
      toast.success("角色权限已更新");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存角色权限失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="flex max-h-[90vh] flex-col overflow-hidden">
        <DialogHeader className="shrink-0">
          <DialogTitle>分配权限</DialogTitle>
          <DialogDescription>
            为角色 <span className="text-foreground font-medium">{role?.name}</span>{" "}
            配置可访问的接口与操作权限。
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="flex min-h-0 flex-1 flex-col gap-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <div className="min-h-0 flex-1 overflow-y-auto pr-1">
            <FormField
              control={form.control}
              name="permissionIds"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>权限</FormLabel>
                  <FormControl>
                    <PermissionSelect value={field.value} onChange={field.onChange} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            </div>
            <DialogFooter className="shrink-0">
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
