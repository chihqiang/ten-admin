"use client";

/**
 * TenUI 协议树形列表。
 *
 * 支持折叠、局部搜索、扁平搜索结果、拖拽排序和行操作。
 */

import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ChevronDown, ChevronRight, Pencil, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { client, ApiError } from "@/lib/client";
import { LoadingState } from "@/components/common/loading-state";
import { formatNumber } from "@/lib/format";
import { ConfirmDialog } from "@/components/common/confirm-dialog";
import { TenUIFilterField } from "@/components/tenui/filter-field";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { TenUIAction, TenUIColumn, TenUIFilter, TenUINode } from "@/components/tenui/types";
import { useTenUIForm } from "@/components/tenui/form-context";

interface TenUITreeProps {
  /** 协议 tree 节点。 */
  node: TenUINode;
}

/** 树展开后的扁平行，便于表格渲染。 */
interface TreeEntry {
  /** 原始行数据。 */
  row: Record<string, unknown>;
  /** 相对根节点的缩进层级。 */
  depth: number;
  /** 父节点 ID。 */
  parentId: unknown;
  /** 是否存在子节点。 */
  hasChildren: boolean;
  /** 扁平搜索结果中的父级路径。 */
  path?: string;
}

/** 协议树形列表。 */
export function TenUITree({ node }: TenUITreeProps) {
  const queryClient = useQueryClient();
  const router = useRouter();
  const form = useTenUIForm();
  const dataSource = String(node.props?.dataSource ?? "");
  const childrenField = String(node.props?.childrenField ?? "children");
  const parentField = String(node.props?.parentField ?? "parentId");
  const sortAPI = String(node.props?.sortApi ?? "");
  const columns = (node.children ?? []).filter((child) => child.type === "column").map((child) => ({
    field: String(child.props?.field ?? ""),
    label: String(child.props?.label ?? ""),
    format: String(child.props?.format ?? "text") as TenUIColumn["format"],
    options: child.props?.options as TenUIColumn["options"],
  }));
  const filters = useMemo(() => (node.props?.filters ?? []) as TenUIFilter[], [node.props?.filters]);
  const flatSearch = node.props?.searchMode === "flat";
  const iconActions = node.props?.actionStyle === "icon";
  const [filterValues, setFilterValues] = useState<Record<string, string>>({});
  const [expanded, setExpanded] = useState<Set<unknown>>(new Set());
  const [dragId, setDragId] = useState<unknown>(null);
  const [dragOverId, setDragOverId] = useState<unknown>(null);
  const [deleteTarget, setDeleteTarget] = useState<{ row: Record<string, unknown>; action: TenUIAction } | null>(null);
  const searchActive = filters.some((filter) => (filterValues[filter.field] ?? "").trim() !== "");
  const effectiveExpanded = useMemo(() => {
    const parentId = form?.preset?.parentId;
    if (parentId == null) return expanded;
    const next = new Set(expanded);
    next.add(parentId);
    return next;
  }, [expanded, form?.preset]);

  const query = useQuery({
    queryKey: ["protocol-tree", dataSource],
    queryFn: () => client.get<Record<string, unknown>[]>(dataSource.replace(/^\/+/, "")),
    enabled: Boolean(dataSource),
  });

  const filteredData = useMemo(() => flatSearch ? (query.data ?? []) : filterTree(query.data ?? [], filters, filterValues, childrenField), [query.data, filters, filterValues, childrenField, flatSearch]);
  const entries = useMemo(
    () => flatSearch && filters.some((filter) => (filterValues[filter.field] ?? "").trim())
      ? searchTree(filteredData, filters, filterValues, childrenField)
      : flattenTree(filteredData, childrenField, effectiveExpanded),
    [filteredData, childrenField, effectiveExpanded, filters, filterValues, flatSearch],
  );
  const remove = useMutation({
    mutationFn: async () => {
      if (!deleteTarget?.action.api) return;
      await client.delete(deleteTarget.action.api.replace("{id}", String(deleteTarget.row.id)).replace(/^\/+/, ""));
    },
    onSuccess: () => {
      toast.success("删除成功");
      setDeleteTarget(null);
      void queryClient.invalidateQueries({ queryKey: ["protocol-tree"] });
    },
    onError: (error) => toast.error("删除失败", {
      description: error instanceof ApiError ? error.message : "请稍后重试",
    }),
  });
  const sort = useMutation({
    mutationFn: (items: Array<{ id: unknown; sort: number }>) => client.put(sortAPI.replace(/^\/+/, ""), { items }),
    onSuccess: () => void queryClient.invalidateQueries({ queryKey: ["protocol-tree"] }),
    onError: (error) => toast.error("排序失败", {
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

  const drop = (target: TreeEntry) => {
    if (!sortAPI || searchActive || dragId == null || dragId === target.row.id) return;
    const source = entries.find((entry) => entry.row.id === dragId);
    if (!source || String(source.parentId) !== String(target.parentId)) {
      toast.error("只能在同一级内排序");
      return;
    }
    const siblings = entries.filter((entry) => String(entry.parentId) === String(source.parentId));
    const ids = siblings.map((entry) => entry.row.id);
    const from = ids.indexOf(source.row.id);
    const to = ids.indexOf(target.row.id);
    if (from < 0 || to < 0) return;
    ids.splice(from, 1);
    ids.splice(to, 0, source.row.id);
    sort.mutate(ids.map((id, index) => ({ id, sort: index * 10 })));
  };

  const hasActions = (node.actions ?? []).length > 0;
  return (
    <div className="space-y-4">
      {filters.length > 0 ? (
        <div className="flex flex-wrap items-center gap-2">
          {filters.map((filter) => (
            <TenUIFilterField
              key={filter.field}
              filter={filter}
              value={filterValues[filter.field] ?? ""}
              onChange={(value) => setFilterValues((current) => ({ ...current, [filter.field]: value }))}
            />
          ))}
          <Button variant="ghost" size="sm" onClick={() => setFilterValues({})} disabled={Object.keys(filterValues).length === 0}>重置</Button>
        </div>
      ) : null}
      <Card>
        <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              {columns.map((column) => <TableHead key={column.field}>{column.label}</TableHead>)}
              {hasActions ? <TableHead className="text-right">操作</TableHead> : null}
            </TableRow>
          </TableHeader>
          <TableBody>
            {entries.length === 0 ? (
              <TableRow><TableCell colSpan={columns.length + (hasActions ? 1 : 0)} className="text-muted-foreground py-8 text-center">暂无数据</TableCell></TableRow>
            ) : entries.map((entry) => (
              <TableRow
                key={String(entry.row.id)}
                draggable={Boolean(sortAPI) && !searchActive}
                className={dragOverId === entry.row.id ? "bg-muted/60" : undefined}
                onDragStart={() => setDragId(entry.row.id)}
                onDragEnd={() => { setDragId(null); setDragOverId(null); }}
                onDragOver={(event) => { event.preventDefault(); setDragOverId(entry.row.id); }}
                onDrop={() => { drop(entry); setDragId(null); setDragOverId(null); }}
              >
                <TableCell>
                  <div className="flex items-center" style={{ paddingLeft: entry.depth * 18 }}>
                    {entry.hasChildren ? (
                      <Button variant="ghost" size="icon" className="mr-1 size-6" onClick={() => setExpanded((current) => toggle(current, entry.row.id))}>
                        {effectiveExpanded.has(entry.row.id) ? <ChevronDown className="size-3" /> : <ChevronRight className="size-3" />}
                      </Button>
                    ) : <span className="mr-1 inline-block size-6" />}
                    <div className="min-w-0">
                      <div className="font-medium">{formatCell(entry.row[columns[0]?.field ?? ""], columns[0])}</div>
                      {entry.path ? <div className="text-muted-foreground mt-0.5 text-xs">{entry.path}</div> : null}
                    </div>
                  </div>
                </TableCell>
                {columns.slice(1).map((column) => <TableCell key={column.field}>{formatCell(entry.row[column.field], column)}</TableCell>)}
                {hasActions ? (
                  <TableCell className="text-right">
                    <div className="flex justify-end gap-1">
                      {(node.actions ?? []).map((action) => (
                        <Button
                          key={action.label}
                          variant={iconActions && action.type === "delete" ? "ghost" : "ghost"}
                          size={iconActions ? "icon" : "sm"}
                          type="button"
                          title={action.label}
                          aria-label={action.label}
                          className={iconActions && action.type === "delete" ? "text-destructive size-8" : iconActions ? "size-8" : undefined}
                          onClick={() => {
                            if (action.type === "create-child") form?.openCreate({ [parentField]: entry.row.id });
                            else if (action.type === "edit") form?.openEdit(entry.row);
                            else if (action.type === "delete") setDeleteTarget({ row: entry.row, action });
                            else if (action.navigate) router.push(action.navigate);
                          }}
                        >
                          {iconActions ? <ActionIcon type={action.type} /> : action.label}
                        </Button>
                      ))}
                    </div>
                  </TableCell>
                ) : null}
              </TableRow>
            ))}
          </TableBody>
        </Table>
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

/** 根据协议操作类型渲染菜单式图标。 */
function ActionIcon({ type }: { type: string }) {
  if (type === "create-child") return <Plus className="size-4" />;
  if (type === "edit") return <Pencil className="size-4" />;
  if (type === "delete") return <Trash2 className="size-4" />;
  return <span className="text-xs">操作</span>;
}

/** 生成扁平搜索结果，并保留父级路径。 */
function searchTree(nodes: Record<string, unknown>[], filters: TenUIFilter[], values: Record<string, string>, childrenField: string, ancestors: string[] = []): TreeEntry[] {
  return nodes.flatMap((row) => {
    const children = Array.isArray(row[childrenField]) ? row[childrenField] as Record<string, unknown>[] : [];
    const path = ancestors.length ? ancestors.join(" / ") : "";
    const matched = filters.every((filter) => {
      const term = (values[filter.field] ?? "").trim();
      return !term || String(row[filter.field] ?? "").toLowerCase().includes(term.toLowerCase());
    });
    const own = matched && filters.some((filter) => (values[filter.field] ?? "").trim())
      ? [{ row, depth: 0, parentId: 0, hasChildren: false, path }]
      : [];
    return [...own, ...searchTree(children, filters, values, childrenField, [...ancestors, String(row.name ?? "")])];
  });
}

/** 过滤树并保留命中节点的祖先路径。 */
function filterTree(nodes: Record<string, unknown>[], filters: TenUIFilter[], values: Record<string, string>, childrenField: string): Record<string, unknown>[] {
  const active = filters.filter((filter) => (values[filter.field] ?? "").trim() !== "");
  if (active.length === 0) return nodes;
  return nodes.flatMap((row) => {
    const rawChildren = Array.isArray(row[childrenField]) ? row[childrenField] as Record<string, unknown>[] : [];
    const children = filterTree(rawChildren, filters, values, childrenField);
    const matched = active.every((filter) => String(row[filter.field] ?? "").toLowerCase().includes(values[filter.field].trim().toLowerCase()));
    return matched || children.length > 0 ? [{ ...row, [childrenField]: children }] : [];
  });
}

/** 按展开状态把树拍平成表格行。 */
function flattenTree(nodes: Record<string, unknown>[], childrenField: string, expanded: Set<unknown>): TreeEntry[] {
  const out: TreeEntry[] = [];
  const walk = (items: Record<string, unknown>[], depth: number, parentId: unknown) => {
    for (const row of items) {
      const children = Array.isArray(row[childrenField]) ? row[childrenField] as Record<string, unknown>[] : [];
      out.push({ row, depth, parentId, hasChildren: children.length > 0 });
      if (children.length > 0 && expanded.has(row.id)) walk(children, depth + 1, row.id);
    }
  };
  walk(nodes, 0, 0);
  return out;
}

function toggle(current: Set<unknown>, id: unknown) {
  const next = new Set(current);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  return next;
}

function formatCell(value: unknown, column?: TenUIColumn) {
  if (value == null || value === "") return "-";
  switch (column?.format) {
    case "number": return formatNumber(Number(value) || 0);
    case "date": return new Date(String(value)).toLocaleDateString();
    case "datetime": return new Date(String(value)).toLocaleString();
    case "enum": return column.options?.find((option) => String(option.value) === String(value))?.label ?? String(value);
    default: return String(value);
  }
}
