"use client";

import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import {
  createPermissionGroup,
  updatePermissionGroup,
  type PermissionGroup,
} from "@/api/permissions";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ApiError } from "@/lib/client";

interface PermissionGroupFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  group: PermissionGroup | null;
}

/** 新增/编辑权限分组的独立表单弹窗。 */
export function PermissionGroupFormDialog({
  open,
  onOpenChange,
  group,
}: PermissionGroupFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = group === null;
  const [name, setName] = useState(group?.name ?? "");
  const [sort, setSort] = useState(group?.sort ?? 0);
  const [formError, setFormError] = useState("");

  const mutation = useMutation({
    mutationFn: () => {
      const payload = { name: name.trim(), sort };
      if (group) return updatePermissionGroup(group.id, payload);
      return createPermissionGroup(payload);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["permissions"] });
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      toast.success(isCreate ? "分组已创建" : "分组已更新");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存分组失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  const submit = () => {
    if (!name.trim()) {
      setFormError("请输入分组名称");
      return;
    }
    setFormError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增分组" : "编辑分组"}</DialogTitle>
          <DialogDescription>
            {isCreate ? "创建后可在权限表单中选择该分组。" : "修改分组名称与排序。"}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_110px]">
            <div className="space-y-1.5">
              <Label htmlFor="group-name">分组名称</Label>
              <Input
                id="group-name"
                autoFocus
                value={name}
                placeholder="例如 订单管理"
                onChange={(event) => setName(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === "Enter") {
                    event.preventDefault();
                    submit();
                  }
                }}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="group-sort">排序</Label>
              <Input
                id="group-sort"
                type="number"
                value={sort}
                onChange={(event) => setSort(Number(event.target.value) || 0)}
              />
            </div>
          </div>
          {formError ? <p className="text-destructive text-sm">{formError}</p> : null}
        </div>

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            disabled={mutation.isPending}
            onClick={() => onOpenChange(false)}
          >
            取消
          </Button>
          <Button type="button" disabled={mutation.isPending} onClick={submit}>
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            保存
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
