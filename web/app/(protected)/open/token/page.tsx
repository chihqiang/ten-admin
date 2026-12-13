"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { listOAuthRefreshTokens, listOAuthTokens, revokeOAuthRefreshToken, revokeOAuthToken } from "@/api/oauth-grants";
import type { OAuthRefreshTokenItem, OAuthTokenItem } from "@/api/oauth-grants";
import { ConfirmDialog } from "@/components/common/confirm-dialog";
import { DataPagination } from "@/components/common/data-pagination";
import { FilterBar } from "@/components/common/filter-bar";
import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { SearchInput } from "@/components/common/search-input";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePermission } from "@/hooks/use-permission";
import { PERMISSIONS } from "@/types/auth";

const statusLabel: Record<string, string> = { active: "有效", revoked: "已撤销", expired: "已过期", rotated: "已轮换" };

export default function OAuthTokenPage() {
  const queryClient = useQueryClient();
  const canRevoke = usePermission(PERMISSIONS.oauthTokenRevoke);
  const [kind, setKind] = useState<"access" | "refresh">("access");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(20);
  const [accessTarget, setAccessTarget] = useState<OAuthTokenItem | null>(null);
  const [refreshTarget, setRefreshTarget] = useState<OAuthRefreshTokenItem | null>(null);

  const access = useQuery({ queryKey: ["oauth-tokens", page, size, search], queryFn: () => listOAuthTokens({ page, size, keyword: search || undefined }), enabled: kind === "access" });
  const refresh = useQuery({ queryKey: ["oauth-refresh-tokens", page, size, search], queryFn: () => listOAuthRefreshTokens({ page, size, keyword: search || undefined }), enabled: kind === "refresh" });

  const revokeAccess = useMutation({
    mutationFn: revokeOAuthToken,
    onSuccess: () => { void queryClient.invalidateQueries({ queryKey: ["oauth-tokens"] }); setAccessTarget(null); toast.success("访问令牌已撤销"); },
    onError: () => toast.error("撤销失败"),
  });
  const revokeRefresh = useMutation({
    mutationFn: revokeOAuthRefreshToken,
    onSuccess: () => { void queryClient.invalidateQueries({ queryKey: ["oauth-refresh-tokens"] }); setRefreshTarget(null); toast.success("刷新令牌已撤销"); },
    onError: () => toast.error("撤销失败"),
  });

  const query = kind === "access" ? access : refresh;
  return (
    <ListPage
      header={<PageHeader title="访问令牌" refreshing={query.isFetching} onRefresh={() => void query.refetch()} />}
      filters={(
        <FilterBar onReset={() => setSearch("")} resetDisabled={!search}>
          <div className="flex gap-1 rounded-lg border p-1">
            <Button size="sm" variant={kind === "access" ? "default" : "ghost"} onClick={() => { setKind("access"); setPage(1); }}>访问令牌</Button>
            <Button size="sm" variant={kind === "refresh" ? "default" : "ghost"} onClick={() => { setKind("refresh"); setPage(1); }}>刷新令牌</Button>
          </div>
          <SearchInput value={search} onChange={(event) => { setSearch(event.target.value); setPage(1); }} placeholder="搜索客户端 ID" containerClassName="w-full sm:w-72" />
        </FilterBar>
      )}
    >
      <Card><CardContent>
        {kind === "access" ? (
          <Table>
            <TableHeader><TableRow><TableHead>主体</TableHead><TableHead>客户端</TableHead><TableHead>Scope</TableHead><TableHead>状态</TableHead><TableHead>过期时间</TableHead><TableHead className="text-right">操作</TableHead></TableRow></TableHeader>
            <TableBody>
              {access.isPending ? <TableRow><TableCell colSpan={6} className="text-muted-foreground py-8 text-center">加载中...</TableCell></TableRow>
                : access.isError ? <TableRow><TableCell colSpan={6} className="text-destructive py-8 text-center">加载失败，<button type="button" className="underline" onClick={() => void access.refetch()}>重试</button></TableCell></TableRow>
                : (access.data?.list ?? []).length === 0 ? <TableRow><TableCell colSpan={6} className="text-muted-foreground py-8 text-center">暂无访问令牌</TableCell></TableRow>
                : access.data?.list.map((item) => (
                  <TableRow key={item.id}>
                    <TableCell>{item.subjectName || item.subjectType} <span className="text-muted-foreground text-xs">({item.subjectType}:{item.subjectId})</span></TableCell>
                    <TableCell><div className="font-medium">{item.clientName}</div><div className="text-muted-foreground font-mono text-xs">{item.clientId}</div></TableCell>
                    <TableCell className="max-w-64 truncate text-xs">{item.scopes}</TableCell>
                    <TableCell><Badge variant={item.status === "active" ? "default" : "secondary"}>{statusLabel[item.status] ?? item.status}</Badge></TableCell>
                    <TableCell className="text-xs">{item.expiresAt}</TableCell>
                    <TableCell className="text-right">{canRevoke && item.status === "active" ? <Button variant="ghost" size="sm" className="text-destructive" onClick={() => setAccessTarget(item)}>撤销</Button> : null}</TableCell>
                  </TableRow>
                ))}
            </TableBody>
          </Table>
        ) : (
          <Table>
            <TableHeader><TableRow><TableHead>主体</TableHead><TableHead>客户端</TableHead><TableHead>Scope</TableHead><TableHead>状态</TableHead><TableHead>过期时间</TableHead><TableHead className="text-right">操作</TableHead></TableRow></TableHeader>
            <TableBody>
              {refresh.isPending ? <TableRow><TableCell colSpan={6} className="text-muted-foreground py-8 text-center">加载中...</TableCell></TableRow>
                : refresh.isError ? <TableRow><TableCell colSpan={6} className="text-destructive py-8 text-center">加载失败，<button type="button" className="underline" onClick={() => void refresh.refetch()}>重试</button></TableCell></TableRow>
                : (refresh.data?.list ?? []).length === 0 ? <TableRow><TableCell colSpan={6} className="text-muted-foreground py-8 text-center">暂无刷新令牌</TableCell></TableRow>
                : refresh.data?.list.map((item) => (
                  <TableRow key={item.id}>
                    <TableCell>{item.subjectName || item.subjectType} <span className="text-muted-foreground text-xs">({item.subjectType}:{item.subjectId})</span></TableCell>
                    <TableCell><div className="font-medium">{item.clientName}</div><div className="text-muted-foreground font-mono text-xs">{item.clientId}</div></TableCell>
                    <TableCell className="max-w-64 truncate text-xs">{item.scopes}</TableCell>
                    <TableCell><Badge variant={item.status === "active" ? "default" : "secondary"}>{statusLabel[item.status] ?? item.status}</Badge></TableCell>
                    <TableCell className="text-xs">{item.expiresAt}</TableCell>
                    <TableCell className="text-right">{canRevoke && item.status === "active" ? <Button variant="ghost" size="sm" className="text-destructive" onClick={() => setRefreshTarget(item)}>撤销</Button> : null}</TableCell>
                  </TableRow>
                ))}
            </TableBody>
          </Table>
        )}
      </CardContent></Card>
      <DataPagination page={page} size={size} total={query.data?.total ?? 0} isFetching={query.isFetching} onPageChange={setPage} onSizeChange={(next) => { setSize(next); setPage(1); }} />
      <ConfirmDialog open={Boolean(accessTarget)} onOpenChange={(next) => { if (!next) setAccessTarget(null); }} title="撤销访问令牌" description={accessTarget ? `确定撤销 ${accessTarget.subjectName || accessTarget.subjectId} 的访问令牌吗？` : undefined} confirmText="撤销" loading={revokeAccess.isPending} onConfirm={() => { if (accessTarget) revokeAccess.mutate(accessTarget.id); }} />
      <ConfirmDialog open={Boolean(refreshTarget)} onOpenChange={(next) => { if (!next) setRefreshTarget(null); }} title="撤销刷新令牌" description={refreshTarget ? `确定撤销 ${refreshTarget.subjectName || refreshTarget.subjectId} 的刷新令牌吗？` : undefined} confirmText="撤销" loading={revokeRefresh.isPending} onConfirm={() => { if (refreshTarget) revokeRefresh.mutate(refreshTarget.id); }} />
    </ListPage>
  );
}
