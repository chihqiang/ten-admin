"use client";

/**
 * TenUI 协议列表。
 *
 * 负责数据请求、筛选、分页、行操作和删除确认；页面级 Card 由本组件统一提供。
 */

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useQuery, useQueryClient, useMutation } from "@tanstack/react-query";
import { toast } from "sonner";

import { client, ApiError } from "@/lib/client";
import { LoadingState } from "@/components/common/loading-state";
import type { PageResult } from "@/lib/client";
import { formatMoney, formatNumber } from "@/lib/format";
import { ConfirmDialog } from "@/components/common/confirm-dialog";
import { ListPagination } from "@/components/common/list-pagination";
import { TenUIFilterField } from "@/components/tenui/filter-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { TenUIAction, TenUIColumn, TenUIFilter, TenUINode } from "@/components/tenui/types";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { useTenUIForm } from "@/components/tenui/form-context";

interface TenUIGridProps {
  /** 协议 grid 节点。 */
  node: TenUINode;
}

/** 协议列表：数据、筛选、列、分页和行操作。 */
export function TenUIGrid({ node }: TenUIGridProps) {
  const queryClient = useQueryClient();
  const router = useRouter();
  const form = useTenUIForm();
  const [deleteTarget, setDeleteTarget] = useState<{ row: Record<string, unknown>; action: TenUIAction } | null>(null);
  const dataSource = String(node.props?.dataSource ?? "");
  const pageSize = Number(node.props?.pageSize ?? 20);
  const columns = (node.children ?? []).filter((child) => child.type === "column").map((child) => ({
    field: String(child.props?.field ?? ""),
    label: String(child.props?.label ?? ""),
    format: String(child.props?.format ?? "text") as TenUIColumn["format"],
    options: child.props?.options as TenUIColumn["options"],
  }));
  const filters = (node.props?.filters ?? []) as TenUIFilter[];
  const [page, setPage] = useState(1);
  const [values, setValues] = useState<Record<string, string>>({});
  const debounced = useDebouncedValue(values);

  const query = useQuery({
    queryKey: ["protocol-grid", dataSource, page, debounced],
    queryFn: async () => {
      const params = new URLSearchParams({ page: String(page), size: String(pageSize) });
      Object.entries(debounced).forEach(([key, value]) => { if (value) params.set(key, value); });
      const result = await client.get<PageResult<Record<string, unknown>> | Record<string, unknown>[]>(
        `${dataSource.replace(/^\/+/, "")}?${params.toString()}`,
      );
      return Array.isArray(result)
        ? { list: result, page: 1, size: result.length || pageSize, total: result.length }
        : result;
    },
    enabled: Boolean(dataSource),
  });

  const remove = useMutation({
    mutationFn: async () => {
      if (!deleteTarget?.action.api) return;
      const path = deleteTarget.action.api.replace("{id}", String(deleteTarget.row.id)).replace(/^\/+/, "");
      await client.delete(path);
    },
    onSuccess: () => {
      toast.success("删除成功");
      setDeleteTarget(null);
      void queryClient.invalidateQueries({ queryKey: ["protocol-grid"] });
    },
    onError: (error) => toast.error("删除失败", {
      description: error instanceof ApiError ? error.message : "请稍后重试",
    }),
  });

  if (query.isPending) {
    return <LoadingState label="加载列表..." className="py-12" />;
  }
  if (query.isError) {
    const message = query.error instanceof ApiError ? query.error.message : "列表加载失败";
    return <div className="text-destructive py-12 text-center text-sm">{message}</div>;
  }

  const rows = query.data?.list ?? [];
  const hasActions = (node.actions ?? []).length > 0;
  return (
    <div className="space-y-4">
      {filters.length > 0 ? (
        <div className="flex flex-wrap items-center gap-2">
          {filters.map((filter) => (
            <TenUIFilterField
              key={filter.field}
              filter={filter}
              value={values[filter.field] ?? ""}
              onChange={(value) => { setValues((current) => ({ ...current, [filter.field]: value })); setPage(1); }}
            />
          ))}
          <Button variant="ghost" size="sm" onClick={() => { setValues({}); setPage(1); }} disabled={Object.keys(values).length === 0}>重置</Button>
        </div>
      ) : null}
      <Card>
        <CardContent className="space-y-4">
        <Table>
          <TableHeader>
            <TableRow>
              {columns.map((column) => <TableHead key={column.field}>{column.label}</TableHead>)}
              {hasActions ? <TableHead className="text-right">操作</TableHead> : null}
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.length === 0 ? (
              <TableRow><TableCell colSpan={columns.length + (hasActions ? 1 : 0)} className="text-muted-foreground py-8 text-center">暂无数据</TableCell></TableRow>
            ) : rows.map((row, index) => (
              <TableRow key={String(row.id ?? index)}>
                {columns.map((column) => <TableCell key={column.field}>{formatCell(row[column.field], column)}</TableCell>)}
                {hasActions ? (
                  <TableCell className="text-right">
                    <div className="flex justify-end gap-1">
                      {(node.actions ?? []).map((action) => (
                        <Button
                          key={action.label}
                          variant="ghost"
                          size="sm"
                          type="button"
                          onClick={() => {
                            if (action.type === "edit") form?.openEdit(row);
                            else if (action.type === "delete") setDeleteTarget({ row, action });
                            else if (action.navigate) router.push(action.navigate);
                          }}
                        >
                          {action.label}
                        </Button>
                      ))}
                    </div>
                  </TableCell>
                ) : null}
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {query.data ? <ListPagination page={page} size={pageSize} total={query.data.total} onPageChange={setPage} /> : null}
        </CardContent>
      </Card>
      <ConfirmDialog
        open={deleteTarget !== null}
        onOpenChange={(open) => { if (!open) setDeleteTarget(null); }}
        title={deleteTarget?.action.label ?? "删除"}
        description={deleteTarget?.action.confirm ?? "确定删除吗？"}
        confirmText="删除"
        loading={remove.isPending}
        onConfirm={() => remove.mutate()}
      />
    </div>
  );
}

/** 按协议列格式渲染单元格。 */
function formatCell(value: unknown, column: TenUIColumn) {
  if (value == null || value === "") return "-";
  switch (column.format) {
    case "number": return formatNumber(Number(value) || 0);
    case "money": return formatMoney(Number(value) || 0);
    case "date": return new Date(String(value)).toLocaleDateString();
    case "datetime": return new Date(String(value)).toLocaleString();
    case "enum": return column.options?.find((option) => String(option.value) === String(value))?.label ?? String(value);
    default: return String(value);
  }
}
