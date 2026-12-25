"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import {
  createPermission,
  getPermissionGroups,
  updatePermission,
  type PermissionItem,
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
import { Textarea } from "@/components/ui/textarea";
import { SearchableSelect, type SearchableOption } from "@/components/common/searchable-select";
import { ApiError } from "@/lib/client";

interface PermissionFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  permission: PermissionItem | null;
}

export function PermissionFormDialog({
  open,
  onOpenChange,
  permission,
}: PermissionFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = permission === null;
  const groupsQuery = useQuery({
    queryKey: ["permissions", "groups"],
    queryFn: getPermissionGroups,
    staleTime: 60_000,
  });

  const [code, setCode] = useState(permission?.code ?? "");
  const [name, setName] = useState(permission?.name ?? "");
  const [groupId, setGroupId] = useState(permission?.groupId ?? 0);
  const [sort, setSort] = useState(permission?.sort ?? 0);
  const [remark, setRemark] = useState(permission?.remark ?? "");
  const [formError, setFormError] = useState("");

  const mutation = useMutation({
    mutationFn: () => {
      if (permission) {
        return updatePermission(permission.id, {
          name: name.trim(),
          groupId,
          sort,
          remark: remark.trim(),
        });
      }
      return createPermission({
        code: code.trim(),
        name: name.trim(),
        groupId,
        sort,
        remark: remark.trim(),
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["permissions"] });
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      toast.success(isCreate ? "权限已创建" : "权限已更新");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存权限失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  const submit = () => {
    if (!code.trim() || !name.trim()) {
      setFormError("请填写权限码和权限名称");
      return;
    }
    setFormError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增权限" : "编辑权限"}</DialogTitle>
          <DialogDescription>
            {isCreate
              ? "权限码创建后不可修改，创建后可在角色配置中分配给角色。"
              : "修改权限名称、排序与备注；权限码不可修改。"}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="permission-name">权限名称</Label>
              <Input
                id="permission-name"
                value={name}
                placeholder="例如 查看订单"
                onChange={(event) => setName(event.target.value)}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="permission-code">权限码</Label>
              <Input
                id="permission-code"
                value={code}
                disabled={!isCreate}
                autoComplete="off"
                placeholder="例如 order:read"
                onChange={(event) => setCode(event.target.value)}
              />
            </div>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="permission-group">分组</Label>
              <SearchableSelect
                id="permission-group"
                portal={false}
                value={groupId}
                onChange={setGroupId}
                options={[
                  { value: 0, label: "未分组" },
                  ...(groupsQuery.data ?? []).map(
                    (group): SearchableOption => ({ value: group.id, label: group.name })
                  ),
                ]}
                placeholder="选择分组"
                searchPlaceholder="搜索分组"
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="permission-sort">排序</Label>
              <Input
                id="permission-sort"
                type="number"
                value={sort}
                onChange={(event) => setSort(Number(event.target.value) || 0)}
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="permission-remark">备注</Label>
            <Textarea
              id="permission-remark"
              rows={2}
              value={remark}
              placeholder="可选"
              onChange={(event) => setRemark(event.target.value)}
            />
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
