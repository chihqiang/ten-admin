"use client";

import { useCallback, useEffect, useRef, useState } from "react";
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
import { ROUTES, routeIcon, routeTitle } from "@/lib/nav";
import { cn } from "@/lib/utils";

interface RouteTab {
  path: string;
  title: string;
}

const MAX_TABS = 12;

/** 已打开页面的标签栏。 */
export function RouteTabs() {
  const pathname = normalizeAppPath(usePathname());
  const router = useRouter();
  const [tabs, setTabs] = useState<RouteTab[]>([
    { path: ROUTES.dashboard, title: routeTitle(ROUTES.dashboard) ?? "仪表盘" },
  ]);
  const scrollRef = useRef<HTMLDivElement>(null);
  const [scrollEdges, setScrollEdges] = useState({ left: false, right: false });

  // 根据滚动位置显示左右渐隐提示，避免标签超出时看不出还能滚动。
  const updateScrollEdges = useCallback(() => {
    const container = scrollRef.current;
    if (!container) return;
    const left = container.scrollLeft > 1;
    const right = container.scrollLeft + container.clientWidth < container.scrollWidth - 1;
    setScrollEdges((current) =>
      current.left === left && current.right === right ? current : { left, right }
    );
  }, []);

  useEffect(() => {
    const container = scrollRef.current;
    if (!container) return;
    updateScrollEdges();
    container.addEventListener("scroll", updateScrollEdges, { passive: true });
    const observer = new ResizeObserver(updateScrollEdges);
    observer.observe(container);
    return () => {
      container.removeEventListener("scroll", updateScrollEdges);
      observer.disconnect();
    };
  }, [updateScrollEdges]);

  useEffect(() => {
    updateScrollEdges();
  }, [tabs, updateScrollEdges]);

  // 路由变化后把当前激活标签滚动到可视区域内。
  useEffect(() => {
    const container = scrollRef.current;
    const active = container?.querySelector<HTMLElement>('[data-active="true"]');
    if (!container || !active) return;
    const left = active.offsetLeft;
    const right = left + active.offsetWidth;
    if (left < container.scrollLeft) {
      container.scrollTo({ left: Math.max(left - 8, 0), behavior: "smooth" });
    } else if (right > container.scrollLeft + container.clientWidth) {
      container.scrollTo({
        left: right - container.clientWidth + 8,
        behavior: "smooth",
      });
    }
  }, [pathname, tabs.length]);

  // 当前路由变化时补一个标签：标题取静态路由元数据，缺失时退化为路径末段。
  // 超过上限时保留仪表盘并淘汰最旧的标签。
  useEffect(() => {
    // 根路径只是跳转到仪表盘的中转页，不应生成「首页」标签。
    if (!pathname || pathname === ROUTES.home) return;
    const title =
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
  }, [pathname]);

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
    <div className="mx-3 flex shrink-0 items-center pt-3">
      <div className="relative min-w-0 flex-1">
        <div
          ref={scrollRef}
          className="flex items-center gap-1 overflow-x-auto [-ms-overflow-style:none] [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          role="tablist"
          aria-label="已打开页面"
        >
          {tabs.map((tab, index) => {
            const active = tab.path === pathname;
            const closable = tab.path !== ROUTES.dashboard;
            const Icon = routeIcon(tab.path);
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
                    data-active={active ? "true" : undefined}
                    className={cn(
                      "group flex h-8 shrink-0 items-center rounded-lg text-[13px] transition-colors",
                      active
                        ? "bg-primary/10 text-primary font-medium"
                        : "text-muted-foreground hover:bg-foreground/5 hover:text-foreground"
                    )}
                    onAuxClick={(event) => {
                      // 鼠标中键关闭标签，与浏览器标签行为一致。
                      if (event.button === 1 && closable) {
                        event.preventDefault();
                        closeTab(tab.path);
                      }
                    }}
                  >
                    <button
                      type="button"
                      role="tab"
                      title={tab.title}
                      aria-selected={active}
                      className="flex h-full cursor-pointer items-center gap-1.5 pr-1 pl-3"
                      onClick={() => router.push(tab.path)}
                    >
                      {Icon ? (
                        <Icon
                          className={cn(
                            "size-3.5 shrink-0",
                            active ? "text-primary" : "text-muted-foreground"
                          )}
                        />
                      ) : null}
                      <span className="max-w-36 truncate">{tab.title}</span>
                    </button>
                    {closable ? (
                      <button
                        type="button"
                        className={cn(
                          "mr-1 grid size-5 cursor-pointer place-items-center rounded-sm transition-colors",
                          active
                            ? "opacity-70 hover:bg-primary/15 hover:opacity-100"
                            : "opacity-60 hover:bg-foreground/10 hover:opacity-100"
                        )}
                        aria-label={`关闭 ${tab.title}`}
                        title={`关闭 ${tab.title}`}
                        onClick={() => closeTab(tab.path)}
                      >
                        <X className="size-3" />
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

        {scrollEdges.left ? (
          <div
            aria-hidden
            className="from-background pointer-events-none absolute inset-y-0 left-0 w-8 bg-gradient-to-r to-transparent"
          />
        ) : null}
        {scrollEdges.right ? (
          <div
            aria-hidden
            className="from-background pointer-events-none absolute inset-y-0 right-0 w-8 bg-gradient-to-l to-transparent"
          />
        ) : null}
      </div>
    </div>
  );
}
