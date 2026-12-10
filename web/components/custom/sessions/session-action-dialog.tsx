"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { revokeAccountSessions, revokeSession } from "@/api/sessions";
import type { SessionItem } from "@/api/sessions";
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

interface SessionActionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  session: SessionItem | null;
  mode: "session" | "account" | null;
}

export function SessionActionDialog({
  open,
  onOpenChange,
  session,
  mode,
}: SessionActionDialogProps) {
  const queryClient = useQueryClient();
  const revokeAccount = mode === "account";
  const mutation = useMutation({
    mutationFn: () => {
      if (!session) throw new Error("会话不存在");
      return revokeAccount
        ? revokeAccountSessions(session.accountId)
        : revokeSession(session.sessionId);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["sessions"] });
      toast.success(revokeAccount ? "该账号的所有会话已下线" : "会话已下线");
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
          <AlertDialogTitle>{revokeAccount ? "下线该账号全部会话" : "强制下线"}</AlertDialogTitle>
          <AlertDialogDescription>
            {revokeAccount ? (
              <>
                将强制下线账号{" "}
                <span className="text-foreground font-medium">{session?.username}</span>{" "}
                的全部在线会话，该账号需要重新登录。
              </>
            ) : (
              <>
                确定下线账号{" "}
                <span className="text-foreground font-medium">{session?.username}</span>{" "}
                的当前会话吗？
              </>
            )}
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
            确认下线
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
