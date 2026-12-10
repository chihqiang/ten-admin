"use client";

import { ListPage } from "@/components/common/list-page";
import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { PERMISSIONS } from "@/types/auth";
import { ApiError } from "@/lib/client";
import { deleteChannel, listChannels, updateChannel } from "@/api/channels";
import type { ChannelItem } from "@/api/channels";
import { ChannelFormDialog } from "@/components/custom/channels/channel-form-dialog";
import { ConfirmDialog } from "@/components/common/confirm-dialog";
import { FilterBar } from "@/components/common/filter-bar";
import { PageHeader } from "@/components/common/page-header";
import { PermissionButton } from "@/components/common/permission-button";
import { SearchInput } from "@/components/common/search-input";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Card, CardContent } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { usePermission } from "@/hooks/use-permission";

/** 渠道管理页面。 */
export default function ChannelPage() {
  const queryClient = useQueryClient();
  const canUpdate = usePermission(PERMISSIONS.channelUpdate);
  const canDelete = usePermission(PERMISSIONS.channelDelete);
  const [search, setSearch] = useState("");
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<ChannelItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<ChannelItem | null>(null);
  const [statusTarget, setStatusTarget] = useState<ChannelItem | null>(null);

  const query = useQuery({ queryKey: ["channels"], queryFn: listChannels });
  const rows = useMemo(() => {
    const keyword = search.trim().toLowerCase();
    return (query.data ?? []).filter((item) =>
      !keyword || item.name.toLowerCase().includes(keyword) || item.code.toLowerCase().includes(keyword)
    );
  }, [query.data, search]);

  const toggleStatus = useMutation({
    mutationFn: (item: ChannelItem) => updateChannel(item.id, {
      code: item.code, name: item.name, sort: item.sort,
      status: item.status === 1 ? 0 : 1,
    }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["channels"] });
      toast.success("渠道状态已更新");
    },
    onError: (error) => toast.error("更新失败", {
      description: error instanceof ApiError ? error.message : "请稍后重试",
    }),
  });

  const remove = useMutation({
    mutationFn: (id: number) => deleteChannel(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["channels"] });
      toast.success("渠道已删除");
      setDeleteTarget(null);
    },
    onError: (error) => toast.error("删除失败", {
      description: error instanceof ApiError ? error.message : "请稍后重试",
    }),
  });

  const openCreate = () => {
    setEditing(null);
    setFormOpen(true);
  };
  const openEdit = (item: ChannelItem) => {
    setEditing(item);
    setFormOpen(true);
  };

  return (
    <ListPage
      header={(
      <PageHeader title="渠道管理" refreshing={query.isFetching} onRefresh={() => void query.refetch()}>
        <PermissionButton permission={PERMISSIONS.channelCreate} size="sm" onClick={openCreate}>
          <Plus className="size-4" /> 新增渠道
        </PermissionButton>
      </PageHeader>
      )}
      filters={(
      <FilterBar onReset={() => setSearch("")} resetDisabled={!search}>
        <SearchInput value={search} onChange={(event) => setSearch(event.target.value)} placeholder="搜索渠道名称或编码" containerClassName="w-full sm:w-72" />
      </FilterBar>
      )}
    >

      <Card>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>渠道</TableHead>
                <TableHead>编码</TableHead>
                <TableHead>排序</TableHead>
                <TableHead>状态</TableHead>
                <TableHead className="text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {query.isPending ? (
                <TableRow><TableCell colSpan={5} className="text-muted-foreground py-8 text-center">加载中...</TableCell></TableRow>
              ) : query.isError ? (
                <TableRow><TableCell colSpan={5} className="text-destructive py-8 text-center">渠道加载失败</TableCell></TableRow>
              ) : rows.length === 0 ? (
                <TableRow><TableCell colSpan={5} className="text-muted-foreground py-8 text-center">暂无渠道</TableCell></TableRow>
              ) : rows.map((item) => (
                <TableRow key={item.id}>
                  <TableCell className="font-medium">{item.name}</TableCell>
                  <TableCell className="font-mono text-xs">{item.code}</TableCell>
                  <TableCell>{item.sort}</TableCell>
                  <TableCell>
                    <div className="flex items-center gap-1.5">
                      <Switch
                        checked={item.status === 1}
                        disabled={toggleStatus.isPending}
                        onCheckedChange={() => setStatusTarget(item)}
                        aria-label={item.status === 1 ? "停用渠道" : "启用渠道"}
                      />
                      <span className="text-muted-foreground text-xs">状态</span>
                    </div>
                  </TableCell>
                  <TableCell className="text-right">
                    {canUpdate ? (
                      <Button variant="ghost" size="icon" className="size-8" onClick={() => openEdit(item)} aria-label="编辑渠道">
                        <Pencil className="size-4" />
                      </Button>
                    ) : null}
                    {canDelete ? (
                      <Button variant="ghost" size="icon" className="text-destructive size-8" onClick={() => setDeleteTarget(item)} aria-label="删除渠道">
                        <Trash2 className="size-4" />
                      </Button>
                    ) : null}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {formOpen ? (
        <ChannelFormDialog
          open
          onOpenChange={setFormOpen}
          channel={editing}
          onSaved={() => void queryClient.invalidateQueries({ queryKey: ["channels"] })}
        />
      ) : null}

      <ConfirmDialog
        open={statusTarget !== null}
        onOpenChange={(open) => { if (!open) setStatusTarget(null); }}
        title={statusTarget?.status === 1 ? "停用渠道" : "启用渠道"}
        description={statusTarget ? `确定${statusTarget.status === 1 ? "停用" : "启用"}渠道「${statusTarget.name}」吗？停用后关联业务将不能选择该渠道。` : undefined}
        confirmText={statusTarget?.status === 1 ? "停用" : "启用"}
        destructive={statusTarget?.status === 1}
        loading={toggleStatus.isPending}
        onConfirm={() => {
          if (!statusTarget) return;
          toggleStatus.mutate(statusTarget, { onSettled: () => setStatusTarget(null) });
        }}
      />

      <ConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => { if (!open) setDeleteTarget(null); }}
        title="删除渠道"
        description={deleteTarget ? `确定删除渠道「${deleteTarget.name}」吗？` : undefined}
        confirmText="删除"
        loading={remove.isPending}
        onConfirm={() => { if (deleteTarget) remove.mutate(deleteTarget.id); }}
      />
    </ListPage>
  );
}
