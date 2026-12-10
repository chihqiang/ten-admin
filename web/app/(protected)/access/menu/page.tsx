"use client";

import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { PERMISSIONS } from "@/types/auth";
import { useEffect, useMemo, useState } from "react";
import { keepPreviousData, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, RefreshCw } from "lucide-react";

import { listMenuChildren, searchMenus } from "@/api/menus";
import type { MenuOption } from "@/api/menus";
import { ApiError } from "@/lib/client";
import { DeleteMenuDialog } from "@/components/custom/menus/menu-action-dialogs";
import { MenuFormDialog } from "@/components/custom/menus/menu-form-dialog";
import { MenuSearchResults } from "@/components/custom/menus/menu-search-results";
import { MenuTreeTable } from "@/components/custom/menus/menu-tree-table";
import { Button } from "@/components/ui/button";
import { PermissionButton } from "@/components/common/permission-button";
import { Card, CardContent } from "@/components/ui/card";
import { FilterBar } from "@/components/common/filter-bar";
import { SearchInput } from "@/components/common/search-input";

// 每层默认加载的节点数；超过后显示「加载更多」。
const PAGE_SIZE = 100;
// 单层最多渲染的节点数，超过后提示使用搜索，避免把上万行一次性铺开。
const MAX_PAGE_SIZE = 500;
// 搜索结果条数上限（后端最大 100）。
const SEARCH_LIMIT = 50;

