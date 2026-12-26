"use client";

import { Suspense, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { FolderTree, Plus } from "lucide-react";
import { parseAsInteger, parseAsString, useQueryStates } from "nuqs";

import {
  listPermissions,
  type PermissionItem,
  type PermissionListParams,
} from "@/api/permissions";
import { DataPagination } from "@/components/common/data-pagination";
import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { PermissionDeleteDialog } from "@/components/custom/permissions/permission-delete-dialog";
import { PermissionFilters } from "@/components/custom/permissions/permission-filters";
import { PermissionFormDialog } from "@/components/custom/permissions/permission-form-dialog";
import { PermissionGroupListDialog } from "@/components/custom/permissions/permission-group-list-dialog";
import { PermissionTable } from "@/components/custom/permissions/permission-table";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { usePermission } from "@/hooks/use-permission";
import { ApiError } from "@/lib/client";

const permissionSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  status: parseAsString.withDefault(""),
  groupId: parseAsString.withDefault(""),
};

export default function PermissionPage() {
  return (
    <Suspense fallback={<PermissionPageSkeleton />}>
      <PermissionPageContent />
    </Suspense>
  );
}

function PermissionPageContent() {
  const [filters, setFilters] = useQueryStates(permissionSearchParams, {
    history: "replace",
  });

  const canCreate = usePermission("system:permission:create");
  const canCreateGroup = usePermission("system:permission-group:create");
  const canUpdateGroup = usePermission("system:permission-group:update");
  const canDeleteGroup = usePermission("system:permission-group:delete");
  const canManageGroups = canCreateGroup || canUpdateGroup || canDeleteGroup;
  const [formOpen, setFormOpen] = useState(false);
  const [groupListOpen, setGroupListOpen] = useState(false);
  const [editingPermission, setEditingPermission] = useState<PermissionItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<PermissionItem | null>(null);

  const params: PermissionListParams = {
    page: filters.page,
    size: filters.size,
    keyword: filters.keyword || undefined,
    status: filters.status ? Number(filters.status) : undefined,
    groupId: filters.groupId !== "" ? Number(filters.groupId) : undefined,
  };

  const permissionsQuery = useQuery({
    queryKey: ["permissions", "list", params],
    queryFn: () => listPermissions(params),
    placeholderData: keepPreviousData,
  });
  const errorMessage =
    permissionsQuery.error instanceof ApiError
      ? permissionsQuery.error.message
      : "权限列表加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
        <PageHeader
          title="权限管理"
          description="维护权限目录；内置权限由系统内置，仅支持启用/禁用。"
          refreshing={permissionsQuery.isFetching}
          onRefresh={() => void permissionsQuery.refetch()}
        >
          {canManageGroups ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => setGroupListOpen(true)}
            >
              <FolderTree className="size-4" />
              分组管理
            </Button>
          ) : null}
          {canCreate ? (
            <Button
              type="button"
              size="sm"
              onClick={() => {
                setEditingPermission(null);
                setFormOpen(true);
              }}
            >
              <Plus className="size-4" />
              新增权限
            </Button>
          ) : null}
        </PageHeader>
      )}
      filters={(
        <PermissionFilters
          keyword={filters.keyword}
          status={filters.status}
          groupId={filters.groupId}
          isFetching={permissionsQuery.isFetching}
          onSearch={(keyword) => setFilters({ page: 1, keyword })}
          onStatusChange={(status) =>
            setFilters({ page: 1, status: status === "all" ? "" : status })
          }
          onGroupChange={(groupId) =>
            setFilters({ page: 1, groupId: groupId === "all" ? "" : groupId })
          }
          onReset={() => setFilters({ page: 1, keyword: "", status: "", groupId: "" })}
        />
      )}
    >
      <Card>
        <CardContent className="space-y-4">
          <PermissionTable
            permissions={permissionsQuery.data?.list}
            isPending={permissionsQuery.isPending}
            isError={permissionsQuery.isError && !permissionsQuery.data}
            errorMessage={errorMessage}
            onRetry={() => void permissionsQuery.refetch()}
            onEdit={(permission) => {
              setEditingPermission(permission);
              setFormOpen(true);
            }}
            onDelete={setDeleteTarget}
          />
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={permissionsQuery.data?.total ?? 0}
            isFetching={permissionsQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      {groupListOpen ? (
        <PermissionGroupListDialog open={groupListOpen} onOpenChange={setGroupListOpen} />
      ) : null}
      {formOpen ? (
        <PermissionFormDialog
          key={editingPermission?.id ?? "new"}
          open={formOpen}
          onOpenChange={setFormOpen}
          permission={editingPermission}
        />
      ) : null}
      <PermissionDeleteDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        permission={deleteTarget}
      />
    </ListPage>
  );
}

function PermissionPageSkeleton() {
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
