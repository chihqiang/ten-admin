"use client";

import { useMemo } from "react";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Lock, Pencil, Trash2 } from "lucide-react";
import { toast } from "sonner";

import { setPermissionStatus, type PermissionItem } from "@/api/permissions";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { RowActions, type RowAction } from "@/components/common/row-actions";
import { Badge } from "@/components/ui/badge";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { usePermission } from "@/hooks/use-permission";
import { ApiError } from "@/lib/client";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, PermissionItem>();
const EMPTY_PERMISSIONS: PermissionItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["sort"]);

interface PermissionTableProps {
  permissions: PermissionItem[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onEdit: (permission: PermissionItem) => void;
  onDelete: (permission: PermissionItem) => void;
}

export function PermissionTable({
  permissions,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onEdit,
  onDelete,
}: PermissionTableProps) {
  const queryClient = useQueryClient();
  const canUpdate = usePermission("system:permission:update");
  const canDelete = usePermission("system:permission:delete");
  const statusMutation = useMutation({
    mutationFn: ({ id, status }: { id: number; status: number }) =>
      setPermissionStatus(id, status),
    onSuccess: (item) => {
      void queryClient.invalidateQueries({ queryKey: ["permissions"] });
      toast.success(item.status === 1 ? "权限已启用" : "权限已禁用");
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "更新权限状态失败";
      toast.error("操作失败", { description: message });
    },
  });

  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("name", {
          header: "权限名称",
          cell: ({ row }) => (
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-1.5">
                <p className="font-medium">{row.original.name}</p>
                {row.original.builtIn ? (
                  <Badge variant="outline" className="font-normal">
                    内置
                  </Badge>
                ) : null}
              </div>
              {row.original.remark ? (
                <p className="text-muted-foreground mt-0.5 truncate text-xs">
                  {row.original.remark}
                </p>
              ) : null}
            </div>
          ),
        }),
        helper.accessor("code", {
          header: "权限码",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground font-mono text-xs">{getValue()}</span>
          ),
        }),
        helper.accessor((row) => row.group, {
          id: "group",
          header: "分组",
          cell: ({ row }) =>
            row.original.group ? (
              <Badge variant="secondary" className="font-normal">
                {row.original.group.name}
              </Badge>
            ) : (
              <span className="text-muted-foreground text-sm">未分组</span>
            ),
        }),
        helper.accessor("sort", {
          header: "排序",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{getValue()}</span>
          ),
        }),
        helper.accessor("status", {
          header: "状态",
          cell: ({ row }) => (
            <div className="flex items-center gap-2">
              <Switch
                checked={row.original.status === 1}
                disabled={!canUpdate || statusMutation.isPending}
                onCheckedChange={(checked) =>
                  statusMutation.mutate({
                    id: row.original.id,
                    status: checked ? 1 : 0,
                  })
                }
              />
              <span className="text-muted-foreground text-xs">
                {row.original.status === 1 ? "启用" : "禁用"}
              </span>
            </div>
          ),
        }),
        helper.display({
          id: "actions",
          header: "操作",
          cell: ({ row }) => {
            const item = row.original;
            const actions: RowAction[] = [];
            if (item.builtIn) {
              // 内置权限不可编辑、删除；保留一个可点击的说明按钮，避免出现无响应的禁用按钮。
              if (canUpdate || canDelete) {
                actions.push({
                  label: "内置权限仅支持启用/禁用",
                  icon: Lock,
                  onClick: () =>
                    toast.info("内置权限仅支持启用/禁用", {
                      description:
                        "内置权限由系统代码定义，权限码用于路由与授权校验，不能编辑或删除；如需自定义权限请点击「新增权限」。",
                    }),
                });
              }
            } else {
              if (canUpdate) {
                actions.push({
                  label: "编辑权限",
                  icon: Pencil,
                  onClick: () => onEdit(item),
                });
              }
              if (canDelete) {
                actions.push({
                  label: "删除权限",
                  icon: Trash2,
                  destructive: true,
                  onClick: () => onDelete(item),
                });
              }
            }
            return <RowActions actions={actions} />;
          },
        }),
      ]),
    [onEdit, onDelete, statusMutation, canUpdate, canDelete]
  );

  const table = useTable({
    features,
    columns,
    data: permissions ?? EMPTY_PERMISSIONS,
  });

  return (
    <Table>
      <TableHeader>
        {table.getHeaderGroups().map((headerGroup) => (
          <TableRow key={headerGroup.id}>
            {headerGroup.headers.map((header) => (
              <TableHead
                key={header.id}
                className={
                  [
                    MOBILE_HIDDEN_COLUMNS.has(header.column.id) ? "hidden md:table-cell" : "",
                    header.column.id === "actions" ? "text-right" : "",
                  ]
                    .filter(Boolean)
                    .join(" ") || undefined
                }
              >
                {header.isPlaceholder
                  ? null
                  : flexRender(header.column.columnDef.header, header.getContext())}
              </TableHead>
            ))}
          </TableRow>
        ))}
      </TableHeader>
      <TableBody>
        {isPending ? (
          <TableLoadingRows colSpan={6} rows={5} />
        ) : isError ? (
          <TableErrorRow colSpan={6} message={errorMessage} onRetry={onRetry} />
        ) : table.getRowModel().rows.length === 0 ? (
          <TableEmptyRow colSpan={6} title="没有找到匹配的权限" />
        ) : (
          table.getRowModel().rows.map((row) => (
            <TableRow key={row.id}>
              {row.getAllCells().map((cell) => (
                <TableCell
                  key={cell.id}
                  className={
                    MOBILE_HIDDEN_COLUMNS.has(cell.column.id) ? "hidden md:table-cell" : undefined
                  }
                >
                  {flexRender(cell.column.columnDef.cell, cell.getContext())}
                </TableCell>
              ))}
            </TableRow>
          ))
        )}
      </TableBody>
    </Table>
  );
}
