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

import { listLogins } from "@/api/audit";
import type { LoginListParams, LoginLog } from "@/api/audit";
import { ApiError } from "@/lib/client";
import { LoginLogDetailDialog } from "@/components/custom/security/log-detail-dialog";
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
import { formatDateTime } from "@/lib/format";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, LoginLog>();
const EMPTY_LOGS: LoginLog[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["ip", "reason", "userAgent"]);

const reasonLabels: Record<string, string> = {
  invalid_credentials: "账号或密码错误",
  locked: "账号已锁定",
  rate_limited: "登录过于频繁",
  disabled: "账号已禁用",
};

const loginSearchParams = {
  loginPage: parseAsInteger.withDefault(1),
  loginSize: parseAsInteger.withDefault(20),
  loginUsername: parseAsString.withDefault(""),
  loginIp: parseAsString.withDefault(""),
  loginSuccess: parseAsString.withDefault(""),
  loginStartDate: parseAsString.withDefault(""),
  loginEndDate: parseAsString.withDefault(""),
};

export function LoginLogTable() {
  const [filters, setFilters] = useQueryStates(loginSearchParams, {
    history: "replace",
  });
  const [detailLog, setDetailLog] = useState<LoginLog | null>(null);

  const params: LoginListParams = {
    page: filters.loginPage,
    size: filters.loginSize,
    username: filters.loginUsername || undefined,
    ip: filters.loginIp || undefined,
    success:
      filters.loginSuccess === "true"
        ? true
        : filters.loginSuccess === "false"
          ? false
          : undefined,
    startTime: filters.loginStartDate || undefined,
    endTime: filters.loginEndDate || undefined,
  };

  const logsQuery = useQuery({
    queryKey: ["audit", "logins", params],
    queryFn: () => listLogins(params),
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
        helper.accessor("success", {
          header: "结果",
          cell: ({ getValue }) => (
            <Badge variant={getValue() ? "secondary" : "destructive"}>
              {getValue() ? "成功" : "失败"}
            </Badge>
          ),
        }),
        helper.accessor("ip", {
          header: "IP",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground font-mono text-xs">{getValue() || "-"}</span>
          ),
        }),
        helper.accessor("reason", {
          header: "原因",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">
              {getValue() ? (reasonLabels[getValue()] ?? getValue()) : "正常登录"}
            </span>
          ),
        }),
        helper.accessor("userAgent", {
          header: "客户端",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground block max-w-80 truncate text-xs" title={getValue()}>
              {getValue() || "-"}
            </span>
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
              aria-label="查看登录日志详情"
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
      : "登录日志加载失败，请稍后重试。";

  return (
    <ListPage header={<PageHeader title="登录日志" />} filters={(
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
                loginPage: 1,
                loginUsername: String(data.get("username") ?? "").trim(),
                loginIp: String(data.get("ip") ?? "").trim(),
                loginStartDate: startDate,
                loginEndDate: endDate,
              });
            }}
          >
            <FilterBar
              onReset={() =>
                setFilters({
                  loginPage: 1,
                  loginUsername: "",
                  loginIp: "",
                  loginSuccess: "",
                  loginStartDate: "",
                  loginEndDate: "",
                })
              }
            >
            <SearchInput
              key={`username-${filters.loginUsername}`}
              name="username"
              defaultValue={filters.loginUsername}
              placeholder="账号"
              aria-label="账号"
              containerClassName="w-full sm:w-[180px]"
              enterKeyHint="search"
            />
            <SearchInput
              key={`ip-${filters.loginIp}`}
              name="ip"
              defaultValue={filters.loginIp}
              placeholder="IP 地址"
              aria-label="IP 地址"
              containerClassName="w-full sm:w-[180px]"
              enterKeyHint="search"
            />
            <Input
              key={`start-${filters.loginStartDate}`}
              name="startDate"
              type="date"
              defaultValue={filters.loginStartDate}
              aria-label="开始日期"
              className="w-full sm:w-[150px]"
            />
            <Input
              key={`end-${filters.loginEndDate}`}
              name="endDate"
              type="date"
              defaultValue={filters.loginEndDate}
              aria-label="结束日期"
              className="w-full sm:w-[150px]"
            />
            <Select
              value={filters.loginSuccess || "all"}
              onValueChange={(value) =>
                setFilters({ loginPage: 1, loginSuccess: value === "all" ? "" : value })
              }
            >
              <SelectTrigger className="w-full sm:w-[140px]">
                <SelectValue placeholder="结果" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">全部结果</SelectItem>
                <SelectItem value="true">成功</SelectItem>
                <SelectItem value="false">失败</SelectItem>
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
              <TableLoadingRows colSpan={8} rows={6} />
            ) : logsQuery.isError ? (
              <TableErrorRow
                colSpan={8}
                message={errorMessage}
                onRetry={() => void logsQuery.refetch()}
              />
            ) : table.getRowModel().rows.length === 0 ? (
              <TableEmptyRow colSpan={8} title="暂无登录日志" />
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

      <LoginLogDetailDialog
        open={Boolean(detailLog)}
        onOpenChange={(open) => {
          if (!open) setDetailLog(null);
        }}
        log={detailLog}
      />

      <DataPagination
        page={filters.loginPage}
        size={filters.loginSize}
        total={logsQuery.data?.total ?? 0}
        isFetching={logsQuery.isFetching}
        onPageChange={(loginPage) => setFilters({ loginPage })}
        onSizeChange={(loginSize) => setFilters({ loginPage: 1, loginSize })}
      />
    </ListPage>
  );
}
