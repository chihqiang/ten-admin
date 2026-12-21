"use client";

import { useEffect, useState } from "react";
import { usePathname } from "next/navigation";

import { normalizeAppPath } from "@/lib/app-path";
import { useRouter } from "nextjs-toploader/app";
import { ArrowLeft, ArrowRight, X, XCircle } from "lucide-react";

import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu";
import { findMenu } from "@/lib/menu";
import { ROUTES, routeTitle } from "@/types/route";
import { cn } from "@/lib/utils";
import { useAuthStore } from "@/lib/stores";

interface RouteTab {
  path: string;
  title: string;
}

const MAX_TABS = 12;

/** 已打开页面的标签栏。 */
export function RouteTabs() {
  const pathname = normalizeAppPath(usePathname());
  const router = useRouter();
  const menus = useAuthStore((state) => state.menus);
  const [tabs, setTabs] = useState<RouteTab[]>([
    { path: ROUTES.dashboard, title: routeTitle(ROUTES.dashboard) ?? "仪表盘" },
  ]);

  // 当前路由变化时补一个标签：标题优先取菜单名，其次取路由元数据/路径末段。
  // 超过上限时保留仪表盘并淘汰最旧的标签。
  useEffect(() => {
    // 根路径只是跳转到仪表盘的中转页，不应生成「首页」标签。
    if (!pathname || pathname === ROUTES.home) return;
    const menu = findMenu(menus, pathname);
    const title =
      menu?.name ??
      routeTitle(pathname) ??
      pathname.split("/").filter(Boolean).at(-1) ??
      "页面";

    const timer = window.setTimeout(() => {
      setTabs((current) => {
        const existing = current.find((tab) => tab.path === pathname);
        if (existing) {
          if (existing.title === title) return current;
          return current.map((tab) =>
            tab.path === pathname ? { ...tab, title } : tab
          );
        }
        const next = [...current, { path: pathname, title }];
        if (next.length <= MAX_TABS) return next;
        const dashboard = next.find((tab) => tab.path === ROUTES.dashboard);
        const others = next.filter((tab) => tab.path !== ROUTES.dashboard);
        return dashboard
          ? [dashboard, ...others.slice(-(MAX_TABS - 1))]
          : others.slice(-MAX_TABS);
      });
    }, 0);

    return () => window.clearTimeout(timer);
  }, [pathname, menus]);

  const closeTab = (path: string) => {
    const index = tabs.findIndex((tab) => tab.path === path);
    if (index === -1) return;
    const next = tabs.filter((tab) => tab.path !== path);
    setTabs(next);

    if (path === pathname) {
      const target = next[index] ?? next[index - 1] ?? { path: ROUTES.dashboard };
      router.push(target.path);
    }
  };

  const closeOthers = (path: string) => {
    const target = tabs.find((tab) => tab.path === path);
    if (!target) return;
    const next = tabs.filter(
      (tab) => tab.path === ROUTES.dashboard || tab.path === path
    );
    setTabs(next);
    if (pathname !== path) router.push(path);
  };

  // 关闭左侧/右侧会保留仪表盘标签；如果当前页被关掉则跳到边界标签。
  const closeLeft = (index: number) => {
    const target = tabs[index];
    if (!target) return;
    const next = tabs.filter(
      (tab, currentIndex) =>
        currentIndex >= index || tab.path === ROUTES.dashboard
    );
    setTabs(next);
    if (!next.some((tab) => tab.path === pathname)) {
      router.push(target.path);
    }
  };

  const closeRight = (index: number) => {
    const target = tabs[index];
    if (!target) return;
    const next = tabs.filter(
      (tab, currentIndex) =>
        currentIndex <= index || tab.path === ROUTES.dashboard
    );
    setTabs(next);
    if (!next.some((tab) => tab.path === pathname)) {
      router.push(target.path);
    }
  };

  if (tabs.length === 0) return null;

  return (
    <div
      className="flex items-center gap-1.5 overflow-x-auto [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
      role="tablist"
      aria-label="已打开页面"
    >
      {tabs.map((tab, index) => {
        const active = tab.path === pathname;
        const closable = tab.path !== ROUTES.dashboard;
        const hasOtherTabs = tabs.some(
          (item, itemIndex) =>
            itemIndex !== index && item.path !== ROUTES.dashboard
        );
        const hasLeftTabs = tabs
          .slice(0, index)
          .some((item) => item.path !== ROUTES.dashboard);
        const hasRightTabs = tabs
          .slice(index + 1)
          .some((item) => item.path !== ROUTES.dashboard);

        return (
          <ContextMenu key={tab.path}>
            <ContextMenuTrigger asChild>
          <div
            className={cn(
              "group flex h-8 shrink-0 items-center rounded-lg border text-sm transition-all",
              active
                ? "border-primary/20 bg-primary/10 text-primary shadow-primary/10 font-medium shadow-xs"
                : "border-transparent text-muted-foreground hover:bg-accent/70 hover:text-accent-foreground"
            )}
          >
            <button
              type="button"
              role="tab"
              aria-selected={active}
              className="max-w-44 truncate py-1 pr-1 pl-3"
              onClick={() => router.push(tab.path)}
            >
              {tab.title}
            </button>
            {closable ? (
              <button
                type="button"
                className={cn(
                  "mr-1 rounded p-1 transition-opacity",
                  active
                    ? "text-primary/70 hover:bg-primary/15 hover:text-primary"
                    : "opacity-0 hover:bg-black/10 focus-visible:opacity-100 group-hover:opacity-100 dark:hover:bg-white/10"
                )}
                aria-label={`关闭 ${tab.title}`}
                onClick={() => closeTab(tab.path)}
              >
                <X className="size-3.5" />
              </button>
            ) : null}
          </div>
            </ContextMenuTrigger>
            <ContextMenuContent className="w-44">
              <ContextMenuItem
                disabled={!closable}
                onSelect={() => closeTab(tab.path)}
              >
                <X className="size-4" />
                关闭
              </ContextMenuItem>
              <ContextMenuItem
                disabled={!hasOtherTabs}
                onSelect={() => closeOthers(tab.path)}
              >
                <XCircle className="size-4" />
                关闭其他
              </ContextMenuItem>
              <ContextMenuSeparator />
              <ContextMenuItem
                disabled={!hasLeftTabs}
                onSelect={() => closeLeft(index)}
              >
                <ArrowLeft className="size-4" />
                关闭左侧所有
              </ContextMenuItem>
              <ContextMenuItem
                disabled={!hasRightTabs}
                onSelect={() => closeRight(index)}
              >
                <ArrowRight className="size-4" />
                关闭右侧所有
              </ContextMenuItem>
            </ContextMenuContent>
          </ContextMenu>
        );
      })}
    </div>
  );
}
