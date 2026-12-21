"use client";

import { useCallback, useMemo, useState } from "react";
import { ChevronDown, Circle, FolderTree } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { normalizeAppPath } from "@/lib/app-path";

import type { MenuNode } from "@/api/auth";
import { SearchInput } from "@/components/common/search-input";
import { isMenuActive } from "@/lib/menu";
import { cn } from "@/lib/utils";
import { ROUTES, groupIcon, menuIcon } from "@/types/route";

const GROUP_STATE_KEY = "ten-admin-expanded-menus";

function iconFor(menu: MenuNode) {
  const Icon = menuIcon(menu.icon, menu.path) ?? Circle;
  return <Icon className="size-4 shrink-0" />;
}

function groupIconFor(menu: MenuNode, children: MenuNode[]) {
  const Icon =
    menuIcon(menu.icon, menu.path) ??
    groupIcon(menu.path) ??
    menuIcon(children[0]?.icon, children[0]?.path ?? "") ??
    FolderTree;
  return <Icon className="size-4 shrink-0" />;
}

function readGroupOverrides(): Record<string, boolean> {
  if (typeof window === "undefined") return {};
  try {
    const raw = window.localStorage.getItem(GROUP_STATE_KEY);
    const parsed: unknown = raw ? JSON.parse(raw) : {};
    // 兼容旧版本的数组格式：数组中的分组视为显式展开。
    if (Array.isArray(parsed)) {
      const result: Record<string, boolean> = {};
      for (const item of parsed) {
        if (typeof item === "string") result[item] = true;
      }
      return result;
    }
    if (parsed && typeof parsed === "object") {
      const result: Record<string, boolean> = {};
      for (const [key, value] of Object.entries(parsed)) {
        if (typeof value === "boolean") result[key] = value;
      }
      return result;
    }
    return {};
  } catch {
    return {};
  }
}

interface MenuSearchItem {
  menu: MenuNode;
  group: string;
  searchText: string;
}

function collectSearchItems(menus: MenuNode[], ancestors: string[] = []): MenuSearchItem[] {
  return menus.flatMap((menu) => {
    if (menu.status !== 1 || menu.hidden) return [];
    const nextAncestors = [...ancestors, menu.name];
    const children = (menu.children ?? []).filter(
      (child) => child.status === 1 && !child.hidden
    );
    if (children.length > 0) {
      return collectSearchItems(children, nextAncestors);
    }
    if (!menu.path) return [];
    return [{
      menu,
      group: ancestors.join(" / "),
      searchText: [...nextAncestors, menu.path].join(" ").toLowerCase(),
    }];
  });
}

interface SidebarNavProps {
  menus: MenuNode[];
  onNavigate?: () => void;
}

