"use client";

import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { ApiError } from "@/lib/client";
import { listUserAssetLogs } from "@/api/users";
import type { UserAssetLogItem, UserAssetType, UserItem } from "@/api/users";
import { DataPagination } from "@/components/common/data-pagination";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime, formatMoney, formatNumber } from "@/lib/format";

interface UserAssetLogsDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: UserItem | null;
}

const ASSET_TYPES: Array<{ value: 0 | UserAssetType; label: string }> = [
  { value: 0, label: "全部" },
  { value: 1, label: "积分" },
  { value: 2, label: "余额" },
];

export function UserAssetLogsDialog({ open, onOpenChange, user }: UserAssetLogsDialogProps) {
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(20);
  const [assetType, setAssetType] = useState<0 | UserAssetType>(0);

  const logsQuery = useQuery({
    queryKey: ["user-asset-logs", user?.id, page, size, assetType],
    queryFn: () =>
      listUserAssetLogs(user!.id, {
        page,
        size,
        assetType: assetType === 0 ? undefined : assetType,
      }),
    enabled: open && Boolean(user),
    placeholderData: keepPreviousData,
  });

  const errorMessage =
    logsQuery.error instanceof ApiError
      ? logsQuery.error.message
      : "资产流水加载失败，请稍后重试。";

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-4xl">
        <DialogHeader>
          <DialogTitle>资产流水 · {user?.username ?? ""}</DialogTitle>
        </DialogHeader>

        <div className="flex items-center gap-1.5">
          {ASSET_TYPES.map((item) => (
            <Button
              key={item.value || "all"}
              type="button"
              size="sm"
              variant={assetType === item.value ? "secondary" : "ghost"}
              onClick={() => {
                setAssetType(item.value);
                setPage(1);
              }}
            >
              {item.label}
            </Button>
          ))}
        </div>

        <div className="rounded-lg border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>类型</TableHead>
                <TableHead>变动</TableHead>
                <TableHead>变动前</TableHead>
                <TableHead>变动后</TableHead>
                <TableHead>原因</TableHead>
                <TableHead>关联业务</TableHead>
                <TableHead>操作人</TableHead>
                <TableHead>时间</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {logsQuery.isPending ? (
                <TableLoadingRows colSpan={8} rows={5} />
              ) : logsQuery.isError ? (
                <TableErrorRow
                  colSpan={8}
                  message={errorMessage}
                  onRetry={() => void logsQuery.refetch()}
                />
              ) : (logsQuery.data?.list ?? []).length === 0 ? (
                <TableEmptyRow colSpan={8} title="暂无资产流水" />
              ) : (
                (logsQuery.data?.list ?? []).map((log) => (
                  <AssetLogRow key={log.id} log={log} />
                ))
              )}
            </TableBody>
          </Table>
        </div>

        <DataPagination
          page={page}
          size={size}
          total={logsQuery.data?.total ?? 0}
          isFetching={logsQuery.isFetching}
          onPageChange={setPage}
          onSizeChange={(nextSize) => {
            setSize(nextSize);
            setPage(1);
          }}
        />
      </DialogContent>
    </Dialog>
  );
}

function operatorLabel(log: UserAssetLogItem) {
  if (log.operatorType === 2) return `管理员 #${log.operatorId}`;
  if (log.operatorType === 3) return `用户 #${log.operatorId}`;
  if (log.operatorType === 1) return "系统";
  return log.operatorId ? `#${log.operatorId}` : "系统";
}

function AssetLogRow({ log }: { log: UserAssetLogItem }) {
  const isPoints = log.assetType === 1;
  const positive = log.changeAmount >= 0;
  const formatValue = (value: number) =>
    isPoints ? formatNumber(value) : formatMoney(value);
  return (
    <TableRow>
      <TableCell>
        <Badge variant={isPoints ? "secondary" : "outline"}>
          {isPoints ? "积分" : "余额"}
        </Badge>
      </TableCell>
      <TableCell
        className={
          positive
            ? "font-mono text-xs text-emerald-600"
            : "font-mono text-xs text-destructive"
        }
      >
        {positive ? "+" : ""}
        {formatValue(log.changeAmount)}
      </TableCell>
      <TableCell className="text-muted-foreground font-mono text-xs">
        {formatValue(log.beforeAmount)}
      </TableCell>
      <TableCell className="font-mono text-xs">{formatValue(log.afterAmount)}</TableCell>
      <TableCell className="text-muted-foreground max-w-48 truncate text-xs">
        {log.reason || "-"}
      </TableCell>
      <TableCell className="text-muted-foreground text-xs">
        {log.bizType ? `${log.bizType}${log.bizId ? ` / ${log.bizId}` : ""}` : "-"}
      </TableCell>
      <TableCell className="text-muted-foreground text-xs">
        {operatorLabel(log)}
      </TableCell>
      <TableCell className="text-muted-foreground text-xs">
        {formatDateTime(log.createdAt)}
      </TableCell>
    </TableRow>
  );
}
