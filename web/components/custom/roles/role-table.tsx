"use client";

import { useMemo } from "react";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { dataScopeLabel, type RoleItem } from "@/api/roles";
import { RoleActions } from "@/components/custom/roles/role-actions";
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
const helper = createColumnHelper<typeof features, RoleItem>();
const EMPTY_ROLES: RoleItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["dataScope", "permissions", "createdAt"]);

interface RoleTableProps {
  roles: RoleItem[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onEdit: (role: RoleItem) => void;
  onAssignPermissions: (role: RoleItem) => void;
  onAssignDataScope: (role: RoleItem) => void;
  onDelete: (role: RoleItem) => void;
}

export function RoleTable({
  roles,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onEdit,
  onAssignPermissions,
  onAssignDataScope,
  onDelete,
}: RoleTableProps) {
  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("name", {
          header: "角色",
          cell: ({ row }) => (
            <div className="min-w-0">
              <p className="font-medium">{row.original.name}</p>
              <p className="text-muted-foreground mt-0.5 font-mono text-xs">
                {row.original.code}
              </p>
            </div>
          ),
        }),
        helper.accessor("status", {
          header: "状态",
          cell: ({ getValue }) => (
            <Badge variant={getValue() === 1 ? "secondary" : "destructive"}>
              {getValue() === 1 ? "启用" : "禁用"}
            </Badge>
          ),
        }),
        helper.accessor("dataScope", {
          header: "数据范围",
          cell: ({ getValue }) => (
            <Badge variant="outline" className="font-normal">
              {dataScopeLabel(getValue())}
            </Badge>
          ),
        }),
        helper.accessor((row) => row.permissions, {
          id: "permissions",
          header: "权限",
          cell: ({ row }) => (
            <span className="text-muted-foreground text-sm">
              {(row.original.permissions ?? []).length} 项
            </span>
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
            <RoleActions
              role={row.original}
              onEdit={onEdit}
              onAssignPermissions={onAssignPermissions}
              onAssignDataScope={onAssignDataScope}
              onDelete={onDelete}
            />
          ),
        }),
      ]),
    [onEdit, onAssignPermissions, onAssignDataScope, onDelete]
  );

  const table = useTable({
    features,
    columns,
    data: roles ?? EMPTY_ROLES,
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
          <TableEmptyRow colSpan={6} title="没有找到匹配的角色" />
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
