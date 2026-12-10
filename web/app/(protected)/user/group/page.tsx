"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { Suspense, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { parseAsInteger, parseAsString, useQueryStates } from "nuqs";

import { ApiError } from "@/lib/client";
import { listUserGroups } from "@/api/users";
import type { UserGroupItem, UserGroupListParams } from "@/api/users";
import { DataPagination } from "@/components/common/data-pagination";
import { PermissionButton } from "@/components/common/permission-button";
import { DeleteUserGroupDialog } from "@/components/custom/users/user-group-action-dialogs";
import { UserGroupFilters } from "@/components/custom/users/user-group-filters";
import { UserGroupFormDialog } from "@/components/custom/users/user-group-form-dialog";
import { UserGroupTable } from "@/components/custom/users/user-group-table";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { PERMISSIONS } from "@/types/auth";

const groupSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  status: parseAsString.withDefault(""),
};

export default function UserGroupPage() {
  return (
    <Suspense fallback={<UserGroupPageSkeleton />}>
      <UserGroupContent />
    </Suspense>
  );
}

function UserGroupContent() {
  const [filters, setFilters] = useQueryStates(groupSearchParams, {
    history: "replace",
  });
  const [formOpen, setFormOpen] = useState(false);
  const [editingGroup, setEditingGroup] = useState<UserGroupItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<UserGroupItem | null>(null);

  const params: UserGroupListParams = {
    page: filters.page,
    size: filters.size,
    keyword: filters.keyword || undefined,
    status: filters.status ? Number(filters.status) : undefined,
  };

  const groupsQuery = useQuery({
    queryKey: ["user-groups", params],
    queryFn: () => listUserGroups(params),
    placeholderData: keepPreviousData,
  });

  const errorMessage =
    groupsQuery.error instanceof ApiError
      ? groupsQuery.error.message
      : "用户组列表加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="用户组" refreshing={groupsQuery.isFetching} onRefresh={() => void groupsQuery.refetch()}>
<PermissionButton
            type="button"
            size="sm"
            permission={PERMISSIONS.userGroupCreate}
            onClick={() => {
              setEditingGroup(null);
              setFormOpen(true);
            }}
          >
            <Plus className="size-4" />
新增用户组
          </PermissionButton>
</PageHeader>
      )}
      filters={(
      <UserGroupFilters
        keyword={filters.keyword}
        status={filters.status}
        isFetching={groupsQuery.isFetching}
        onSearch={(keyword) => setFilters({ page: 1, keyword })}
        onStatusChange={(status) =>
          setFilters({ page: 1, status: status === "all" ? "" : status })
        }
        onReset={() => setFilters({ page: 1, keyword: "", status: "" })}
      />
      )}
    >

      <Card>
        <CardContent className="space-y-4">
          <UserGroupTable
            groups={groupsQuery.data?.list}
            isPending={groupsQuery.isPending}
            isError={groupsQuery.isError && !groupsQuery.data}
            errorMessage={errorMessage}
            onRetry={() => void groupsQuery.refetch()}
            onEdit={(group) => {
              setEditingGroup(group);
              setFormOpen(true);
            }}
            onDelete={setDeleteTarget}
          />
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={groupsQuery.data?.total ?? 0}
            isFetching={groupsQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      <UserGroupFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        group={editingGroup}
      />
      <DeleteUserGroupDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        group={deleteTarget}
      />
    </ListPage>
  );
}

function UserGroupPageSkeleton() {
  return (
    <div className="space-y-5">
      <Skeleton className="h-[72px] rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