/** 左侧菜单导航。 */
export function SidebarNav({ menus, onNavigate }: SidebarNavProps) {
  const pathname = normalizeAppPath(usePathname());
  const [query, setQuery] = useState("");
  // 显式展开/收起覆盖自动状态；默认只展开当前页面所在分组。
  const [groupOverrides, setGroupOverrides] =
    useState<Record<string, boolean>>(readGroupOverrides);

  const toggleGroup = useCallback((key: string, open: boolean) => {
    setGroupOverrides((current) => {
      const next = { ...current, [key]: !open };
      try {
        window.localStorage.setItem(GROUP_STATE_KEY, JSON.stringify(next));
      } catch {
        // localStorage 不可用时只保留当前会话状态。
      }
      return next;
    });
  }, []);

  const searchItems = useMemo(() => collectSearchItems(menus), [menus]);
  const normalizedQuery = query.trim().toLowerCase();
  const searchResults = normalizedQuery
    ? searchItems.filter((item) => item.searchText.includes(normalizedQuery))
    : [];

  const dashboard = menus
    .flatMap((menu) => [menu, ...(menu.children ?? [])])
    .find((menu) => menu.path === ROUTES.dashboard);

  return (
    <div className="space-y-4">
      <SearchInput
        value={query}
        onChange={(event) => setQuery(event.target.value)}
        placeholder="搜索菜单"
        aria-label="搜索菜单"
      />

      {normalizedQuery ? (
        <div className="space-y-1">
          <p className="text-muted-foreground px-3 py-1 text-xs">
            {searchResults.length > 0 ? `找到 ${searchResults.length} 个菜单` : "没有匹配的菜单"}
          </p>
          {searchResults.map((item) => (
            <Link
              key={item.menu.id}
              href={item.menu.path}
              onClick={() => {
                setQuery("");
                onNavigate?.();
              }}
              className={cn(
                "hover:bg-accent/70 hover:text-accent-foreground flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-all",
                isMenuActive(pathname, item.menu.path)
                  ? "bg-primary/10 text-primary shadow-primary/10 font-medium shadow-xs ring-1 ring-primary/15 ring-inset"
                  : "text-muted-foreground"
              )}
            >
              {iconFor(item.menu)}
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">{item.menu.name}</span>
                {item.group ? (
                  <span className="text-muted-foreground block truncate text-[11px]">
                    {item.group}
                  </span>
                ) : null}
              </span>
            </Link>
          ))}
        </div>
      ) : (
        <nav className="flex flex-col gap-5">
          {dashboard && (
            <div className="space-y-1">
              <p className="text-muted-foreground/80 px-3 py-1 text-[11px] font-medium">
                概览
              </p>
              <SidebarLink
                menu={dashboard}
                pathname={pathname}
                onNavigate={onNavigate}
              />
            </div>
          )}

          {menus.map((menu) => {
            if (menu.path === ROUTES.dashboard) return null;
            const children = (menu.children ?? []).filter(
              (child) =>
                Boolean(child.path) &&
                child.path !== ROUTES.dashboard &&
                child.status === 1 &&
                !child.hidden
            );

            if (children.length === 0 && (menu.children?.length ?? 0) > 0) {
              // 动态分组可能没有任何可见子菜单，此时不展示空分组。
              return null;
            }

            if (children.length > 0) {
              const groupKey = String(menu.id);
              const groupHasActive = children.some((child) =>
                isMenuActive(pathname, child.path)
              );
              const open = groupOverrides[groupKey] ?? groupHasActive;

              return (
                <div key={menu.id} className="space-y-1">
                  <button
                    type="button"
                    className={cn(
                      "hover:bg-accent/60 flex w-full items-center justify-between rounded-lg px-3 py-2 text-sm font-semibold transition-colors",
                      groupHasActive ? "text-foreground" : "text-foreground/80"
                    )}
                    aria-expanded={open}
                    onClick={() => toggleGroup(groupKey, open)}
                  >
                    <span className="flex min-w-0 items-center gap-2.5">
                      {groupIconFor(menu, children)}
                      <span className="truncate">{menu.name}</span>
                    </span>
                    <ChevronDown
                      className={cn(
                        "size-3.5 shrink-0 transition-transform",
                        !open && "-rotate-90"
                      )}
                    />
                  </button>
                  {open ? (
                    <div className="border-border/70 ml-3 space-y-1 border-l pl-2">
                      {children.map((child) => (
                        <SidebarLink
                          key={child.id}
                          menu={child}
                          pathname={pathname}
                          onNavigate={onNavigate}
                        />
                      ))}
                    </div>
                  ) : null}
                </div>
              );
            }

            if (!menu.path || menu.status !== 1 || menu.hidden) return null;
            return (
              <SidebarLink
                key={menu.id}
                menu={menu}
                pathname={pathname}
                onNavigate={onNavigate}
              />
            );
          })}
        </nav>
      )}
    </div>
  );
}

function SidebarLink({
  menu,
  pathname,
  onNavigate,
}: {
  menu: MenuNode;
  pathname: string;
  onNavigate?: () => void;
}) {
  const active = isMenuActive(pathname, menu.path);

  return (
    <Link
      href={menu.path}
      onClick={onNavigate}
      aria-current={active ? "page" : undefined}
      className={cn(
        "group relative flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-all",
        active
          ? "bg-primary/10 text-primary shadow-primary/10 font-semibold shadow-xs ring-1 ring-primary/15 ring-inset"
          : "text-muted-foreground hover:bg-accent/70 hover:text-accent-foreground font-medium"
      )}
    >
      {iconFor(menu)}
      <span className="truncate">{menu.name}</span>
    </Link>
  );
}
