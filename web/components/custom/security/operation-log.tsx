"use client";

import { useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { Eye } from "lucide-react";
import { toast } from "sonner";
import {
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";

import { listOperations } from "@/api/audit";
import type { OperationLog, OperationListParams } from "@/api/audit";
import { ApiError } from "@/lib/client";
import { OperationLogDetailDialog } from "@/components/custom/security/log-detail-dialog";
import { DataPagination } from "@/components/common/data-pagination";
import { FilterBar } from "@/components/common/filter-bar";
import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { SearchInput } from "@/components/common/search-input";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime, formatDuration } from "@/lib/format";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, OperationLog>();
const EMPTY_LOGS: OperationLog[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["target", "ip", "durationMs"]);

const operationSearchParams = {
  opPage: parseAsInteger.withDefault(1),
  opSize: parseAsInteger.withDefault(20),
  opUsername: parseAsString.withDefault(""),
  opAction: parseAsString.withDefault(""),
  opTargetType: parseAsString.withDefault(""),
  opStatus: parseAsString.withDefault(""),
  opStartDate: parseAsString.withDefault(""),
  opEndDate: parseAsString.withDefault(""),
};

export function OperationLogTable() {
  const [filters, setFilters] = useQueryStates(operationSearchParams, {
    history: "replace",
  });
  const [detailLog, setDetailLog] = useState<OperationLog | null>(null);

  const params: OperationListParams = {
    page: filters.opPage,
    size: filters.opSize,
    username: filters.opUsername || undefined,
    action: filters.opAction || undefined,
    targetType: filters.opTargetType || undefined,
    status: filters.opStatus ? Number(filters.opStatus) : undefined,
    startTime: filters.opStartDate || undefined,
    endTime: filters.opEndDate || undefined,
  };

  const logsQuery = useQuery({
    queryKey: ["audit", "operations", params],
    queryFn: () => listOperations(params),
    placeholderData: keepPreviousData,
  });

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
          header: "账号",
          cell: ({ row }) => (
            <div>
              <p className="font-medium">{row.original.username || "-"}</p>
              <p className="text-muted-foreground font-mono text-[10px]">#{row.original.accountId}</p>
            </div>
          ),
        }),
        helper.accessor("action", {
          header: "操作",
          cell: ({ row }) => (
            <div className="max-w-80">
              <div className="flex items-center gap-1.5">
                <Badge variant="outline" className="font-mono text-[10px]">
                  {row.original.method}
                </Badge>
                <span className="truncate text-sm">{row.original.action}</span>
              </div>
            </div>
          ),
        }),
        helper.accessor((row) => row.targetType, {
          id: "target",
          header: "目标",
          cell: ({ row }) => (
            <span className="text-muted-foreground text-xs">
              {row.original.targetType || "-"}
              {row.original.targetId ? ` #${row.original.targetId}` : ""}
            </span>
          ),
        }),
        helper.accessor("status", {
          header: "状态",
          cell: ({ getValue }) => {
            const status = getValue();
            return (
              <Badge variant={status >= 200 && status < 300 ? "secondary" : "destructive"}>
                {status}
              </Badge>
            );
          },
        }),
        helper.accessor("ip", {
          header: "IP",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground font-mono text-xs">{getValue() || "-"}</span>
          ),
        }),
        helper.accessor("durationMs", {
          header: "耗时",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{formatDuration(getValue())}</span>
          ),
        }),
        helper.accessor("createdAt", {
          header: "时间",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{formatDateTime(getValue())}</span>
          ),
        }),
        helper.display({
          id: "detail",
          header: "详情",
          cell: ({ row }) => (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="size-8"
              aria-label="查看操作日志详情"
              onClick={() => setDetailLog(row.original)}
            >
              <Eye className="size-4" />
            </Button>
          ),
        }),
      ]),
    []
  );

  const table = useTable({
    features,
    columns,
    data: logsQuery.data?.list ?? EMPTY_LOGS,
  });

  const errorMessage =
    logsQuery.error instanceof ApiError
      ? logsQuery.error.message
      : "操作日志加载失败，请稍后重试。";

  return (
    <ListPage header={<PageHeader title="操作日志" />} filters={(
      <form
            onSubmit={(event) => {
              event.preventDefault();
              const data = new FormData(event.currentTarget);
              const startDate = String(data.get("startDate") ?? "");
              const endDate = String(data.get("endDate") ?? "");
              if (startDate && endDate && startDate > endDate) {
                toast.error("时间范围不正确", { description: "开始日期不能晚于结束日期。" });
                return;
              }
              setFilters({
                opPage: 1,
                opUsername: String(data.get("username") ?? "").trim(),
                opAction: String(data.get("action") ?? "").trim(),
                opTargetType: String(data.get("targetType") ?? "").trim(),
                opStartDate: startDate,
                opEndDate: endDate,
              });
            }}
          >
            <FilterBar
              onReset={() =>
                setFilters({
                  opPage: 1,
                  opUsername: "",
                  opAction: "",
                  opTargetType: "",
                  opStatus: "",
                  opStartDate: "",
                  opEndDate: "",
                })
              }
            >
            <SearchInput
              key={`username-${filters.opUsername}`}
              name="username"
              defaultValue={filters.opUsername}
              placeholder="账号"
              aria-label="账号"
              containerClassName="w-full sm:w-[180px]"
              enterKeyHint="search"
            />
            <SearchInput
              key={`action-${filters.opAction}`}
              name="action"
              defaultValue={filters.opAction}
              placeholder="操作关键字"
              aria-label="操作关键字"
              containerClassName="w-full sm:w-[180px]"
              enterKeyHint="search"
            />
            <SearchInput
              key={`target-${filters.opTargetType}`}
              name="targetType"
              defaultValue={filters.opTargetType}
              placeholder="目标类型"
              aria-label="目标类型"
              containerClassName="w-full sm:w-[150px]"
              enterKeyHint="search"
            />
            <Input
              key={`start-${filters.opStartDate}`}
              name="startDate"
              type="date"
              defaultValue={filters.opStartDate}
              aria-label="开始日期"
              className="w-full sm:w-[150px]"
            />
            <Input
              key={`end-${filters.opEndDate}`}
              name="endDate"
              type="date"
              defaultValue={filters.opEndDate}
              aria-label="结束日期"
              className="w-full sm:w-[150px]"
            />
            <Select
              value={filters.opStatus || "all"}
              onValueChange={(value) =>
                setFilters({ opPage: 1, opStatus: value === "all" ? "" : value })
              }
            >
              <SelectTrigger className="w-full sm:w-[140px]">
                <SelectValue placeholder="状态" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部状态</SelectItem>
                <SelectItem value="200">200</SelectItem>
                <SelectItem value="400">400</SelectItem>
                <SelectItem value="401">401</SelectItem>
                <SelectItem value="403">403</SelectItem>
                <SelectItem value="404">404</SelectItem>
                <SelectItem value="409">409</SelectItem>
                <SelectItem value="500">500</SelectItem>
              </SelectContent>
            </Select>
            </FilterBar>
          </form>
      )}
    >

      <div className="rounded-xl border">
        <Table>
          <TableHeader>
            {table.getHeaderGroups().map((group) => (
              <TableRow key={group.id}>
                {group.headers.map((header) => (
                  <TableHead
                    key={header.id}
                    className={
                      MOBILE_HIDDEN_COLUMNS.has(header.column.id)
                        ? "hidden md:table-cell"
                        : undefined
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
            {logsQuery.isPending ? (
              <TableLoadingRows colSpan={9} rows={6} />
            ) : logsQuery.isError ? (
              <TableErrorRow
                colSpan={9}
                message={errorMessage}
                onRetry={() => void logsQuery.refetch()}
              />
            ) : table.getRowModel().rows.length === 0 ? (
              <TableEmptyRow colSpan={9} title="暂无操作日志" />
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
      </div>

      <OperationLogDetailDialog
        open={Boolean(detailLog)}
        onOpenChange={(open) => {
          if (!open) setDetailLog(null);
        }}
        log={detailLog}
      />

      <DataPagination
        page={filters.opPage}
        size={filters.opSize}
        total={logsQuery.data?.total ?? 0}
        isFetching={logsQuery.isFetching}
        onPageChange={(opPage) => setFilters({ opPage })}
        onSizeChange={(opSize) => setFilters({ opPage: 1, opSize })}
      />
    </ListPage>
  );
}
