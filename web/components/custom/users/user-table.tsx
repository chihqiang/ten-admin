"use client";

import { useMemo } from "react";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { Eye, KeyRound, Pencil, Power, Trash2, Wallet } from "lucide-react";

import type { UserItem } from "@/api/users";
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
import { formatDateTime, formatMoney, formatNumber } from "@/lib/format";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, UserItem>();
const EMPTY_USERS: UserItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["phone", "email", "lastLoginAt", "createdAt"]);

interface UserTableProps {
  users: UserItem[] | undefined;
  groupNameById: Map<number, string>;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onViewAssets: (user: UserItem) => void;
  onAdjustAsset: (user: UserItem) => void;
  onEdit: (user: UserItem) => void;
  onResetPassword: (user: UserItem) => void;
  onToggleStatus: (user: UserItem, nextStatus: number) => void;
  onDelete: (user: UserItem) => void;
}

export function UserTable({
  users,
  groupNameById,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onViewAssets,
  onAdjustAsset,
  onEdit,
  onResetPassword,
  onToggleStatus,
  onDelete,
}: UserTableProps) {
  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("id", {
          header: "ID",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground font-mono text-xs">{getValue()}</span>
          ),
        }),
        helper.accessor("username", {
          header: "用户",
          cell: ({ row }) => (
            <div className="min-w-0">
              <p className="font-medium">{row.original.username}</p>
              <p className="text-muted-foreground mt-0.5 text-xs">
                {row.original.nickname || "-"}
              </p>
            </div>
          ),
        }),
        helper.accessor((row) => row.groupId, {
          id: "group",
          header: "用户组",
          cell: ({ row }) => (
            <span className="text-muted-foreground">
              {groupNameById.get(row.original.groupId) ?? "-"}
            </span>
          ),
        }),
        helper.accessor("points", {
          header: "积分",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">
              {formatNumber(getValue())}
            </span>
          ),
        }),
        helper.accessor("balance", {
          header: "余额",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">
              {formatMoney(getValue())}
            </span>
          ),
        }),
        helper.accessor("phone", {
          header: "手机",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{getValue() || "-"}</span>
          ),
        }),
        helper.accessor("email", {
          header: "邮箱",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{getValue() || "-"}</span>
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
        helper.accessor("lastLoginAt", {
          header: "最后登录",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">
              {getValue() ? formatDateTime(getValue()!) : "-"}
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
            <div className="flex justify-end gap-1">
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user:list"}
                aria-label="查看资产流水"
                onClick={() => onViewAssets(row.original)}
              >
                <Eye className="size-4" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user:asset-adjust"}
                aria-label="资产调账"
                onClick={() => onAdjustAsset(row.original)}
              >
                <Wallet className="size-4" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user:update"}
                aria-label="编辑用户"
                onClick={() => onEdit(row.original)}
              >
                <Pencil className="size-4" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user:update"}
                aria-label={row.original.status === 1 ? "禁用用户" : "启用用户"}
                onClick={() =>
                  onToggleStatus(row.original, row.original.status === 1 ? 0 : 1)
                }
              >
                <Power className="size-4" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user:reset-password"}
                aria-label="重置密码"
                onClick={() => onResetPassword(row.original)}
              >
                <KeyRound className="size-3.5" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-destructive/80 hover:bg-destructive/10 hover:text-destructive size-8 rounded-lg"
                permission={"system:user:delete"}
                aria-label="删除用户"
                onClick={() => onDelete(row.original)}
              >
                <Trash2 className="size-4" />
              </PermissionButton>
            </div>
          ),
        }),
      ]),
    [groupNameById, onViewAssets, onAdjustAsset, onEdit, onResetPassword, onToggleStatus, onDelete]
  );

  const table = useTable({ features, columns, data: users ?? EMPTY_USERS });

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
          <TableLoadingRows colSpan={11} rows={6} />
        ) : isError ? (
          <TableErrorRow colSpan={11} message={errorMessage} onRetry={onRetry} />
        ) : table.getRowModel().rows.length === 0 ? (
          <TableEmptyRow colSpan={11} title="没有找到匹配的用户" />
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
