"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { Suspense, useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { parseAsInteger, parseAsString, useQueryStates } from "nuqs";

import { ApiError } from "@/lib/client";
import { getUserGroupOptions, listUsers } from "@/api/users";
import type { UserItem, UserListParams } from "@/api/users";
import { DataPagination } from "@/components/common/data-pagination";
import { PermissionButton } from "@/components/common/permission-button";
import {
  DeleteUserDialog,
  ResetUserPasswordDialog,
  UserStatusDialog,
} from "@/components/custom/users/user-action-dialogs";
import { UserFilters } from "@/components/custom/users/user-filters";
import { UserFormDialog } from "@/components/custom/users/user-form-dialog";
import { UserAssetLogsDialog } from "@/components/custom/users/user-asset-logs-dialog";
import { UserAssetAdjustDialog } from "@/components/custom/users/user-asset-adjust-dialog";
import { UserTable } from "@/components/custom/users/user-table";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { PERMISSIONS } from "@/types/auth";

const userSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  status: parseAsString.withDefault(""),
  groupId: parseAsInteger.withDefault(0),
};

export default function UserListPage() {
  return (
    <Suspense fallback={<UserPageSkeleton />}>
      <UserListContent />
    </Suspense>
  );
}

function UserListContent() {
  const [filters, setFilters] = useQueryStates(userSearchParams, {
    history: "replace",
  });
  const [formOpen, setFormOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<UserItem | null>(null);
  const [resetTarget, setResetTarget] = useState<UserItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<UserItem | null>(null);
  const [statusTarget, setStatusTarget] = useState<{
    user: UserItem;
    nextStatus: number;
  } | null>(null);
  const [assetTarget, setAssetTarget] = useState<UserItem | null>(null);
  const [assetAdjustTarget, setAssetAdjustTarget] = useState<UserItem | null>(null);

  const groupQuery = useQuery({
    queryKey: ["user-groups", "options"],
    queryFn: getUserGroupOptions,
    staleTime: 5 * 60_000,
  });

  const params: UserListParams = {
    page: filters.page,
    size: filters.size,
    keyword: filters.keyword || undefined,
    status: filters.status ? Number(filters.status) : undefined,
    groupId: filters.groupId || undefined,
  };

  const usersQuery = useQuery({
    queryKey: ["users", params],
    queryFn: () => listUsers(params),
    placeholderData: keepPreviousData,
  });

  const groupNameById = useMemo(
    () => new Map((groupQuery.data ?? []).map((group) => [group.id, group.name])),
    [groupQuery.data]
  );

  const errorMessage =
    usersQuery.error instanceof ApiError
      ? usersQuery.error.message
      : "用户列表加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="用户管理" refreshing={usersQuery.isFetching} onRefresh={() => void usersQuery.refetch()}>
<PermissionButton
          type="button"
          size="sm"
          permission={PERMISSIONS.userCreate}
          onClick={() => {
            setEditingUser(null);
            setFormOpen(true);
          }}
        >
          <Plus className="size-4" />
新增用户
          </PermissionButton>
</PageHeader>
      )}
      filters={(
      <UserFilters
        keyword={filters.keyword}
        status={filters.status}
        groupId={filters.groupId}
        groupOptions={groupQuery.data ?? []}
        isFetching={usersQuery.isFetching}
        onSearch={(keyword) => setFilters({ page: 1, keyword })}
        onStatusChange={(status) =>
          setFilters({ page: 1, status: status === "all" ? "" : status })
        }
        onGroupChange={(groupId) => setFilters({ page: 1, groupId })}
        onReset={() =>
          setFilters({ page: 1, keyword: "", status: "", groupId: 0 })
        }
      />
      )}
    >

      <Card>
        <CardContent className="space-y-4">
          <UserTable
            users={usersQuery.data?.list}
            groupNameById={groupNameById}
            isPending={usersQuery.isPending}
            isError={usersQuery.isError && !usersQuery.data}
            errorMessage={errorMessage}
            onRetry={() => void usersQuery.refetch()}
            onEdit={(user) => {
              setEditingUser(user);
              setFormOpen(true);
            }}
            onViewAssets={setAssetTarget}
            onAdjustAsset={setAssetAdjustTarget}
            onResetPassword={setResetTarget}
            onToggleStatus={(user, nextStatus) => setStatusTarget({ user, nextStatus })}
            onDelete={setDeleteTarget}
          />
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={usersQuery.data?.total ?? 0}
            isFetching={usersQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      <UserFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        user={editingUser}
        groupOptions={groupQuery.data ?? []}
      />
      <ResetUserPasswordDialog
        open={Boolean(resetTarget)}
        onOpenChange={(open) => {
          if (!open) setResetTarget(null);
        }}
        user={resetTarget}
      />
      <UserStatusDialog
        open={Boolean(statusTarget)}
        onOpenChange={(open) => {
          if (!open) setStatusTarget(null);
        }}
        user={statusTarget?.user ?? null}
        nextStatus={statusTarget?.nextStatus ?? 1}
      />
      <UserAssetLogsDialog
        key={assetTarget?.id ?? "asset-logs"}
        open={Boolean(assetTarget)}
        onOpenChange={(open) => {
          if (!open) setAssetTarget(null);
        }}
        user={assetTarget}
      />
      <UserAssetAdjustDialog
        key={assetAdjustTarget?.id ?? "asset-adjust"}
        open={Boolean(assetAdjustTarget)}
        onOpenChange={(open) => {
          if (!open) setAssetAdjustTarget(null);
        }}
        user={assetAdjustTarget}
      />
      <DeleteUserDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        user={deleteTarget}
      />
    </ListPage>
  );
}

function UserPageSkeleton() {
  return (
    <div className="space-y-5">
      <Skeleton className="h-[72px] rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
