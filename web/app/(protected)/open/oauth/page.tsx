"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Copy, ExternalLink, KeyRound, Loader2, Plus, RefreshCw, Search, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { createOAuthClient, deleteOAuthClient, getOAuthClientOptions, listOAuthClients, rotateOAuthClientSecret, updateOAuthClient } from "@/api/oauth-clients";
import type { OAuthClient, OAuthClientPayload } from "@/api/oauth-clients";
import { ApiError } from "@/lib/client";
import { copyText } from "@/lib/clipboard";
import { ConfirmDialog } from "@/components/common/confirm-dialog";
import { DataPagination } from "@/components/common/data-pagination";
import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { Button } from "@/components/ui/button";
import { PermissionButton } from "@/components/common/permission-button";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent } from "@/components/ui/card";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePermission } from "@/hooks/use-permission";
import { PERMISSIONS } from "@/types/auth";

const emptyForm: OAuthClientPayload = {
  clientId: "", name: "", redirectUris: [], scopes: [],
  grantTypes: ["authorization_code"], subjectTypes: ["account"], pkceRequired: true, status: 1,
};

function errorMessage(error: unknown, fallback: string) {
  return error instanceof ApiError ? error.message : fallback;
}

/** 生成符合 OAuth client_id 规则的随机值。 */
function generateClientId() {
  return crypto.randomUUID().replaceAll("-", "");
}

/** 生成 PKCE 测试参数并打开授权页。 */
async function openAuthorizePage(item: OAuthClient) {
  const redirectUri = item.redirectUris[0];
  if (!redirectUri || item.scopes.length === 0 || !item.grantTypes.includes("authorization_code")) {
    toast.error("请先配置回调地址、scope 和 authorization_code");
    return;
  }
  const verifier = crypto.randomUUID().replaceAll("-", "");
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(verifier));
  const challenge = btoa(String.fromCharCode(...new Uint8Array(digest)))
    .replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
  const params = new URLSearchParams({
    client_id: item.clientId,
    redirect_uri: redirectUri,
    response_type: "code",
    scope: item.scopes.join(" "),
    state: crypto.randomUUID(),
    code_challenge: challenge,
    code_challenge_method: "S256",
    nonce: crypto.randomUUID(),
  });
  sessionStorage.setItem(`oauth-verifier:${item.clientId}`, verifier);
  window.open(`/admin/oauth/authorize?${params}`, "_blank", "noopener,noreferrer");
}

