"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import {
  keepPreviousData,
  useQueries,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import {
  ChevronDown,
  ChevronRight,
  Loader2,
  MousePointerClick,
  Search,
  X,
} from "lucide-react";
import { toast } from "sonner";

import { listMenuChildren, listMenuDescendants, searchMenus } from "@/api/menus";
import type { MenuOption, MenuSearchHit } from "@/api/menus";
import { MenuType } from "@/api/menus";
import { ApiError } from "@/lib/client";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

// 每层默认加载的节点数；超过后提示用搜索定位（后端单页上限 500）。
const PAGE_SIZE = 200;
// 搜索结果条数上限（后端最大 100）。
const SEARCH_LIMIT = 50;
// 角色授权只展示启用的菜单，与原来的 /menus/options 行为一致。
const ENABLED = 1;

type Row =
  | { kind: "menu"; menu: MenuOption; depth: number; ancestors: number[] }
  | { kind: "loading"; parentId: number; depth: number }
  | { kind: "error"; parentId: number; depth: number }
  | { kind: "more"; parentId: number; depth: number; loaded: number; total: number };

interface TreeState {
  expanded: Set<number>;
  childrenByParent: Map<number, MenuOption[]>;
  totals: Map<number, number>;
  loadingParents: Set<number>;
  errorParents: Set<number>;
}

// buildRows 把已加载的层级展开成扁平行；未加载的层先占一行 loading。
function buildRows(
  nodes: MenuOption[],
  depth: number,
  ancestors: number[],
  state: TreeState
): Row[] {
  return nodes.flatMap((menu) => {
    const rows: Row[] = [{ kind: "menu", menu, depth, ancestors }];
    if (!state.expanded.has(menu.id)) return rows;

    if (state.loadingParents.has(menu.id)) {
      rows.push({ kind: "loading", parentId: menu.id, depth: depth + 1 });
      return rows;
    }
    if (state.errorParents.has(menu.id)) {
      rows.push({ kind: "error", parentId: menu.id, depth: depth + 1 });
      return rows;
    }

    const children = state.childrenByParent.get(menu.id) ?? [];
    rows.push(...buildRows(children, depth + 1, [...ancestors, menu.id], state));

    const total = state.totals.get(menu.id) ?? children.length;
    if (total > children.length) {
      rows.push({
        kind: "more",
        parentId: menu.id,
        depth: depth + 1,
        loaded: children.length,
        total,
      });
    }
    return rows;
  });
}

interface LazyMenuTreeSelectProps {
  value: number[];
  onChange: (value: number[]) => void;
  disabled?: boolean;
}

/**
 * 角色授权用的懒加载菜单树。
 *
 * 只加载当前层，展开时再请求下级；搜索走服务端。勾选父级时会请求它的
 * 全部下级一起选中，取消勾选同样移除全部下级，保持与整棵树授权一致。
 */
