"use client";

import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import {
  DataScope,
  dataScopeOptions,
  updateRoleDataScope,
  type RoleItem,
} from "@/api/roles";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ApiError } from "@/lib/client";

const scopeDescriptions: Record<DataScope, string> = {
  [DataScope.All]: "可查看系统内的全部数据。",
  [DataScope.Dept]: "仅可查看本部门及下级部门的数据。",
  [DataScope.Self]: "仅可查看与本人相关的数据。",
  [DataScope.None]: "不可查看任何业务数据，仅保留已授权的接口访问能力。",
};

interface DataScopeDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  role: RoleItem | null;
}

export function DataScopeDialog({ open, onOpenChange, role }: DataScopeDialogProps) {
  const queryClient = useQueryClient();
  const [scope, setScope] = useState<DataScope>(role?.dataScope ?? DataScope.Self);

  const mutation = useMutation({
    mutationFn: () => {
      if (!role) throw new Error("角色不存在");
      return updateRoleDataScope(role.id, scope);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["roles"] });
      void queryClient.invalidateQueries({ queryKey: ["auth", "profile"] });
      toast.success("数据范围已更新");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存数据范围失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>数据范围</DialogTitle>
          <DialogDescription>
            为角色 <span className="text-foreground font-medium">{role?.name}</span>{" "}
            配置数据可见范围。
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3">
          <div className="space-y-1.5">
            <Label htmlFor="role-data-scope">数据范围</Label>
            <Select value={scope} onValueChange={(value) => setScope(value as DataScope)}>
              <SelectTrigger id="role-data-scope" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {dataScopeOptions.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <p className="text-muted-foreground bg-muted/50 rounded-lg border px-3 py-2 text-xs leading-relaxed">
            {scopeDescriptions[scope]}
          </p>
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
          <Button
            type="button"
            disabled={mutation.isPending || scope === role?.dataScope}
            onClick={() => mutation.mutate()}
          >
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            保存
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