export default function OAuthClientPage() {
  const queryClient = useQueryClient();
  const canUpdate = usePermission(PERMISSIONS.oauthClientUpdate);
  const canDelete = usePermission(PERMISSIONS.oauthClientDelete);
  const canRotate = usePermission(PERMISSIONS.oauthClientRotateSecret);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<OAuthClient | null>(null);
  const [form, setForm] = useState<OAuthClientPayload>(emptyForm);
  const [secret, setSecret] = useState("");
  const [scopeSearch, setScopeSearch] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<OAuthClient | null>(null);
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(20);

  const query = useQuery({
    queryKey: ["oauth-clients", page, size],
    queryFn: () => listOAuthClients({ page, size }),
  });
  const subjectType = form.subjectTypes[0] ?? "account";
  const options = useQuery({
    queryKey: ["oauth-client-options", subjectType],
    queryFn: () => getOAuthClientOptions(subjectType),
  });
  const optionScopes = options.data?.scopes ?? [];
  const visibleScopes = optionScopes.filter((item) =>
    !scopeSearch.trim() || item.toLowerCase().includes(scopeSearch.trim().toLowerCase())
  );
  // 运维可能已保存当前不可选的 scope（如 OIDC 停用后的 openid），编辑时仍需展示以便取消勾选。
  const staleScopes = form.scopes.filter((item) =>
    !optionScopes.includes(item) && (!scopeSearch.trim() || item.toLowerCase().includes(scopeSearch.trim().toLowerCase()))
  );
  const displayedScopes = [...visibleScopes, ...staleScopes];

  /** 新增客户端时默认勾选当前主体可用的全部 scope。 */
  const applyDefaultScopes = async (nextSubject: string, isEditing: boolean) => {
    if (isEditing) return;
    try {
      const data = await queryClient.fetchQuery({
        queryKey: ["oauth-client-options", nextSubject],
        queryFn: () => getOAuthClientOptions(nextSubject),
      });
      setForm((prev) => (prev.subjectTypes[0] === nextSubject && prev.scopes.length === 0
        ? { ...prev, scopes: data.scopes }
        : prev));
    } catch {
      // 可选项加载失败时保持未选择，由用户手动勾选。
    }
  };

  const save = useMutation({
    mutationFn: async (payload: OAuthClientPayload) => {
      if (editing) {
        const updated = await updateOAuthClient(editing.clientId, payload);
        return { client: updated, clientSecret: "" };
      }
      return createOAuthClient(payload);
    },
    onSuccess: (result) => {
      void queryClient.invalidateQueries({ queryKey: ["oauth-clients"] });
      setOpen(false);
      if ("clientSecret" in result) setSecret(result.clientSecret);
      toast.success(editing ? "客户端已更新" : "客户端已创建");
    },
    onError: (error) => toast.error("保存失败", { description: errorMessage(error, "请稍后重试") }),
  });

  const remove = useMutation({
    mutationFn: deleteOAuthClient,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["oauth-clients"] });
      setDeleteTarget(null);
      toast.success("客户端已删除");
    },
    onError: (error) => toast.error("删除失败", { description: errorMessage(error, "请稍后重试") }),
  });

  const rotate = useMutation({
    mutationFn: rotateOAuthClientSecret,
    onSuccess: (result) => {
      void queryClient.invalidateQueries({ queryKey: ["oauth-clients"] });
      setSecret(result.clientSecret);
      toast.success("密钥已重置");
    },
    onError: (error) => toast.error("重置失败", { description: errorMessage(error, "请稍后重试") }),
  });

  const openCreate = () => {
    setEditing(null);
    setForm(emptyForm);
    setScopeSearch("");
    setOpen(true);
    void applyDefaultScopes("account", false);
  };

  const openEdit = (item: OAuthClient) => {
    setEditing(item);
    setForm({
      clientId: item.clientId, name: item.name, redirectUris: item.redirectUris,
      scopes: item.scopes, grantTypes: item.grantTypes, subjectTypes: item.subjectTypes,
      pkceRequired: item.pkceRequired, status: item.status,
    });
    setScopeSearch("");
    setOpen(true);
  };

  const toggle = (values: string[], value: string) => values.includes(value)
    ? values.filter((item) => item !== value)
    : [...values, value];

  const submit = () => {
    const redirectUris = form.redirectUris.map((item) => item.trim()).filter(Boolean);
    if (!form.clientId.trim() || !form.name.trim() || redirectUris.length === 0 || form.scopes.length === 0) {
      toast.error("请填写 client_id、名称、回调地址和 scope");
      return;
    }
    save.mutate({ ...form, redirectUris, clientId: form.clientId.trim(), name: form.name.trim() });
  };

  return (
    <ListPage
      header={(
        <PageHeader title="OAuth 客户端" refreshing={query.isFetching} onRefresh={() => void query.refetch()}>
          <PermissionButton permission={PERMISSIONS.oauthClientCreate} size="sm" onClick={openCreate}><Plus className="size-4" />新增客户端</PermissionButton>
        </PageHeader>
      )}
    >
      <Card><CardContent>
        <Table>
          <TableHeader><TableRow>
            <TableHead>Client ID</TableHead><TableHead>名称</TableHead><TableHead>主体</TableHead>
            <TableHead>Scope</TableHead><TableHead>授权 / 令牌</TableHead><TableHead>状态</TableHead><TableHead className="text-right">操作</TableHead>
          </TableRow></TableHeader>
          <TableBody>
            {query.isPending ? <TableRow><TableCell colSpan={6} className="text-muted-foreground py-8 text-center">加载中...</TableCell></TableRow>
              : query.isError ? <TableRow><TableCell colSpan={6} className="text-destructive py-8 text-center">加载失败，<button type="button" className="underline" onClick={() => void query.refetch()}>重试</button></TableCell></TableRow>
              : (query.data?.list ?? []).length === 0 ? <TableRow><TableCell colSpan={6} className="text-muted-foreground py-8 text-center">暂无客户端</TableCell></TableRow>
              : query.data?.list.map((item) => (
                <TableRow key={item.clientId}>
                  <TableCell className="font-mono text-xs">{item.clientId}</TableCell>
                  <TableCell>{item.name}</TableCell>
                  <TableCell>{item.subjectTypes.join(" / ")}</TableCell>
                  <TableCell className="max-w-56 truncate text-xs">{item.scopes.join(" ")}</TableCell>
                  <TableCell className="text-xs">{item.consentCount} / {item.accessCount + item.refreshCount}</TableCell>
                  <TableCell>{item.status === 1 ? "启用" : "停用"}</TableCell>
                  <TableCell className="text-right">
                    <Button variant="ghost" size="sm" onClick={() => void openAuthorizePage(item)}><ExternalLink className="size-3.5" />授权测试</Button>
                    {canUpdate ? <Button variant="ghost" size="sm" onClick={() => openEdit(item)}>编辑</Button> : null}
                    {canRotate ? <Button variant="ghost" size="sm" disabled={rotate.isPending} onClick={() => rotate.mutate(item.clientId)}><KeyRound className="size-3.5" />重置密钥</Button> : null}
                    {canDelete ? <Button variant="ghost" size="sm" className="text-destructive" disabled={remove.isPending} onClick={() => setDeleteTarget(item)}><Trash2 className="size-3.5" /></Button> : null}
                  </TableCell>
                </TableRow>
              ))}
          </TableBody>
        </Table>
      </CardContent></Card>
      <DataPagination page={page} size={size} total={query.data?.total ?? 0} isFetching={query.isFetching} onPageChange={setPage} onSizeChange={(next) => { setSize(next); setPage(1); }} />

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader><DialogTitle>{editing ? "编辑 OAuth 客户端" : "新增 OAuth 客户端"}</DialogTitle></DialogHeader>
          <div className="space-y-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="grid gap-2">
                <Label htmlFor="oauth-client-id">Client ID</Label>
                <div className="flex gap-2">
                  <Input id="oauth-client-id" value={form.clientId} disabled={Boolean(editing)} onChange={(e) => setForm({ ...form, clientId: e.target.value })} placeholder="oauth-..." />
                  {!editing ? <Button type="button" variant="outline" size="icon" aria-label="生成 Client ID" onClick={() => setForm({ ...form, clientId: generateClientId() })}><RefreshCw className="size-4" /></Button> : null}
                </div>
              </div>
              <div className="grid gap-2"><Label htmlFor="oauth-name">名称</Label><Input id="oauth-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></div>
            </div>
            <div className="grid gap-2">
              <Label>回调地址</Label>
              <div className="space-y-2">
                {form.redirectUris.map((uri, index) => (
                  <div key={index} className="flex items-center gap-2">
                    <Input value={uri} placeholder="https://example.com/callback" onChange={(event) => {
                      const redirectUris = form.redirectUris.map((item, i) => i === index ? event.target.value : item);
                      setForm({ ...form, redirectUris });
                    }} />
                    <Button type="button" variant="ghost" size="icon" aria-label="删除回调地址" onClick={() => setForm({ ...form, redirectUris: form.redirectUris.filter((_, i) => i !== index) })}>
                      <Trash2 className="size-4" />
                    </Button>
                  </div>
                ))}
              </div>
              <Button type="button" variant="outline" size="sm" className="w-fit" onClick={() => setForm({ ...form, redirectUris: [...form.redirectUris, ""] })}>
                <Plus className="size-4" /> 添加回调地址
              </Button>
            </div>
            <div className="grid gap-2"><Label>Subject 类型</Label><div className="flex flex-wrap gap-2">{(options.data?.subjectTypes ?? ["account", "user"]).map((item) => <Button key={item} type="button" size="sm" variant={subjectType === item ? "default" : "outline"} onClick={() => {
                setForm({ ...form, subjectTypes: [item], scopes: [] });
                void applyDefaultScopes(item, Boolean(editing));
              }}>{item}</Button>)}</div></div>
            <div className="grid gap-2"><Label>Grant Type</Label><div className="flex flex-wrap gap-2">{(options.data?.grantTypes ?? ["authorization_code"]).map((item) => <Button key={item} type="button" size="sm" variant={form.grantTypes.includes(item) ? "default" : "outline"} onClick={() => setForm({ ...form, grantTypes: toggle(form.grantTypes, item) })}>{item}</Button>)}</div></div>
            <div className="grid gap-2">
              <div className="flex items-center justify-between">
                <Label>Scope</Label>
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <span>已选 {form.scopes.length}</span>
                  <Button type="button" variant="ghost" size="sm" onClick={() => setForm({ ...form, scopes: form.scopes.length === displayedScopes.length ? [] : Array.from(new Set([...form.scopes, ...displayedScopes])) })}>全选</Button>
                  <Button type="button" variant="ghost" size="sm" onClick={() => setForm({ ...form, scopes: [] })}>清空</Button>
                </div>
              </div>
              <div className="relative">
                <Search className="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-3.5 -translate-y-1/2" />
                <Input value={scopeSearch} onChange={(event) => setScopeSearch(event.target.value)} placeholder="搜索 scope" className="pl-8" />
              </div>
              <div className="max-h-52 overflow-y-auto rounded-lg border p-2">
                <div className="grid gap-2 sm:grid-cols-2">
                  {displayedScopes.map((item) => {
                    const selected = form.scopes.includes(item);
                    return (
                      <button key={item} type="button" onClick={() => setForm({ ...form, scopes: toggle(form.scopes, item) })}
                        className={selected ? "border-brand-200 bg-brand-50 text-brand-700 flex items-center justify-between rounded-lg border px-3 py-2 text-left text-xs" : "text-muted-foreground hover:bg-muted/60 flex items-center justify-between rounded-lg border px-3 py-2 text-left text-xs"}>
                        <span className="font-mono">{item}</span>
                        {selected ? <Check className="size-3.5 shrink-0" /> : null}
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>
            <div className="grid gap-3 rounded-lg border p-4 sm:grid-cols-2">
              <div className="flex items-center justify-between gap-3"><div><Label>强制 PKCE</Label><p className="text-muted-foreground mt-1 text-xs">公开客户端必须开启。</p></div><Switch checked={form.pkceRequired} onCheckedChange={(checked) => setForm({ ...form, pkceRequired: checked })} /></div>
              <div className="flex items-center justify-between gap-3"><div><Label>启用客户端</Label><p className="text-muted-foreground mt-1 text-xs">停用后不能发起授权。</p></div><Switch checked={form.status === 1} onCheckedChange={(checked) => setForm({ ...form, status: checked ? 1 : 0 })} /></div>
            </div>
          </div>
          <DialogFooter><Button variant="outline" onClick={() => setOpen(false)}>取消</Button><Button disabled={save.isPending} onClick={submit}>{save.isPending ? <Loader2 className="size-4 animate-spin" /> : null}保存</Button></DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={Boolean(secret)} onOpenChange={(next) => { if (!next) setSecret(""); }}>
        <DialogContent><DialogHeader><DialogTitle>客户端密钥</DialogTitle></DialogHeader>
          <p className="text-muted-foreground text-sm">密钥只显示一次，请立即保存。</p>
          <div className="flex gap-2"><Input readOnly value={secret} className="font-mono text-xs" /><Button variant="outline" onClick={() => { if (secret) void copyText(secret).then((ok) => ok ? toast.success("已复制") : toast.error("复制失败")); }}><Copy className="size-4" /></Button></div>
          <DialogFooter><Button onClick={() => setSecret("")}>完成</Button></DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(next) => { if (!next) setDeleteTarget(null); }}
        title="删除 OAuth 客户端"
        description={deleteTarget ? `确定删除客户端「${deleteTarget.clientId}」吗？删除后已签发的 token 将无法继续使用。` : undefined}
        confirmText="删除"
        loading={remove.isPending}
        onConfirm={() => { if (deleteTarget) remove.mutate(deleteTarget.clientId); }}
      />
    </ListPage>
  );
}
