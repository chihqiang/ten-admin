"use client";

import { useMemo } from "react";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import type { AccountItem } from "@/api/accounts";
import { AccountStatus } from "@/api/auth";
import { AccountActions } from "@/components/custom/accounts/account-actions";
import { Badge } from "@/components/ui/badge";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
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
const helper = createColumnHelper<typeof features, AccountItem>();
const EMPTY_ACCOUNTS: AccountItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["dept", "roles", "mustChangePassword", "createdAt"]);

interface AccountTableProps {
  accounts: AccountItem[] | undefined;
  deptNameById: Map<number, string>;
  currentAccountId?: number;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onView: (account: AccountItem) => void;
  onEdit: (account: AccountItem) => void;
  onAssignRoles: (account: AccountItem) => void;
  onResetPassword: (account: AccountItem) => void;
  onResetPasskey: (account: AccountItem) => void;
  onToggleStatus: (account: AccountItem, nextStatus: number) => void;
  onDelete: (account: AccountItem) => void;
}

export function AccountTable({
  accounts,
  deptNameById,
  currentAccountId,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onView,
  onEdit,
  onAssignRoles,
  onResetPassword,
  onResetPasskey,
  onToggleStatus,
  onDelete,
}: AccountTableProps) {
  const columns = useMemo(
    () =>
      helper.columns([
      helper.accessor("username", {
        header: "账号",
        cell: ({ row }) => (
          <div className="min-w-0">
            <p className="font-medium">{row.original.username}</p>
            <p className="text-muted-foreground mt-0.5 text-xs">
              {row.original.nickname || "-"}
            </p>
          </div>
        ),
      }),
      helper.accessor((row) => row.deptId, {
        id: "dept",
        header: "部门",
        cell: ({ row }) => (
          <span className="text-muted-foreground">
            {deptNameById.get(row.original.deptId) ?? "-"}
          </span>
        ),
      }),
      helper.accessor((row) => row.roles, {
        id: "roles",
        header: "角色",
        cell: ({ row }) => {
          const roles = row.original.roles ?? [];
          if (roles.length === 0) return <span className="text-muted-foreground">-</span>;
          return (
            <div className="flex max-w-64 flex-wrap gap-1">
              {roles.slice(0, 2).map((role) => (
                <Badge key={role.id} variant="outline" className="font-normal">
                  {role.name || role.code}
                </Badge>
              ))}
              {roles.length > 2 ? (
                <Badge variant="secondary" className="font-normal">
                  +{roles.length - 2}
                </Badge>
              ) : null}
            </div>
          );
        },
      }),
      helper.accessor("status", {
        header: "状态",
        cell: ({ getValue }) => {
          const status = getValue();
          return (
            <Badge variant={status === AccountStatus.Enabled ? "secondary" : "destructive"}>
              {status === AccountStatus.Enabled ? "启用" : "禁用"}
            </Badge>
          );
        },
      }),
      helper.accessor("mustChangePassword", {
        header: "首次改密",
        cell: ({ getValue }) =>
          getValue() ? (
            <Badge variant="destructive" className="font-normal">
              需改密
            </Badge>
          ) : (
            <span className="text-muted-foreground">否</span>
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
          <AccountActions
            account={row.original}
            currentAccountId={currentAccountId}
            onView={onView}
            onEdit={onEdit}
            onAssignRoles={onAssignRoles}
            onResetPassword={onResetPassword}
            onResetPasskey={onResetPasskey}
            onToggleStatus={onToggleStatus}
            onDelete={onDelete}
          />
        ),
      }),
      ]),
    [
      deptNameById,
      currentAccountId,
      onView,
      onEdit,
      onAssignRoles,
      onResetPassword,
      onResetPasskey,
      onToggleStatus,
      onDelete,
    ]
  );

  const table = useTable({
    features,
    columns,
    data: accounts ?? EMPTY_ACCOUNTS,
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
          <TableLoadingRows colSpan={7} rows={6} />
        ) : isError ? (
          <TableErrorRow colSpan={7} message={errorMessage} onRetry={onRetry} />
        ) : table.getRowModel().rows.length === 0 ? (
          <TableEmptyRow colSpan={7} title="没有找到匹配的账号" />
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
