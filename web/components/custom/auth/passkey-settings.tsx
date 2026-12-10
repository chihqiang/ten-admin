"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Fingerprint, Loader2, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { useSiteConfig } from "@/hooks/use-site-config";

import {
  deletePasskey,
  getPasskeyRegisterOptions,
  listPasskeys,
  registerPasskey,
} from "@/api/auth";
import {
  browserSupportsWebAuthn,
  startRegistration,
} from "@simplewebauthn/browser";
import type { PublicKeyCredentialCreationOptionsJSON } from "@simplewebauthn/browser";
import type { PasskeyView } from "@/api/auth";
import { ApiError } from "@/lib/client";
import { Badge } from "@/components/ui/badge";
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
import { Skeleton } from "@/components/ui/skeleton";
import { formatDateTime } from "@/lib/format";

function errorMessage(error: unknown, fallback: string): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return fallback;
}

/** Passkey 列表与添加/删除管理。 */
export function PasskeySettings() {
  const queryClient = useQueryClient();
  const [addOpen, setAddOpen] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<PasskeyView | null>(null);
  const configQuery = useSiteConfig();
  const passkeyEnabled = Boolean(configQuery.data?.passkeyEnabled);
  const query = useQuery({
    queryKey: ["auth", "passkeys"],
    queryFn: listPasskeys,
    enabled: passkeyEnabled,
  });

  if (configQuery.isPending) {
    return <Skeleton className="my-3 h-16 w-full" />;
  }

  if (!passkeyEnabled) {
    return (
      <div className="space-y-1 py-3">
        <p className="text-sm font-medium">Passkeys</p>
        <p className="text-muted-foreground text-xs">
          Passkey 登录未启用，可在服务端 security.passkey 中开启。
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-3 py-3">
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-start">
        <div>
          <p className="text-sm font-medium">Passkeys</p>
          <p className="text-muted-foreground mt-1 text-xs">
            使用指纹、面容或设备 PIN 登录，不再依赖密码。
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="secondary" className="font-normal">
            {query.data?.length ?? 0} 个
          </Badge>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setAddOpen(true)}
          >
            <Plus className="size-4" />
            添加 Passkey
          </Button>
        </div>
      </div>

      {query.isPending ? (
        <Skeleton className="h-12 w-full" />
      ) : query.isError ? (
        <p className="text-muted-foreground py-2 text-xs">
          Passkey 列表加载失败，请稍后重试。
        </p>
      ) : (query.data ?? []).length === 0 ? (
        <div className="text-muted-foreground flex flex-col items-center gap-2 rounded-md border border-dashed py-6 text-center text-xs">
          <Fingerprint className="size-5" />
          还没有绑定 Passkey，添加后可以使用设备生物识别登录。
        </div>
      ) : (
        <ul className="divide-y rounded-md border">
          {query.data.map((passkey) => (
            <li
              key={passkey.id}
              className="flex items-center justify-between gap-3 px-3 py-2.5"
            >
              <div className="min-w-0">
                <p className="truncate text-sm font-medium">{passkey.name}</p>
                <p className="text-muted-foreground mt-0.5 text-[11px]">
                  添加于 {formatDateTime(passkey.createdAt)}
                  {passkey.lastUsedAt
                    ? ` · 最近使用 ${formatDateTime(passkey.lastUsedAt)}`
                    : ""}
                </p>
              </div>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:text-destructive size-8 shrink-0"
                aria-label={`删除 ${passkey.name}`}
                onClick={() => setDeleteTarget(passkey)}
              >
                <Trash2 className="size-4" />
              </Button>
            </li>
          ))}
        </ul>
      )}

      <AddPasskeyDialog
        key={addOpen ? "add-open" : "add-closed"}
        open={addOpen}
        onOpenChange={setAddOpen}
        onAdded={() => {
          void queryClient.invalidateQueries({ queryKey: ["auth", "passkeys"] });
        }}
      />
      <DeletePasskeyDialog
        key={deleteTarget?.id ?? "delete-none"}
        passkey={deleteTarget}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        onDeleted={() => {
          void queryClient.invalidateQueries({ queryKey: ["auth", "passkeys"] });
        }}
      />
    </div>
  );
}

