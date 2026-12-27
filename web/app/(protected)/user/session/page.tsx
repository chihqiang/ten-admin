"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { Suspense, useMemo, useState } from "react";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { LogOut, UserX } from "lucide-react";
import {
  parseAsBoolean,
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";
import { toast } from "sonner";

import { ApiError } from "@/lib/client";
import {
  listUserSessions,
  revokeUserSession,
  revokeUserSessions,
} from "@/api/user-sessions";
import type { UserSessionItem, UserSessionListParams } from "@/api/user-sessions";
import { DataPagination } from "@/components/common/data-pagination";
import { FilterBar } from "@/components/common/filter-bar";
import { PermissionButton } from "@/components/common/permission-button";
import { SearchInput } from "@/components/common/search-input";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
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
import { formatDateTime } from "@/lib/format";

const sessionSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  username: parseAsString.withDefault(""),
  ip: parseAsString.withDefault(""),
  userAgent: parseAsString.withDefault(""),
  includeExpired: parseAsBoolean.withDefault(false),
};

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, UserSessionItem>();
const EMPTY_SESSIONS: UserSessionItem[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["sessionId", "userAgent", "expiresAt"]);

export default function UserSessionPage() {
  return (
    <Suspense fallback={<UserSessionPageSkeleton />}>
      <UserSessionContent />
    </Suspense>
  );
}

function UserSessionContent() {
  const [filters, setFilters] = useQueryStates(sessionSearchParams, {
    history: "replace",
  });
  const queryClient = useQueryClient();
  const [pendingSession, setPendingSession] = useState<string | null>(null);

  const params: UserSessionListParams = {
    page: filters.page,
    size: filters.size,
    username: filters.username || undefined,
    ip: filters.ip || undefined,
    userAgent: filters.userAgent || undefined,
    includeExpired: filters.includeExpired,
  };

  const sessionsQuery = useQuery({
    queryKey: ["user-sessions", params],
    queryFn: () => listUserSessions(params),
    placeholderData: keepPreviousData,
  });

  const revokeMutation = useMutation({
    mutationFn: (sessionId: string) => revokeUserSession(sessionId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["user-sessions"] });
      toast.success("会话已下线");
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "下线会话失败，请稍后重试";
      toast.error("操作失败", { description: message });
    },
  });

  const revokeUserMutation = useMutation({
    mutationFn: (userId: number) => revokeUserSessions(userId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["user-sessions"] });
      toast.success("该用户的全部会话已下线");
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "下线用户会话失败，请稍后重试";
      toast.error("操作失败", { description: message });
    },
  });

  const columns = useMemo(
    () =>
      helper.columns([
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
        helper.accessor("sessionId", {
          header: "会话 ID",
          cell: ({ getValue }) => (
            <span
              className="text-muted-foreground block max-w-40 truncate font-mono text-xs"
              title={getValue()}
            >
              {getValue()}
            </span>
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
            <span
              className="text-muted-foreground block max-w-72 truncate text-xs"
              title={getValue()}
            >
              {getValue() || "-"}
            </span>
          ),
        }),
        helper.accessor("lastSeenAt", {
          header: "最后活跃",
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
            <div className="flex justify-end gap-1">
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-muted-foreground hover:bg-primary/10 hover:text-primary size-8 rounded-lg"
                permission={"system:user-session:delete"}
                aria-label="强制下线当前会话"
                disabled={pendingSession === row.original.sessionId}
                onClick={() => {
                  setPendingSession(row.original.sessionId);
                  revokeMutation.mutate(row.original.sessionId, {
                    onSettled: () => setPendingSession(null),
                  });
                }}
              >
                <LogOut className="size-4" />
              </PermissionButton>
              <PermissionButton
                type="button"
                variant="ghost"
                size="icon"
                className="text-destructive/80 hover:bg-destructive/10 hover:text-destructive size-8 rounded-lg"
                permission={"system:user-session:delete"}
                aria-label="下线该用户全部会话"
                onClick={() => revokeUserMutation.mutate(row.original.userId)}
              >
                <UserX className="size-4" />
              </PermissionButton>
            </div>
          ),
        }),
      ]),
    [pendingSession, revokeMutation, revokeUserMutation]
  );

  const table = useTable({
    features,
    columns,
    data: sessionsQuery.data?.list ?? EMPTY_SESSIONS,
  });

  const errorMessage =
    sessionsQuery.error instanceof ApiError
      ? sessionsQuery.error.message
      : "用户会话加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="用户在线会话" refreshing={sessionsQuery.isFetching} onRefresh={() => void sessionsQuery.refetch()} />
      )}
      filters={(
      <FilterBar
        onReset={() =>
          setFilters({
            page: 1,
            username: "",
            ip: "",
            userAgent: "",
            includeExpired: false,
          })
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
            placeholder="用户账号"
            aria-label="用户账号"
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
            id="include-expired-user-sessions"
            checked={filters.includeExpired}
            onCheckedChange={(checked) =>
              setFilters({ page: 1, includeExpired: checked === true })
            }
          />
          <Label
            htmlFor="include-expired-user-sessions"
            className="text-muted-foreground cursor-pointer text-xs font-normal"
          >
            包含已过期会话
          </Label>
        </div>
      </FilterBar>
      )}
    >

      <Card>
        <CardContent className="space-y-4">
          <div className="rounded-xl border">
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
                          : flexRender(
                              header.column.columnDef.header,
                              header.getContext()
                            )}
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
                  <TableEmptyRow colSpan={7} title="暂无用户会话" />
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
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={sessionsQuery.data?.total ?? 0}
            isFetching={sessionsQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>
    </ListPage>
  );
}

function UserSessionPageSkeleton() {
  return (
    <div className="space-y-5">
      <Skeleton className="h-[72px] rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
