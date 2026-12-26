"use client";

import { useMemo } from "react";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { Pencil, Trash2 } from "lucide-react";

import type { UserGroupItem } from "@/api/users";
import { PermissionButton } from "@/components/common/permission-button";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime } from "@/lib/format";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, UserGroupItem>();
const EMPTY_GROUPS: UserGroupItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["remark", "createdAt"]);

interface UserGroupTableProps {
  groups: UserGroupItem[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onEdit: (group: UserGroupItem) => void;
  onDelete: (group: UserGroupItem) => void;
}

export function UserGroupTable({
  groups,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onEdit,
  onDelete,
}: UserGroupTableProps) {
  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("id", {
          header: "ID",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground font-mono text-xs">{getValue()}</span>
          ),
        }),
        helper.accessor("name", {
          header: "名称",
          cell: ({ getValue }) => <span className="font-medium">{getValue()}</span>,
        }),
        helper.accessor("status", {
          header: "状态",
          cell: ({ getValue }) => (
            <Badge variant={getValue() === 1 ? "secondary" : "destructive"}>
              {getValue() === 1 ? "启用" : "禁用"}
            </Badge>
          ),
        }),
        helper.accessor("sort", {
          header: "排序",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{getValue()}</span>
          ),
        }),
        helper.accessor("remark", {
          header: "备注",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{getValue() || "-"}</span>
          ),
        }),
        helper.accessor("createdAt", {
          header: "创建时间",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{formatDateTime(getValue())}</span>
          ),
        }),
        helper.display({
          id: "actions",
          header: "操作",
          cell: ({ row }) => (
            <div className="flex justify-end gap-1">
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user-group:update"}
                aria-label="编辑用户组"
                onClick={() => onEdit(row.original)}
              >
                <Pencil className="size-4" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-destructive/80 hover:bg-destructive/10 hover:text-destructive size-8 rounded-lg"
                permission={"system:user-group:delete"}
                aria-label="删除用户组"
                onClick={() => onDelete(row.original)}
              >
                <Trash2 className="size-4" />
              </PermissionButton>
            </div>
          ),
        }),
      ]),
    [onEdit, onDelete]
  );

  const table = useTable({ features, columns, data: groups ?? EMPTY_GROUPS });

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
          <TableLoadingRows colSpan={7} rows={6} />
        ) : isError ? (
          <TableErrorRow colSpan={7} message={errorMessage} onRetry={onRetry} />
        ) : table.getRowModel().rows.length === 0 ? (
          <TableEmptyRow colSpan={7} title="没有找到匹配的用户组" />
        ) : (
          table.getRowModel().rows.map((row) => (
            <TableRow key={row.id}>
              {row.getAllCells().map((cell) => (
                <TableCell
                  key={cell.id}
                  className={
                    MOBILE_HIDDEN_COLUMNS.has(cell.column.id)
                      ? "hidden md:table-cell"
                      : undefined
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
