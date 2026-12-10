"use client";

import { ListPage } from "@/components/common/list-page";
import { PERMISSIONS } from "@/types/auth";
import { Suspense, useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import {
  parseAsBoolean,
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";

import { listAccounts } from "@/api/accounts";
import type { AccountItem, AccountListParams } from "@/api/accounts";
import { AccountStatus } from "@/api/auth";
import { getDeptOptions } from "@/api/depts";
import { getRoleOptions } from "@/api/roles";
import { PageHeader } from "@/components/common/page-header";
import { AccountFilters } from "@/components/custom/accounts/account-filters";
import { DataPagination } from "@/components/common/data-pagination";
import { AccountTable } from "@/components/custom/accounts/account-table";
import {
  AssignRolesDialog,
  DeleteAccountDialog,
  ResetPasskeyDialog,
  ResetPasswordDialog,
  StatusConfirmDialog,
} from "@/components/custom/accounts/account-action-dialogs";
import { AccountDetailSheet } from "@/components/custom/accounts/account-detail-sheet";
import { AccountFormDialog } from "@/components/custom/accounts/account-form-dialog";
import { PermissionButton } from "@/components/common/permission-button";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { flattenDeptOptions } from "@/api/depts";
import { ApiError } from "@/lib/client";
import { useAuthStore } from "@/lib/stores";

const accountSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  status: parseAsString.withDefault(""),
  deptId: parseAsInteger.withDefault(0),
  roleCode: parseAsString.withDefault(""),
  includeChildDepts: parseAsBoolean.withDefault(true),
};

export default function AccountPage() {
  return (
    <Suspense fallback={<AccountPageSkeleton />}>
      <AccountPageContent />
    </Suspense>
  );
}

function AccountPageContent() {
  const [filters, setFilters] = useQueryStates(accountSearchParams, {
    history: "replace",
  });
  const currentAccountId = useAuthStore((state) => state.account?.id);

  const [formOpen, setFormOpen] = useState(false);
  const [editingAccount, setEditingAccount] = useState<AccountItem | null>(null);
  const [resetTarget, setResetTarget] = useState<AccountItem | null>(null);
  const [resetPasskeyTarget, setResetPasskeyTarget] = useState<AccountItem | null>(null);
  const [rolesTarget, setRolesTarget] = useState<AccountItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<AccountItem | null>(null);
  const [detailTarget, setDetailTarget] = useState<AccountItem | null>(null);
  const [statusTarget, setStatusTarget] = useState<{
    account: AccountItem;
    nextStatus: number;
  } | null>(null);

  const deptQuery = useQuery({
    queryKey: ["depts", "options"],
    queryFn: getDeptOptions,
    staleTime: 5 * 60_000,
  });
  const roleQuery = useQuery({
    queryKey: ["roles", "options"],
    queryFn: getRoleOptions,
    staleTime: 5 * 60_000,
  });

  const params: AccountListParams = {
    page: filters.page,
    size: filters.size,
    keyword: filters.keyword || undefined,
    status: filters.status ? (Number(filters.status) as AccountStatus) : undefined,
    deptId: filters.deptId || undefined,
    includeChildDepts: Boolean(filters.deptId) && filters.includeChildDepts,
    roleCode: filters.roleCode || undefined,
  };

  const accountsQuery = useQuery({
    queryKey: ["accounts", params],
    queryFn: () => listAccounts(params),
    placeholderData: keepPreviousData,
  });

  const deptOptions = useMemo(
    () => flattenDeptOptions(deptQuery.data ?? []),
    [deptQuery.data]
  );
  const deptNameById = useMemo(
    () => new Map(deptOptions.map((dept) => [dept.id, dept.name])),
    [deptOptions]
  );

  const errorMessage =
    accountsQuery.error instanceof ApiError
      ? accountsQuery.error.message
      : "账号列表加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="账号管理" refreshing={accountsQuery.isFetching} onRefresh={() => void accountsQuery.refetch()}>
        <PermissionButton
          type="button"
          size="sm"
          permission={PERMISSIONS.accountCreate}
          onClick={() => {
            setEditingAccount(null);
            setFormOpen(true);
          }}
        >
          <Plus className="size-4" />
          新增账号
        </PermissionButton>
      </PageHeader>
      )}
      filters={(
      <AccountFilters
            keyword={filters.keyword}
            status={filters.status}
            deptId={filters.deptId}
            roleCode={filters.roleCode}
            includeChildDepts={filters.includeChildDepts}
            deptOptions={deptOptions}
            roleOptions={roleQuery.data ?? []}
            isFetching={accountsQuery.isFetching}
            onSearch={(keyword) => setFilters({ page: 1, keyword })}
            onStatusChange={(status) =>
              setFilters({ page: 1, status: status === "all" ? "" : status })
            }
            onDeptChange={(deptId) => setFilters({ page: 1, deptId })}
            onRoleChange={(roleCode) => setFilters({ page: 1, roleCode })}
            onIncludeChildDeptsChange={(includeChildDepts) =>
              setFilters({ page: 1, includeChildDepts })
            }
            onReset={() =>
              setFilters({
                page: 1,
                keyword: "",
                status: "",
                deptId: 0,
                roleCode: "",
                includeChildDepts: true,
              })
            }
      />
      )}
    >

      <Card>
        <CardContent className="space-y-4">
          <AccountTable
            accounts={accountsQuery.data?.list}
            deptNameById={deptNameById}
            currentAccountId={currentAccountId}
            isPending={accountsQuery.isPending}
            isError={accountsQuery.isError && !accountsQuery.data}
            errorMessage={errorMessage}
            onRetry={() => void accountsQuery.refetch()}
            onView={setDetailTarget}
            onEdit={(account) => {
              setEditingAccount(account);
              setFormOpen(true);
            }}
            onAssignRoles={setRolesTarget}
            onResetPassword={setResetTarget}
            onResetPasskey={setResetPasskeyTarget}
            onToggleStatus={(account, nextStatus) =>
              setStatusTarget({ account, nextStatus })
            }
            onDelete={setDeleteTarget}
          />
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={accountsQuery.data?.total ?? 0}
            isFetching={accountsQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      <AccountDetailSheet
        open={Boolean(detailTarget)}
        onOpenChange={(open) => {
          if (!open) setDetailTarget(null);
        }}
        accountId={detailTarget?.id ?? null}
        deptNameById={deptNameById}
      />
      <AccountFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        account={editingAccount}
        deptOptions={deptOptions}
        roleOptions={roleQuery.data ?? []}
      />
      <ResetPasskeyDialog
        open={Boolean(resetPasskeyTarget)}
        onOpenChange={(open) => {
          if (!open) setResetPasskeyTarget(null);
        }}
        account={resetPasskeyTarget}
      />
      <ResetPasswordDialog
        open={Boolean(resetTarget)}
        onOpenChange={(open) => {
          if (!open) setResetTarget(null);
        }}
        account={resetTarget}
      />
      <AssignRolesDialog
        open={Boolean(rolesTarget)}
        onOpenChange={(open) => {
          if (!open) setRolesTarget(null);
        }}
        account={rolesTarget}
        roleOptions={roleQuery.data ?? []}
      />
      <DeleteAccountDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        account={deleteTarget}
      />
      <StatusConfirmDialog
        open={Boolean(statusTarget)}
        onOpenChange={(open) => {
          if (!open) setStatusTarget(null);
        }}
        account={statusTarget?.account ?? null}
        nextStatus={statusTarget?.nextStatus ?? null}
      />
    </ListPage>
  );
}

function AccountPageSkeleton() {
  return (
    <div className="space-y-5">
      <div className="space-y-2">
        <Skeleton className="h-8 w-32" />
        <Skeleton className="h-4 w-80" />
      </div>
      <Skeleton className="h-24 rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
