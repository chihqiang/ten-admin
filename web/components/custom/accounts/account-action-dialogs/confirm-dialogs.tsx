"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Fingerprint, Loader2 } from "lucide-react";
import { toast } from "sonner";

import { deleteAccount, resetAccountPasskeys, setAccountStatus } from "@/api/accounts";
import type { AccountItem } from "@/api/accounts";
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from "@/components/ui/alert-dialog";
import { ApiError } from "@/lib/client";

/** 账号确认弹窗公共参数。 */
interface AccountDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  account: AccountItem | null;
}

export function DeleteAccountDialog({ open, onOpenChange, account }: AccountDialogProps) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => {
      if (!account) throw new Error("账号不存在");
      return deleteAccount(account.id);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["accounts"] });
      toast.success("账号已删除");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "删除账号失败，请稍后重试";
      toast.error("删除失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除账号</AlertDialogTitle>
          <AlertDialogDescription>
            确定删除账号{" "}
            <span className="text-foreground font-medium">{account?.username}</span>{" "}
            吗？删除后该账号将无法登录，且不可恢复。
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

export function ResetPasskeyDialog({ open, onOpenChange, account }: AccountDialogProps) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => {
      if (!account) throw new Error("账号不存在");
      return resetAccountPasskeys(account.id);
    },
    onSuccess: (result) => {
      void queryClient.invalidateQueries({ queryKey: ["accounts"] });
      toast.success("Passkey 已重置", {
        description: `已删除 ${result.deleted} 个 Passkey，该账号的现有会话已失效。`,
      });
      onOpenChange(false);
    },
    onError: (error) => {
      const message =
        error instanceof ApiError ? error.message : "重置 Passkey 失败，请稍后重试";
      toast.error("重置失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle className="flex items-center gap-2">
            <Fingerprint className="size-4" />
            重置 Passkey
          </AlertDialogTitle>
          <AlertDialogDescription>
            确定清空账号{" "}
            <span className="text-foreground font-medium">{account?.username}</span>{" "}
            的全部 Passkey 吗？
            <br />
            该账号的所有登录会话也会被强制下线，之后需要重新使用密码登录。密码本身不会被修改。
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
            确认重置
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

interface StatusDialogProps extends AccountDialogProps {
  nextStatus: number | null;
}

export function StatusConfirmDialog({
  open,
  onOpenChange,
  account,
  nextStatus,
}: StatusDialogProps) {
  const queryClient = useQueryClient();
  const enabling = nextStatus === 1;
  const mutation = useMutation({
    mutationFn: () => {
      if (!account || nextStatus === null) throw new Error("账号不存在");
      return setAccountStatus(account.id, nextStatus);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["accounts"] });
      toast.success(enabling ? "账号已启用" : "账号已禁用");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "操作失败，请稍后重试";
      toast.error("操作失败", { description: message });
    },
  });

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{enabling ? "启用账号" : "禁用账号"}</AlertDialogTitle>
          <AlertDialogDescription>
            确定{enabling ? "启用" : "禁用"}账号{" "}
            <span className="text-foreground font-medium">{account?.username}</span> 吗？
            {enabling
              ? "启用后该账号可以正常登录。"
              : "禁用后该账号将无法登录，现有会话也会失效。"}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={mutation.isPending}>取消</AlertDialogCancel>
          <AlertDialogAction
            disabled={mutation.isPending}
            className={enabling ? undefined : "bg-destructive text-white hover:bg-destructive/90"}
            onClick={(event) => {
              event.preventDefault();
              mutation.mutate();
            }}
          >
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            确认{enabling ? "启用" : "禁用"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