export default function MenuPage() {
  const queryClient = useQueryClient();
  const [formOpen, setFormOpen] = useState(false);
  const [editingMenu, setEditingMenu] = useState<MenuOption | null>(null);
  const [initialParentId, setInitialParentId] = useState(0);
  const [deleteTarget, setDeleteTarget] = useState<MenuOption | null>(null);
  const [search, setSearch] = useState("");
  const [keyword, setKeyword] = useState("");
  const [expanded, setExpanded] = useState<Set<number>>(new Set());
  const [limits, setLimits] = useState<Record<number, number>>({});

  // 搜索改为服务端过滤，输入停顿 300ms 后再请求。
  useEffect(() => {
    const timer = window.setTimeout(() => setKeyword(search.trim()), 300);
    return () => window.clearTimeout(timer);
  }, [search]);

  const rootLimit = limits[0] ?? PAGE_SIZE;
  const rootQuery = useQuery({
    queryKey: ["menus", "children", 0, rootLimit],
    queryFn: () => listMenuChildren({ parentId: 0, size: rootLimit }),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  });

  // 每个展开节点单独查询；收起后保留缓存，重新展开不再请求。
  const expandedIds = useMemo(() => Array.from(expanded), [expanded]);
  const childQueries = useQueries({
    queries: expandedIds.map((parentId) => {
      const size = limits[parentId] ?? PAGE_SIZE;
      return {
        queryKey: ["menus", "children", parentId, size],
        queryFn: () => listMenuChildren({ parentId, size }),
        placeholderData: keepPreviousData,
        staleTime: 30_000,
      };
    }),
  });

  // 汇总根层与各展开层的查询结果，供表格构建扁平行使用。
  const { childrenByParent, totals, loadingParents, errorParents } = useMemo(() => {
    const childrenMap = new Map<number, MenuOption[]>();
    const totalsMap = new Map<number, number>();
    const loading = new Set<number>();
    const errors = new Set<number>();

    if (rootQuery.data) totalsMap.set(0, rootQuery.data.total);
    expandedIds.forEach((parentId, index) => {
      const result = childQueries[index];
      if (!result) return;
      if (result.data) {
        childrenMap.set(parentId, (result.data.list ?? []));
        totalsMap.set(parentId, result.data.total);
      }
      if (result.isPending) loading.add(parentId);
      if (result.isError) errors.add(parentId);
    });

    return {
      childrenByParent: childrenMap,
      totals: totalsMap,
      loadingParents: loading,
      errorParents: errors,
    };
  }, [rootQuery.data, expandedIds, childQueries]);

  const searchQuery = useQuery({
    queryKey: ["menus", "search", keyword],
    queryFn: () => searchMenus(keyword, SEARCH_LIMIT),
    enabled: keyword.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  });

  const rootError =
    rootQuery.error instanceof ApiError
      ? rootQuery.error.message
      : "菜单树加载失败，请稍后重试。";
  const searchError =
    searchQuery.error instanceof ApiError
      ? searchQuery.error.message
      : "搜索失败，请稍后重试。";

  const refreshing =
    rootQuery.isFetching ||
    childQueries.some((result) => result.isFetching) ||
    searchQuery.isFetching;

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ["menus"] });
  };

  const openCreate = (parentId = 0) => {
    setEditingMenu(null);
    setInitialParentId(parentId);
    setFormOpen(true);
  };

  const openEdit = (menu: MenuOption) => {
    setEditingMenu(menu);
    setInitialParentId(menu.parentId);
    setFormOpen(true);
  };

  const toggle = (id: number) => {
    setExpanded((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  // 单层最多加载 MAX_PAGE_SIZE 条，达到上限后引导用户改用搜索。
  const loadMore = (parentId: number) => {
    setLimits((current) => {
      const next = (current[parentId] ?? PAGE_SIZE) + PAGE_SIZE;
      if (next > MAX_PAGE_SIZE) return current;
      return { ...current, [parentId]: next };
    });
  };

  const retryParent = (parentId: number) => {
    void queryClient.invalidateQueries({ queryKey: ["menus", "children", parentId] });
  };


  return (
    <ListPage
      header={(
      <PageHeader title="菜单管理">
<Button
            type="button"
            variant="outline"
            size="sm"
            disabled={refreshing}
            onClick={refresh}
          >
            <RefreshCw className={`size-4 ${refreshing ? "animate-spin" : ""}`} />
            刷新
          </Button>
          <PermissionButton
            type="button"
            size="sm"
            permission={PERMISSIONS.menuCreate}
            onClick={() => openCreate(0)}
          >
            <Plus className="size-4" />
            新增菜单
          </PermissionButton>
</PageHeader>
      )}
      filters={(
      <FilterBar onReset={() => setSearch("")} resetDisabled={!search}>
        <SearchInput
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder="搜索名称、权限码或路径"
          aria-label="搜索菜单"
          containerClassName="w-full sm:w-72"
        />
      </FilterBar>
      )}
    >

      <Card>
        <CardContent>
          {keyword ? (
            <MenuSearchResults
              hits={searchQuery.data}
              isPending={searchQuery.isPending}
              isError={searchQuery.isError && !searchQuery.data}
              errorMessage={searchError}
              limit={SEARCH_LIMIT}
              onRetry={() => void searchQuery.refetch()}
              onAddChild={(menu) => openCreate(menu.id)}
              onEdit={openEdit}
              onDelete={setDeleteTarget}
            />
          ) : (
            <MenuTreeTable
              roots={rootQuery.data?.list}
              childrenByParent={childrenByParent}
              totals={totals}
              expanded={expanded}
              loadingParents={loadingParents}
              errorParents={errorParents}
              isPending={rootQuery.isPending}
              isError={rootQuery.isError && !rootQuery.data}
              errorMessage={rootError}
              onRetry={() => void rootQuery.refetch()}
              onRetryParent={retryParent}
              onToggle={toggle}
              onLoadMore={loadMore}
              maxLoaded={MAX_PAGE_SIZE}
              onAddChild={(menu) => openCreate(menu.id)}
              onEdit={openEdit}
              onDelete={setDeleteTarget}
            />
          )}
        </CardContent>
      </Card>

      <MenuFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        menu={editingMenu}
        initialParentId={initialParentId}
      />
      <DeleteMenuDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        menu={deleteTarget}
      />
    </ListPage>
  );
}
