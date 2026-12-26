"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { Suspense, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import {
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";

import { listRoles, type RoleItem, type RoleListParams } from "@/api/roles";
import { AssignPermissionsDialog } from "@/components/custom/roles/assign-permissions-dialog";
import { DataScopeDialog } from "@/components/custom/roles/data-scope-dialog";
import { DeleteRoleDialog } from "@/components/custom/roles/role-action-dialogs";
import { RoleFilters } from "@/components/custom/roles/role-filters";
import { RoleFormDialog } from "@/components/custom/roles/role-form-dialog";
import { RoleTable } from "@/components/custom/roles/role-table";
import { PermissionButton } from "@/components/common/permission-button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { DataPagination } from "@/components/common/data-pagination";
import { ApiError } from "@/lib/client";

const roleSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  status: parseAsString.withDefault(""),
};

export default function RolePage() {
  return (
    <Suspense fallback={<RolePageSkeleton />}>
      <RolePageContent />
    </Suspense>
  );
}

function RolePageContent() {
  const [filters, setFilters] = useQueryStates(roleSearchParams, {
    history: "replace",
  });

  const [formOpen, setFormOpen] = useState(false);
  const [editingRole, setEditingRole] = useState<RoleItem | null>(null);
  const [permissionsTarget, setPermissionsTarget] = useState<RoleItem | null>(null);
  const [dataScopeTarget, setDataScopeTarget] = useState<RoleItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<RoleItem | null>(null);

  const params: RoleListParams = {
    page: filters.page,
    size: filters.size,
    keyword: filters.keyword || undefined,
    status: filters.status ? Number(filters.status) : undefined,
  };

  const rolesQuery = useQuery({
    queryKey: ["roles", params],
    queryFn: () => listRoles(params),
    placeholderData: keepPreviousData,
  });
  const errorMessage =
    rolesQuery.error instanceof ApiError
      ? rolesQuery.error.message
      : "角色列表加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="角色管理" refreshing={rolesQuery.isFetching} onRefresh={() => void rolesQuery.refetch()}>
<PermissionButton
            type="button"
            size="sm"
            permission={"system:role:create"}
            onClick={() => {
              setEditingRole(null);
              setFormOpen(true);
            }}
          >
            <Plus className="size-4" />
            新增角色
          </PermissionButton>
</PageHeader>
      )}
      filters={(
      <RoleFilters
            keyword={filters.keyword}
            status={filters.status}
            isFetching={rolesQuery.isFetching}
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
          <RoleTable
            roles={rolesQuery.data?.list}
            isPending={rolesQuery.isPending}
            isError={rolesQuery.isError && !rolesQuery.data}
            errorMessage={errorMessage}
            onRetry={() => void rolesQuery.refetch()}
            onEdit={(role) => {
              setEditingRole(role);
              setFormOpen(true);
            }}
            onAssignPermissions={setPermissionsTarget}
            onAssignDataScope={setDataScopeTarget}
            onDelete={setDeleteTarget}
          />
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={rolesQuery.data?.total ?? 0}
            isFetching={rolesQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      <RoleFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        role={editingRole}
      />
      <AssignPermissionsDialog
        open={Boolean(permissionsTarget)}
        onOpenChange={(open) => {
          if (!open) setPermissionsTarget(null);
        }}
        role={permissionsTarget}
      />
      {dataScopeTarget ? (
        <DataScopeDialog
          open
          onOpenChange={(open) => {
            if (!open) setDataScopeTarget(null);
          }}
          role={dataScopeTarget}
        />
      ) : null}
      <DeleteRoleDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        role={deleteTarget}
      />
    </ListPage>
  );
}

function RolePageSkeleton() {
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
