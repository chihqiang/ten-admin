"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { PERMISSIONS } from "@/types/auth";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";

import { getDeptTree } from "@/api/depts";
import type { DeptItem } from "@/api/depts";
import { ApiError } from "@/lib/client";
import { DeleteDeptDialog } from "@/components/custom/depts/dept-action-dialogs";
import { DeptFormDialog } from "@/components/custom/depts/dept-form-dialog";
import { DeptTreeTable } from "@/components/custom/depts/dept-tree-table";
import { PermissionButton } from "@/components/common/permission-button";
import { Card, CardContent } from "@/components/ui/card";
import { FilterBar } from "@/components/common/filter-bar";
import { SearchInput } from "@/components/common/search-input";

export default function DeptPage() {
  const [formOpen, setFormOpen] = useState(false);
  const [editingDept, setEditingDept] = useState<DeptItem | null>(null);
  const [initialParentId, setInitialParentId] = useState(0);
  const [deleteTarget, setDeleteTarget] = useState<DeptItem | null>(null);
  const [search, setSearch] = useState("");

  const deptQuery = useQuery({
    queryKey: ["depts", "tree"],
    queryFn: getDeptTree,
  });

  const errorMessage =
    deptQuery.error instanceof ApiError
      ? deptQuery.error.message
      : "部门树加载失败，请稍后重试。";

  const openCreate = (parentId = 0) => {
    setEditingDept(null);
    setInitialParentId(parentId);
    setFormOpen(true);
  };

  return (
    <ListPage
      header={(
      <PageHeader title="部门管理" refreshing={deptQuery.isFetching} onRefresh={() => void deptQuery.refetch()}>
<PermissionButton
            type="button"
            size="sm"
            permission={PERMISSIONS.deptCreate}
            onClick={() => openCreate(0)}
          >
            <Plus className="size-4" />
            新增部门
          </PermissionButton>
</PageHeader>
      )}
      filters={(
      <FilterBar onReset={() => setSearch("")} resetDisabled={!search}>
        <SearchInput
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder="搜索部门名称"
          aria-label="搜索部门名称"
          containerClassName="w-full sm:w-72"
        />
      </FilterBar>
      )}
    >

      <Card>
        <CardContent>
          <DeptTreeTable
            tree={deptQuery.data}
            isPending={deptQuery.isPending}
            isError={deptQuery.isError && !deptQuery.data}
            errorMessage={errorMessage}
            search={search}
            onRetry={() => void deptQuery.refetch()}
            onAddChild={(dept) => openCreate(dept.id)}
            onEdit={(dept) => {
              setEditingDept(dept);
              setInitialParentId(dept.parentId);
              setFormOpen(true);
            }}
            onDelete={setDeleteTarget}
          />
        </CardContent>
      </Card>

      <DeptFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        dept={editingDept}
        initialParentId={initialParentId}
        tree={deptQuery.data ?? []}
      />
      <DeleteDeptDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        dept={deleteTarget}
      />
    </ListPage>
  );
}