export function LazyMenuTreeSelect({
  value,
  onChange,
  disabled,
}: LazyMenuTreeSelectProps) {
  const queryClient = useQueryClient();
  const [keyword, setKeyword] = useState("");
  const [debouncedKeyword, setDebouncedKeyword] = useState("");
  const [expanded, setExpanded] = useState<Set<number>>(new Set());
  const [pending, setPending] = useState<Set<number>>(new Set());

  // 连续勾选多个节点时，异步返回的下级 ID 要基于最新的已选集合计算。
  const selectedRef = useRef(value);
  // 用 ref 挡住同一节点的快速重复点击（两次会变成先选后取消）。
  const pendingRef = useRef<Set<number>>(new Set());
  useEffect(() => {
    selectedRef.current = value;
  }, [value]);

  useEffect(() => {
    const timer = window.setTimeout(
      () => setDebouncedKeyword(keyword.trim()),
      300
    );
    return () => window.clearTimeout(timer);
  }, [keyword]);

  // 根层与每个展开层级各用一个查询；收起后查询仍留在缓存里，
  // 再次展开时直接命中缓存，不会重复请求。
  const rootQuery = useQuery({
    queryKey: ["menus", "children", 0, ENABLED, PAGE_SIZE],
    queryFn: () =>
      listMenuChildren({ parentId: 0, size: PAGE_SIZE, status: ENABLED }),
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  });

  const expandedIds = useMemo(() => Array.from(expanded), [expanded]);
  const childQueries = useQueries({
    queries: expandedIds.map((parentId) => ({
      queryKey: ["menus", "children", parentId, ENABLED, PAGE_SIZE],
      queryFn: () =>
        listMenuChildren({ parentId, size: PAGE_SIZE, status: ENABLED }),
      placeholderData: keepPreviousData,
      staleTime: 60_000,
    })),
  });

  // 把根层与各展开层的查询结果整理成「父 ID → 子列表」，
  // 同时记录总数与加载/错误状态，供渲染行、半选状态和加载提示使用。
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

  // 搜索走服务端，后端会返回命中节点的祖先链；这样不需要先加载整棵树。
  const searching = debouncedKeyword.length > 0;
  const searchQuery = useQuery({
    queryKey: ["menus", "search", debouncedKeyword],
    queryFn: () => searchMenus(debouncedKeyword, SEARCH_LIMIT),
    enabled: searching,
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  });
  // 角色授权只展示启用菜单，与原来的 /menus/options 行为一致。
  const hits = useMemo(
    () => (searchQuery.data ?? []).filter((hit) => hit.status === ENABLED),
    [searchQuery.data]
  );

  const rows = buildRows(rootQuery.data?.list ?? [], 0, [], {
    expanded,
    childrenByParent,
    totals,
    loadingParents,
    errorParents,
  });
  const rootLoaded = (rootQuery.data?.list ?? []).length;
  const rootTotal = totals.get(0) ?? rootLoaded;

  const commit = (next: number[]) => {
    selectedRef.current = next;
    onChange(next);
  };

  const toggleExpand = (id: number) => {
    setExpanded((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  /**
   * 勾选：选中当前节点、祖先路径与全部下级。
   * 取消：移除当前节点与全部下级，并向上清理已经没有选中子级的父级。
   * 半选状态下点击按「全选」处理。
   */
  const toggleCheck = async (
    menu: MenuOption,
    ancestors: number[],
    indeterminate: boolean
  ) => {
    if (disabled || pendingRef.current.has(menu.id)) return;

    pendingRef.current.add(menu.id);
    setPending(new Set(pendingRef.current));
    try {
      const descendants = await queryClient.fetchQuery({
        queryKey: ["menus", "descendants", menu.id, ENABLED],
        queryFn: () => listMenuDescendants(menu.id, ENABLED),
        staleTime: 60 * 60_000,
      });

      const current = selectedRef.current;
      const shouldCheck = indeterminate || !current.includes(menu.id);
      if (shouldCheck) {
        commit(
          Array.from(new Set([...current, ...ancestors, menu.id, ...descendants]))
        );
        return;
      }

      const remove = new Set<number>([menu.id, ...descendants]);
      const next = current.filter((id) => !remove.has(id));
      // 取消子级后，如果已展开的父级没有任何已选子节点，一并取消父级，
      // 避免出现「子级全空但父级仍勾选」的状态。
      for (let i = ancestors.length - 1; i >= 0; i -= 1) {
        const ancestorID = ancestors[i];
        const siblings = childrenByParent.get(ancestorID);
        if (!siblings || siblings.length === 0) break;
        if (siblings.some((child) => next.includes(child.id))) break;
        const index = next.indexOf(ancestorID);
        if (index !== -1) next.splice(index, 1);
      }
      commit(next);
    } catch (error) {
      toast.error("加载下级菜单失败", {
        description:
          error instanceof ApiError ? error.message : "请稍后重试。",
      });
    } finally {
      pendingRef.current.delete(menu.id);
      setPending(new Set(pendingRef.current));
    }
  };

  // 半选只基于「已加载的子节点」判断；未展开的分支没有数据时退化为整节点勾选。
  const checkState = (menu: MenuOption) => {
    const loadedChildren = childrenByParent.get(menu.id) ?? [];
    const selectedChildren = loadedChildren.filter((child) =>
      value.includes(child.id)
    ).length;
    const checked = value.includes(menu.id);
    const indeterminate =
      loadedChildren.length > 0 &&
      selectedChildren > 0 &&
      !(checked && selectedChildren === loadedChildren.length);
    return { checked, indeterminate };
  };

  const renderCheckbox = (
    menu: MenuOption,
    ancestors: number[],
    indeterminate: boolean
  ) => (
    <Checkbox
      checked={indeterminate ? "indeterminate" : value.includes(menu.id)}
      disabled={disabled || pending.has(menu.id)}
      onCheckedChange={() => void toggleCheck(menu, ancestors, indeterminate)}
      aria-label={`选择 ${menu.name}`}
    />
  );

  const renderBadges = (menu: MenuSearchHit | MenuOption) => (
    <>
      {menu.permission ? (
        <Badge variant="outline" className="font-mono text-[10px] font-normal">
          {menu.permission}
        </Badge>
      ) : null}
      {menu.type === MenuType.Button ? (
        <Badge variant="secondary" className="text-[10px]">
          按钮
        </Badge>
      ) : null}
    </>
  );

  const renderRow = (row: Row) => {
    if (row.kind !== "menu") {
      return (
        <div
          key={`${row.kind}-${row.parentId}`}
          className="text-muted-foreground flex items-center gap-2 py-1 text-xs"
          style={{ paddingLeft: `${row.depth * 16 + 24}px` }}
        >
          {row.kind === "loading" ? (
            <>
              <Loader2 className="size-3 animate-spin" />
              正在加载下级菜单...
            </>
          ) : row.kind === "error" ? (
            <>
              下级菜单加载失败
              <Button
                type="button"
                variant="link"
                size="sm"
                className="h-auto p-0 text-xs"
                onClick={() =>
                  void queryClient.invalidateQueries({
                    queryKey: ["menus", "children", row.parentId],
                  })
                }
              >
                重试
              </Button>
            </>
          ) : (
            <>还有 {row.total - row.loaded} 项未显示，请使用搜索定位。</>
          )}
        </div>
      );
    }

    const { menu, depth, ancestors } = row;
    const hasChildren = (menu.childrenCount ?? 0) > 0;
    const isExpanded = expanded.has(menu.id);

    return (
      <div
        key={menu.id}
        className={cn(
          "flex items-center gap-2 py-0.5 text-sm",
          disabled && "opacity-60"
        )}
        style={{ paddingLeft: `${depth * 16}px` }}
      >
        {hasChildren ? (
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="size-5"
            aria-label={isExpanded ? "收起" : "展开"}
            onClick={() => toggleExpand(menu.id)}
          >
            {isExpanded ? (
              <ChevronDown className="size-3.5" />
            ) : (
              <ChevronRight className="size-3.5" />
            )}
          </Button>
        ) : (
          <span className="size-5" />
        )}
        {renderCheckbox(menu, ancestors, checkState(menu).indeterminate)}
        <span className="min-w-0 truncate">{menu.name}</span>
        {pending.has(menu.id) ? (
          <Loader2 className="text-muted-foreground size-3 animate-spin" />
        ) : null}
        {renderBadges(menu)}
      </div>
    );
  };

  const renderHit = (hit: MenuSearchHit) => {
    const ancestors = (hit.ancestors ?? []).map((ancestor) => ancestor.id);
    return (
      <div key={hit.id} className="flex items-start gap-2 py-1">
        <div className="pt-0.5">
          {renderCheckbox(hit, ancestors, checkState(hit).indeterminate)}
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            {hit.type === MenuType.Button ? (
              <MousePointerClick className="text-muted-foreground size-3.5 shrink-0" />
            ) : null}
            <span className="truncate text-sm font-medium">{hit.name}</span>
            {pending.has(hit.id) ? (
              <Loader2 className="text-muted-foreground size-3 animate-spin" />
            ) : null}
            {renderBadges(hit)}
          </div>
          <p className="text-muted-foreground mt-0.5 truncate text-xs">
            {(hit.ancestors ?? []).length > 0
              ? (hit.ancestors ?? []).map((ancestor) => ancestor.name).join(" / ")
              : "顶级菜单"}
          </p>
        </div>
      </div>
    );
  };

  const renderTree = () => {
    if (rootQuery.isPending) {
      return (
        <p className="text-muted-foreground flex items-center gap-2 text-xs">
          <Loader2 className="size-3 animate-spin" />
          正在加载菜单...
        </p>
      );
    }
    if (rootQuery.isError) {
      return (
        <p className="text-muted-foreground flex items-center gap-2 text-xs">
          菜单加载失败
          <Button
            type="button"
            variant="link"
            size="sm"
            className="h-auto p-0 text-xs"
            onClick={() => void rootQuery.refetch()}
          >
            重试
          </Button>
        </p>
      );
    }
    if (rows.length === 0) {
      return <p className="text-muted-foreground text-xs">暂无可分配菜单</p>;
    }
    return (
      <>
        {rows.map(renderRow)}
        {rootTotal > rootLoaded ? (
          <p className="text-muted-foreground pt-1 text-xs">
            还有 {rootTotal - rootLoaded} 项未显示，请使用搜索定位。
          </p>
        ) : null}
      </>
    );
  };

  const renderSearch = () => {
    if (searchQuery.isPending) {
      return (
        <p className="text-muted-foreground flex items-center gap-2 text-xs">
          <Loader2 className="size-3 animate-spin" />
          正在搜索...
        </p>
      );
    }
    if (searchQuery.isError) {
      return (
        <p className="text-muted-foreground flex items-center gap-2 text-xs">
          搜索失败
          <Button
            type="button"
            variant="link"
            size="sm"
            className="h-auto p-0 text-xs"
            onClick={() => void searchQuery.refetch()}
          >
            重试
          </Button>
        </p>
      );
    }
    if (hits.length === 0) {
      return (
        <p className="text-muted-foreground text-xs">
          没有匹配的菜单，换个关键词试试。
        </p>
      );
    }
    return (
      <>
        {hits.map(renderHit)}
        {hits.length >= SEARCH_LIMIT ? (
          <p className="text-muted-foreground pt-1 text-xs">
            仅显示前 {SEARCH_LIMIT} 条匹配结果，请细化关键词。
          </p>
        ) : null}
      </>
    );
  };

  return (
    <div className="space-y-2">
      <div className="flex items-center gap-2">
        <div className="relative flex-1">
          <Search className="text-muted-foreground absolute top-1/2 left-3 size-4 -translate-y-1/2" />
          <Input
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            placeholder="搜索菜单名称、权限码或路径"
            aria-label="搜索可分配菜单"
            className="pr-9 pl-9"
            disabled={disabled}
          />
          {keyword ? (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="absolute top-1/2 right-1 size-7 -translate-y-1/2"
              aria-label="清空搜索"
              onClick={() => setKeyword("")}
              disabled={disabled}
            >
              <X className="size-3.5" />
            </Button>
          ) : null}
        </div>
        <span className="text-muted-foreground shrink-0 text-xs">
          已选 {value.length} 项
        </span>
        {value.length > 0 ? (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={() => commit([])}
            disabled={disabled}
          >
            清空
          </Button>
        ) : null}
      </div>

      <p className="text-muted-foreground text-xs">
        勾选父级会同时选中它的全部下级；菜单较多时建议直接搜索。
      </p>

      <div className="max-h-72 space-y-1 overflow-y-auto rounded-md border p-3">
        {searching ? renderSearch() : renderTree()}
      </div>
    </div>
  );
}
