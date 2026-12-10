"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { listOAuthConsents, revokeOAuthConsent } from "@/api/oauth-grants";
import type { OAuthConsentItem } from "@/api/oauth-grants";
import { ConfirmDialog } from "@/components/common/confirm-dialog";
import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { SearchInput } from "@/components/common/search-input";
import { FilterBar } from "@/components/common/filter-bar";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePermission } from "@/hooks/use-permission";
import { PERMISSIONS } from "@/types/auth";

export default function OAuthConsentPage() {
  const queryClient = useQueryClient();
  const canRevoke = usePermission(PERMISSIONS.oauthConsentRevoke);
  const [search, setSearch] = useState("");
  const [target, setTarget] = useState<OAuthConsentItem | null>(null);
  const query = useQuery({ queryKey: ["oauth-consents", search], queryFn: () => listOAuthConsents({ page: 1, size: 100, keyword: search || undefined }) });
  const revoke = useMutation({
    mutationFn: revokeOAuthConsent,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["oauth-consents"] });
      setTarget(null);
      toast.success("授权已撤销");
    },
    onError: () => toast.error("撤销失败"),
  });
  return (
    <ListPage
      header={<PageHeader title="用户授权" refreshing={query.isFetching} onRefresh={() => void query.refetch()} />}
      filters={<FilterBar onReset={() => setSearch("")} resetDisabled={!search}><SearchInput value={search} onChange={(event) => setSearch(event.target.value)} placeholder="搜索客户端 ID" containerClassName="w-full sm:w-72" /></FilterBar>}
    >
      <Card><CardContent>
        <Table>
          <TableHeader><TableRow><TableHead>主体</TableHead><TableHead>客户端</TableHead><TableHead>Scope</TableHead><TableHead>授权时间</TableHead><TableHead className="text-right">操作</TableHead></TableRow></TableHeader>
          <TableBody>
            {query.isPending ? <TableRow><TableCell colSpan={5} className="text-muted-foreground py-8 text-center">加载中...</TableCell></TableRow>
              : (query.data?.list ?? []).length === 0 ? <TableRow><TableCell colSpan={5} className="text-muted-foreground py-8 text-center">暂无授权</TableCell></TableRow>
              : query.data?.list.map((item) => (
                <TableRow key={item.id}>
                  <TableCell>{item.subjectName || item.subjectType} <span className="text-muted-foreground text-xs">({item.subjectType}:{item.subjectId})</span></TableCell>
                  <TableCell><div className="font-medium">{item.clientName}</div><div className="text-muted-foreground font-mono text-xs">{item.clientId}</div></TableCell>
                  <TableCell className="max-w-80 truncate text-xs">{item.scope}</TableCell>
                  <TableCell className="text-xs">{item.createdAt}</TableCell>
                  <TableCell className="text-right">{canRevoke ? <Button variant="ghost" size="sm" className="text-destructive" onClick={() => setTarget(item)}>撤销授权</Button> : null}</TableCell>
                </TableRow>
              ))}
          </TableBody>
        </Table>
      </CardContent></Card>
      <ConfirmDialog open={Boolean(target)} onOpenChange={(next) => { if (!next) setTarget(null); }} title="撤销授权" description={target ? `确定撤销 ${target.subjectName || target.subjectId} 对 ${target.clientName} 的授权吗？` : undefined} confirmText="撤销" loading={revoke.isPending} onConfirm={() => { if (target) revoke.mutate(target.id); }} />
    </ListPage>
  );
}