function AddPasskeyDialog({
  open,
  onOpenChange,
  onAdded,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onAdded: () => void;
}) {
  const [name, setName] = useState("我的 Passkey");
  const [password, setPassword] = useState("");

  const mutation = useMutation({
    mutationFn: async () => {
      if (!browserSupportsWebAuthn()) {
        throw new Error("当前浏览器不支持 Passkey");
      }
      if (!password) {
        throw new Error("请输入当前密码");
      }
      const options = await getPasskeyRegisterOptions(password);
      const credential = await startRegistration({
        optionsJSON: options.publicKey as unknown as PublicKeyCredentialCreationOptionsJSON,
      });
      return registerPasskey({
        challengeId: options.challengeId,
        name: name.trim() || "Passkey",
        credential,
      });
    },
    onSuccess: () => {
      toast.success("Passkey 已添加", {
        description: "下次可以直接用生物识别登录。",
      });
      onAdded();
      onOpenChange(false);
    },
    onError: (error) => {
      toast.error("添加 Passkey 失败", {
        description: errorMessage(error, "请稍后重试"),
      });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Fingerprint className="size-4" />
            添加 Passkey
          </DialogTitle>
          <DialogDescription>
            输入当前密码确认身份，然后按系统提示使用指纹、面容或设备 PIN 创建 Passkey。
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-4">
          <div className="space-y-2">
            <label htmlFor="passkey-name" className="text-sm font-medium">
              名称
            </label>
            <Input
              id="passkey-name"
              value={name}
              maxLength={64}
              placeholder="例如 MacBook Touch ID"
              onChange={(event) => setName(event.target.value)}
            />
          </div>
          <div className="space-y-2">
            <label htmlFor="passkey-password" className="text-sm font-medium">
              当前密码
            </label>
            <Input
              id="passkey-password"
              type="password"
              value={password}
              autoComplete="current-password"
              placeholder="用于确认是本人操作"
              onChange={(event) => setPassword(event.target.value)}
            />
          </div>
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
            disabled={mutation.isPending}
            onClick={() => mutation.mutate()}
          >
            {mutation.isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Fingerprint className="size-4" />
            )}
            {mutation.isPending ? "等待设备验证..." : "创建 Passkey"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function DeletePasskeyDialog({
  passkey,
  onOpenChange,
  onDeleted,
}: {
  passkey: PasskeyView | null;
  onOpenChange: (open: boolean) => void;
  onDeleted: () => void;
}) {
  const [password, setPassword] = useState("");

  const mutation = useMutation({
    mutationFn: async () => {
      if (!passkey) throw new Error("Passkey 不存在");
      if (!password) throw new Error("请输入当前密码");
      await deletePasskey(passkey.id, password);
    },
    onSuccess: () => {
      toast.success("Passkey 已删除");
      onDeleted();
      onOpenChange(false);
    },
    onError: (error) => {
      toast.error("删除 Passkey 失败", {
        description: errorMessage(error, "请稍后重试"),
      });
    },
  });

  return (
    <Dialog open={Boolean(passkey)} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>删除 Passkey</DialogTitle>
          <DialogDescription>
            删除“{passkey?.name}”后，该设备将无法再用 Passkey 登录。请输入当前密码确认。
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-2">
          <label htmlFor="delete-passkey-password" className="text-sm font-medium">
            当前密码
          </label>
          <Input
            id="delete-passkey-password"
            type="password"
            value={password}
            autoComplete="current-password"
            placeholder="用于确认是本人操作"
            onChange={(event) => setPassword(event.target.value)}
          />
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
            variant="destructive"
            disabled={mutation.isPending}
            onClick={() => mutation.mutate()}
          >
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
            删除
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
