"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { Suspense, useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import {
  parseAsBoolean,
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";

import { listSessions } from "@/api/sessions";
import type { SessionItem } from "@/api/sessions";
import { ApiError } from "@/lib/client";
import { DataPagination } from "@/components/common/data-pagination";
import { FilterBar } from "@/components/common/filter-bar";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { SessionActionDialog } from "@/components/custom/sessions/session-action-dialog";
import { SessionActions } from "@/components/custom/sessions/session-actions";
import { Badge } from "@/components/ui/badge";
import { SearchInput } from "@/components/common/search-input";
import { Card, CardContent } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime, formatRelativeTime } from "@/lib/format";
import { getSessionId } from "@/lib/jwt";
import { useAuthStore } from "@/lib/stores";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, SessionItem>();
const EMPTY_SESSIONS: SessionItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["userAgent", "createdAt", "expiresAt"]);

const sessionSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  username: parseAsString.withDefault(""),
  ip: parseAsString.withDefault(""),
  userAgent: parseAsString.withDefault(""),
  includeExpired: parseAsBoolean.withDefault(false),
};

export default function OnlinePage() {
  return (
    <Suspense fallback={<OnlinePageSkeleton />}>
      <OnlinePageContent />
    </Suspense>
  );
}

function OnlinePageContent() {
  const [filters, setFilters] = useQueryStates(sessionSearchParams, {
    history: "replace",
  });
  const [target, setTarget] = useState<SessionItem | null>(null);
  const [mode, setMode] = useState<"session" | "account" | null>(null);
  const token = useAuthStore((state) => state.token);
  const currentAccountId = useAuthStore((state) => state.account?.id);
  const currentSessionId = useMemo(() => getSessionId(token), [token]);

  const sessionsQuery = useQuery({
    queryKey: ["sessions", filters],
    queryFn: () =>
      listSessions({
        page: filters.page,
        size: filters.size,
        username: filters.username || undefined,
        ip: filters.ip || undefined,
        userAgent: filters.userAgent || undefined,
        includeExpired: filters.includeExpired,
      }),
    placeholderData: keepPreviousData,
  });

  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("username", {
          header: "账号",
          cell: ({ row }) => (
            <div>
              <div className="flex items-center gap-2">
                <p className="font-medium">{row.original.username}</p>
                {row.original.sessionId === currentSessionId ? (
                  <Badge variant="secondary" className="text-[10px]">
                    当前会话
                  </Badge>
                ) : null}
              </div>
              <p className="text-muted-foreground text-xs">
                {row.original.nickname || "-"} · #{row.original.accountId}
              </p>
            </div>
          ),
        }),
        helper.accessor("ip", {
          header: "IP",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground font-mono text-xs">{getValue() || "-"}</span>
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
        helper.accessor("lastSeenAt", {
          header: "最近活跃",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{formatRelativeTime(getValue())}</span>
          ),
        }),
        helper.accessor("createdAt", {
          header: "登录时间",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{formatDateTime(getValue())}</span>
          ),
        }),
        helper.accessor("expiresAt", {
          header: "过期时间",
          cell: ({ getValue }) => (
            <span className="text-muted-foreground text-xs">{formatDateTime(getValue())}</span>
          ),
        }),
        helper.display({
          id: "actions",
          header: "操作",
          cell: ({ row }) => (
            <SessionActions
              session={row.original}
              isCurrentSession={row.original.sessionId === currentSessionId}
              isCurrentAccount={row.original.accountId === currentAccountId}
              onRevoke={(session) => {
                setTarget(session);
                setMode("session");
              }}
              onRevokeAccount={(session) => {
                setTarget(session);
                setMode("account");
              }}
            />
          ),
        }),
      ]),
    [currentSessionId, currentAccountId]
  );

  const table = useTable({
    features,
    columns,
    data: sessionsQuery.data?.list ?? EMPTY_SESSIONS,
  });

  const errorMessage =
    sessionsQuery.error instanceof ApiError
      ? sessionsQuery.error.message
      : "在线会话加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="账号在线会话" refreshing={sessionsQuery.isFetching} onRefresh={() => void sessionsQuery.refetch()} />
      )}
      filters={(
      <FilterBar
        onReset={() =>
          setFilters({ page: 1, username: "", ip: "", userAgent: "" })
        }
      >
        <form
          className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center"
          onSubmit={(event) => {
            event.preventDefault();
            const data = new FormData(event.currentTarget);
            setFilters({
              page: 1,
              username: String(data.get("username") ?? "").trim(),
              ip: String(data.get("ip") ?? "").trim(),
              userAgent: String(data.get("userAgent") ?? "").trim(),
            });
          }}
        >
          <SearchInput
            key={`username-${filters.username}`}
            name="username"
            defaultValue={filters.username}
            placeholder="账号"
            aria-label="账号"
            containerClassName="sm:w-[180px]"
            enterKeyHint="search"
          />
          <SearchInput
            key={`ip-${filters.ip}`}
            name="ip"
            defaultValue={filters.ip}
            placeholder="IP 地址"
            aria-label="IP 地址"
            containerClassName="sm:w-[160px]"
            enterKeyHint="search"
          />
          <SearchInput
            key={`ua-${filters.userAgent}`}
            name="userAgent"
            defaultValue={filters.userAgent}
            placeholder="客户端"
            aria-label="客户端"
            containerClassName="sm:w-[180px]"
            enterKeyHint="search"
          />
        </form>
        <div className="flex items-center gap-2">
          <Checkbox
            id="include-expired"
            checked={filters.includeExpired}
            onCheckedChange={(checked) =>
              setFilters({ page: 1, includeExpired: checked === true })
            }
          />
          <Label
            htmlFor="include-expired"
            className="text-muted-foreground cursor-pointer text-xs font-normal"
          >
            包含已过期会话
          </Label>
        </div>
      </FilterBar>
      )}
    >

      <Card>
        <CardContent className="pt-6">
          <div className="rounded-xl border">
            <Table>
              <TableHeader>
                {table.getHeaderGroups().map((group) => (
                  <TableRow key={group.id}>
                    {group.headers.map((header) => (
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
                {sessionsQuery.isPending ? (
                  <TableLoadingRows colSpan={7} rows={6} />
                ) : sessionsQuery.isError && !sessionsQuery.data ? (
                  <TableErrorRow
                    colSpan={7}
                    message={errorMessage}
                    onRetry={() => void sessionsQuery.refetch()}
                  />
                ) : table.getRowModel().rows.length === 0 ? (
                  <TableEmptyRow colSpan={7} title="暂无在线会话" />
                ) : (
                  table.getRowModel().rows.map((row) => (
                    <TableRow key={row.id}>
                      {row.getAllCells().map((cell) => (
                        <TableCell key={cell.id}>
                          {flexRender(cell.column.columnDef.cell, cell.getContext())}
                        </TableCell>
                      ))}
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>

          <div className="mt-4">
            <DataPagination
              page={filters.page}
              size={filters.size}
              total={sessionsQuery.data?.total ?? 0}
              isFetching={sessionsQuery.isFetching}
              onPageChange={(page) => setFilters({ page })}
              onSizeChange={(size) => setFilters({ page: 1, size })}
            />
          </div>
        </CardContent>
      </Card>

      <SessionActionDialog
        open={Boolean(target)}
        onOpenChange={(open) => {
          if (!open) {
            setTarget(null);
            setMode(null);
          }
        }}
        session={target}
        mode={mode}
      />
    </ListPage>
  );
}

function OnlinePageSkeleton() {
  return (
    <div className="space-y-5">
      <div className="space-y-2">
        <Skeleton className="h-8 w-32" />
        <Skeleton className="h-4 w-80" />
      </div>
      <Skeleton className="h-20 rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
