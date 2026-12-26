"use client";

import { useCallback, useMemo, useState } from "react";
import { ChevronDown } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { normalizeAppPath } from "@/lib/app-path";

import { SearchInput } from "@/components/common/search-input";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { isNavActive, ROUTES, type NavNode } from "@/lib/nav";
import { cn } from "@/lib/utils";

const GROUP_STATE_KEY = "ten-admin-expanded-menus";

function iconFor(menu: NavNode) {
  const Icon = menu.icon;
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

interface NavSearchItem {
  node: NavNode;
  group: string;
  searchText: string;
}

function collectSearchItems(nodes: NavNode[], ancestors: string[] = []): NavSearchItem[] {
  return nodes.flatMap((node) => {
    if (node.hidden) return [];
    const nextAncestors = [...ancestors, node.name];
    const children = (node.children ?? []).filter((child) => !child.hidden);
    if (children.length > 0) {
      return collectSearchItems(children, nextAncestors);
    }
    if (!node.path) return [];
    return [{
      node,
      group: ancestors.join(" / "),
      searchText: [...nextAncestors, node.path].join(" ").toLowerCase(),
    }];
  });
}

interface SidebarNavProps {
  nodes: NavNode[];
  onNavigate?: () => void;
  /** 折叠为仅图标模式。 */
  collapsed?: boolean;
}

/** 左侧导航。 */
export function SidebarNav({ nodes, onNavigate, collapsed = false }: SidebarNavProps) {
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

  const searchItems = useMemo(() => collectSearchItems(nodes), [nodes]);
  const normalizedQuery = query.trim().toLowerCase();
  const searchResults = normalizedQuery
    ? searchItems.filter((item) => item.searchText.includes(normalizedQuery))
    : [];

  const dashboard = nodes
    .flatMap((node) => [node, ...(node.children ?? [])])
    .find((node) => node.path === ROUTES.dashboard);

  return (
    <div className={cn(collapsed ? "space-y-0" : "space-y-4")}>
      {collapsed ? null : (
        <SearchInput
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="搜索导航"
          aria-label="搜索导航"
        />
      )}

      {!collapsed && normalizedQuery ? (
        <div className="space-y-1">
          <p className="text-muted-foreground px-3 py-1 text-xs">
            {searchResults.length > 0 ? `找到 ${searchResults.length} 个页面` : "没有匹配的页面"}
          </p>
          {searchResults.map((item) => {
            const active = isNavActive(pathname, item.node.path);
            return (
              <Link
                key={item.node.id}
                href={item.node.path}
                onClick={() => {
                  setQuery("");
                  onNavigate?.();
                }}
                className={cn(
                  "flex items-center gap-3 rounded-xl px-3 py-2 text-sm transition-all",
                  active
                    ? "brand-gradient font-medium text-white shadow-md shadow-blue-600/25"
                    : "text-muted-foreground hover:bg-primary/10 hover:text-primary"
                )}
              >
                {iconFor(item.node)}
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-medium">{item.node.name}</span>
                  {item.group ? (
                    <span
                      className={cn(
                        "block truncate text-[11px]",
                        active ? "text-white/75" : "text-muted-foreground"
                      )}
                    >
                      {item.group}
                    </span>
                  ) : null}
                </span>
              </Link>
            );
          })}
        </div>
      ) : (
        <nav className={cn(collapsed ? "flex flex-col items-center gap-1.5" : "flex flex-col gap-5")}>
          {dashboard &&
            (collapsed ? (
              <SidebarLink
                node={dashboard}
                pathname={pathname}
                onNavigate={onNavigate}
                collapsed
              />
            ) : (
              <div className="space-y-1">
                <p className="text-muted-foreground/80 px-3 py-1 text-[11px] font-medium">
                  概览
                </p>
                <SidebarLink
                  node={dashboard}
                  pathname={pathname}
                  onNavigate={onNavigate}
                />
              </div>
            ))}

          {nodes.map((node) => {
            if (node.path === ROUTES.dashboard) return null;
            const children = (node.children ?? []).filter(
              (child) =>
                Boolean(child.path) &&
                child.path !== ROUTES.dashboard &&
                !child.hidden
            );

            if (children.length === 0 && (node.children?.length ?? 0) > 0) {
              // 分组可能没有任何可见页面，此时不展示空分组。
              return null;
            }

            if (children.length > 0) {
              const groupKey = node.id;
              const groupHasActive = children.some((child) =>
                isNavActive(pathname, child.path)
              );

              if (collapsed) {
                // 折叠态分组以图标展示，悬停/点击弹出子页面列表。
                return (
                  <DropdownMenu key={node.id}>
                    <DropdownMenuTrigger asChild>
                      <button
                        type="button"
                        title={node.name}
                        aria-label={node.name}
                        className={cn(
                          "flex size-10 items-center justify-center rounded-lg transition-colors",
                          groupHasActive
                            ? "brand-gradient text-white shadow-md shadow-blue-600/25"
                            : "text-muted-foreground hover:bg-primary/10 hover:text-primary"
                        )}
                      >
                        {iconFor(node)}
                      </button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent side="right" align="start" sideOffset={8} className="min-w-44">
                      <DropdownMenuLabel className="text-muted-foreground text-xs font-medium">
                        {node.name}
                      </DropdownMenuLabel>
                      {children.map((child) => {
                        const active = isNavActive(pathname, child.path);
                        return (
                          <DropdownMenuItem key={child.id} asChild>
                            <Link
                              href={child.path}
                              onClick={onNavigate}
                              aria-current={active ? "page" : undefined}
                              className={cn(active && "text-primary font-medium")}
                            >
                              {iconFor(child)}
                              <span className="truncate">{child.name}</span>
                            </Link>
                          </DropdownMenuItem>
                        );
                      })}
                    </DropdownMenuContent>
                  </DropdownMenu>
                );
              }

              const open = groupOverrides[groupKey] ?? groupHasActive;

              return (
                <div key={node.id} className="space-y-1">
                  <button
                    type="button"
                    className={cn(
                      "flex w-full items-center justify-between rounded-xl px-3 py-2 text-sm font-semibold transition-colors",
                      groupHasActive
                        ? "bg-primary/[0.08] text-primary"
                        : "text-foreground/75 hover:bg-primary/[0.06] hover:text-foreground"
                    )}
                    aria-expanded={open}
                    onClick={() => toggleGroup(groupKey, open)}
                  >
                    <span className="flex min-w-0 items-center gap-2.5">
                      {iconFor(node)}
                      <span className="truncate">{node.name}</span>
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
                          node={child}
                          pathname={pathname}
                          onNavigate={onNavigate}
                        />
                      ))}
                    </div>
                  ) : null}
                </div>
              );
            }

            if (!node.path || node.hidden) return null;
            return (
              <SidebarLink
                key={node.id}
                node={node}
                pathname={pathname}
                onNavigate={onNavigate}
                collapsed={collapsed}
              />
            );
          })}
        </nav>
      )}
    </div>
  );
}

function SidebarLink({
  node,
  pathname,
  onNavigate,
  collapsed = false,
}: {
  node: NavNode;
  pathname: string;
  onNavigate?: () => void;
  collapsed?: boolean;
}) {
  const active = isNavActive(pathname, node.path);

  return (
    <Link
      href={node.path}
      onClick={onNavigate}
      title={collapsed ? node.name : undefined}
      aria-label={collapsed ? node.name : undefined}
      aria-current={active ? "page" : undefined}
      className={cn(
        "group relative flex items-center rounded-xl text-sm transition-all",
        collapsed ? "size-10 justify-center" : "gap-3 px-3 py-2",
        active
          ? "brand-gradient font-semibold text-white shadow-md shadow-blue-600/25"
          : "text-muted-foreground hover:bg-primary/10 hover:text-primary font-medium"
      )}
    >
      {iconFor(node)}
      {collapsed ? null : <span className="truncate">{node.name}</span>}
    </Link>
  );
}
