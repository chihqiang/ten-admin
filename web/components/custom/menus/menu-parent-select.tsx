"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ChevronDown, Loader2, Search } from "lucide-react";

import {
  getMenu,
  listMenuChildren,
  listMenuDescendants,
  searchMenus,
} from "@/api/menus";
import { MenuType } from "@/api/menus";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

// 下拉里一次展示的根菜单数量；更多时用搜索。
const ROOT_LIMIT = 50;
const SEARCH_LIMIT = 20;

interface MenuParentSelectProps {
  /** 当前上级菜单 ID，0 表示顶级菜单。 */
  value: number;
  /** 正在编辑的菜单 ID，用于排除自身与全部下级，避免形成环。 */
  currentMenuId?: number;
  disabled?: boolean;
  onChange: (parentID: number) => void;
}

interface ParentOption {
  id: number;
  name: string;
  path: string;
}

/**
 * 上级菜单选择器。
 *
 * 只加载根层或搜索结果，不再依赖 /menus/options 的全量菜单树；
 * 搜索走服务端，编辑时排除当前菜单及其全部下级。
 */
export function MenuParentSelect({
  value,
  currentMenuId,
  disabled,
  onChange,
}: MenuParentSelectProps) {
  const [open, setOpen] = useState(false);
  const [keyword, setKeyword] = useState("");
  const [debounced, setDebounced] = useState("");
  const [selected, setSelected] = useState<{ id: number; name: string } | null>(null);
  const wrapperRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(keyword.trim()), 250);
    return () => window.clearTimeout(timer);
  }, [keyword]);

  // 点击外部关闭下拉。
  useEffect(() => {
    if (!open) return;
    const handlePointerDown = (event: MouseEvent) => {
      if (!wrapperRef.current?.contains(event.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handlePointerDown);
    return () => document.removeEventListener("mousedown", handlePointerDown);
  }, [open]);

  // 回填当前上级名称：编辑深层菜单时也能直接显示父级名，而不是一串 ID。
  const detailQuery = useQuery({
    queryKey: ["menus", "detail", value],
    queryFn: () => getMenu(value),
    enabled: value > 0,
    staleTime: 60_000,
  });
  // 编辑时排除自身及全部下级，避免把父级设置成自己的子节点形成环。
  const descendantsQuery = useQuery({
    queryKey: ["menus", "descendants", currentMenuId ?? 0, 1],
    queryFn: () => listMenuDescendants(currentMenuId ?? 0, 1),
    enabled: Boolean(currentMenuId),
    staleTime: 60_000,
  });
  const excluded = useMemo(() => {
    const result = new Set<number>(descendantsQuery.data ?? []);
    if (currentMenuId) result.add(currentMenuId);
    return result;
  }, [descendantsQuery.data, currentMenuId]);

  // 默认只加载根层菜单；输入关键词后改为服务端搜索，避免加载全量树。
  const rootsQuery = useQuery({
    queryKey: ["menus", "children", 0, 1, ROOT_LIMIT],
    queryFn: () =>
      listMenuChildren({
        parentId: 0,
        size: ROOT_LIMIT,
        status: 1,
        type: MenuType.Menu,
      }),
    enabled: open && debounced.length === 0,
    staleTime: 60_000,
  });

  const searchQuery = useQuery({
    queryKey: ["menus", "search", `parent:${debounced}`],
    queryFn: () => searchMenus(debounced, SEARCH_LIMIT),
    enabled: open && debounced.length > 0,
    staleTime: 30_000,
  });

  // 只有「菜单」类型能作为父级，按钮不作为父节点；编辑时再过滤自身与下级。
  const options = useMemo<ParentOption[]>(() => {
    if (debounced.length > 0) {
      return (searchQuery.data ?? [])
        .filter(
          (hit) =>
            hit.status === 1 &&
            hit.type === MenuType.Menu &&
            !excluded.has(hit.id)
        )
        .map((hit) => ({
          id: hit.id,
          name: hit.name,
          path:
            (hit.ancestors ?? []).length > 0
              ? (hit.ancestors ?? []).map((ancestor) => ancestor.name).join(" / ")
              : "顶级菜单",
        }));
    }
    return (rootsQuery.data?.list ?? [])
      .filter((menu) => !excluded.has(menu.id))
      .map((menu) => ({ id: menu.id, name: menu.name, path: "顶级菜单" }));
  }, [debounced, searchQuery.data, rootsQuery.data, excluded]);

  const descendantsPending = Boolean(currentMenuId) && descendantsQuery.isPending;
  const loading =
    descendantsPending ||
    (debounced.length > 0 ? searchQuery.isPending : rootsQuery.isPending);
  const failed = debounced.length > 0 ? searchQuery.isError : rootsQuery.isError;
  const truncated =
    debounced.length === 0 &&
    (rootsQuery.data?.total ?? 0) > (rootsQuery.data?.list ?? []).length;

  // 优先使用刚选中的名称，其次使用详情查询回填，避免显示闪烁。
  const label =
    value === 0
      ? "顶级菜单"
      : selected?.id === value
        ? selected.name
        : detailQuery.data?.name ?? "";

  const select = (id: number, name: string) => {
    setSelected({ id, name });
    onChange(id);
    setOpen(false);
    setKeyword("");
  };

  return (
    <div
      className="relative"
      ref={wrapperRef}
      onKeyDown={(event) => {
        if (event.key === "Escape") setOpen(false);
      }}
    >
      <Button
        type="button"
        variant="outline"
        className="w-full justify-between"
        disabled={disabled}
        aria-expanded={open}
        aria-haspopup="listbox"
        onClick={() => setOpen((current) => !current)}
      >
        <span className={cn("truncate", !label && "text-muted-foreground")}>
          {label || "选择上级菜单"}
        </span>
        {value > 0 && detailQuery.isPending ? (
          <Loader2 className="size-3.5 animate-spin" />
        ) : (
          <ChevronDown className="size-4 opacity-50" />
        )}
      </Button>

      {open ? (
        <div className="bg-popover absolute z-50 mt-1 w-full rounded-md border shadow-md">
          <div className="p-2">
            <div className="relative">
              <Search className="text-muted-foreground absolute top-1/2 left-3 size-4 -translate-y-1/2" />
              <Input
                value={keyword}
                onChange={(event) => setKeyword(event.target.value)}
                placeholder="搜索名称、权限码或路径"
                aria-label="搜索上级菜单"
                className="pl-9"
                autoFocus
              />
            </div>
          </div>

          <div className="max-h-56 overflow-y-auto p-1" role="listbox">
            {debounced.length === 0 ? (
              <button
                type="button"
                role="option"
                aria-selected={value === 0}
                className={cn(
                  "hover:bg-accent w-full rounded px-2 py-1.5 text-left text-sm",
                  value === 0 && "bg-accent"
                )}
                onClick={() => select(0, "顶级菜单")}
              >
                顶级菜单
              </button>
            ) : null}

            {loading ? (
              <p className="text-muted-foreground flex items-center gap-2 px-2 py-1.5 text-xs">
                <Loader2 className="size-3 animate-spin" />
                加载中...
              </p>
            ) : failed ? (
              <p className="text-muted-foreground px-2 py-1.5 text-xs">
                加载失败，请稍后重试。
              </p>
            ) : options.length === 0 ? (
              <p className="text-muted-foreground px-2 py-1.5 text-xs">
                没有匹配的菜单。
              </p>
            ) : (
              options.map((option) => (
                <button
                  key={option.id}
                  type="button"
                  role="option"
                  aria-selected={option.id === value}
                  className={cn(
                    "hover:bg-accent w-full rounded px-2 py-1.5 text-left",
                    option.id === value && "bg-accent"
                  )}
                  onClick={() => select(option.id, option.name)}
                >
                  <span className="block truncate text-sm">{option.name}</span>
                  <span className="text-muted-foreground block truncate text-xs">
                    {option.path}
                  </span>
                </button>
              ))
            )}

            {truncated ? (
              <p className="text-muted-foreground px-2 pt-1 text-xs">
                仅显示前 {(rootsQuery.data?.list ?? []).length} 项，请输入关键词搜索。
              </p>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}
