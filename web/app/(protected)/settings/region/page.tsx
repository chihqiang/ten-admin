"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { PERMISSIONS } from "@/types/auth";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";

import { getRegionTree } from "@/api/regions";
import type { RegionItem } from "@/api/regions";
import { ApiError } from "@/lib/client";
import { DeleteRegionDialog } from "@/components/custom/regions/region-delete-dialog";
import { RegionFormDialog } from "@/components/custom/regions/region-form-dialog";
import { RegionTreeTable } from "@/components/custom/regions/region-tree-table";
import { PermissionButton } from "@/components/common/permission-button";
import { Card, CardContent } from "@/components/ui/card";
import { FilterBar } from "@/components/common/filter-bar";
import { SearchInput } from "@/components/common/search-input";

export default function RegionPage() {
  const [formOpen, setFormOpen] = useState(false);
  const [editingRegion, setEditingRegion] = useState<RegionItem | null>(null);
  const [parentRegion, setParentRegion] = useState<RegionItem | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<RegionItem | null>(null);
  const [search, setSearch] = useState("");

  const regionQuery = useQuery({
    queryKey: ["regions", "tree"],
    queryFn: getRegionTree,
  });

  const errorMessage =
    regionQuery.error instanceof ApiError
      ? regionQuery.error.message
      : "行政区划加载失败，请稍后重试。";

  const openCreate = (parent: RegionItem | null) => {
    setEditingRegion(null);
    setParentRegion(parent);
    setFormOpen(true);
  };

  return (
    <ListPage
      header={(
      <PageHeader title="行政区划" refreshing={regionQuery.isFetching} onRefresh={() => void regionQuery.refetch()}>
<PermissionButton
            type="button"
            size="sm"
            permission={PERMISSIONS.regionCreate}
            onClick={() => openCreate(null)}
          >
            <Plus className="size-4" />
            新增行政区划
          </PermissionButton>
</PageHeader>
      )}
      filters={(
      <FilterBar onReset={() => setSearch("")} resetDisabled={!search}>
        <SearchInput
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder="搜索名称或代码"
          aria-label="搜索行政区划"
          containerClassName="w-full sm:w-72"
        />
      </FilterBar>
      )}
    >

      <Card>
        <CardContent>
          <RegionTreeTable
            tree={regionQuery.data}
            isPending={regionQuery.isPending}
            isError={regionQuery.isError && !regionQuery.data}
            errorMessage={errorMessage}
            search={search}
            onRetry={() => void regionQuery.refetch()}
            onAddChild={(region) => openCreate(region)}
            onEdit={(region) => {
              setEditingRegion(region);
              setParentRegion(null);
              setFormOpen(true);
            }}
            onDelete={setDeleteTarget}
          />
        </CardContent>
      </Card>

      <RegionFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        region={editingRegion}
        parent={parentRegion}
        tree={regionQuery.data ?? []}
      />
      <DeleteRegionDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        region={deleteTarget}
      />
    </ListPage>
  );
}
