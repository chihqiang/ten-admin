"use client";

import Link from "next/link";

import { isNavActive, type NavNode } from "@/lib/nav";
import { cn } from "@/lib/utils";

interface SidebarPanelProps {
  title: string;
  groups: NavNode[];
  pathname: string;
  onNavigate?: () => void;
}

/** 二级侧栏面板：列出当前主段下的导航分组与页面。 */
export function SidebarPanel({ title, groups, pathname, onNavigate }: SidebarPanelProps) {
  return (
    <>
      <div className="flex h-14 shrink-0 items-center px-4">
        <h2 className="truncate font-semibold text-foreground">{title}</h2>
      </div>

      <nav
        aria-label={title}
        className="min-h-0 flex-1 space-y-0.5 overflow-y-auto overscroll-contain px-2 pb-3 [scrollbar-width:thin]"
      >
        {groups.length === 0 ? (
          <p className="text-muted-foreground px-2 py-2 text-sm">当前账号仅可访问控制台</p>
        ) : null}

        {groups.map((group) => {
          const pages = (group.children ?? []).filter(
            (child) => Boolean(child.path) && !child.hidden
          );
          return (
            <div key={group.id} className="space-y-0.5">
              {groups.length > 1 ? (
                <h3 className="text-muted-foreground px-2.5 py-2 text-xs font-medium">
                  {group.name}
                </h3>
              ) : null}

              {pages.map((page) => {
                const active = isNavActive(pathname, page.path);
                const Icon = page.icon;
                return (
                  <Link
                    key={page.id}
                    href={page.path}
                    onClick={onNavigate}
                    aria-current={active ? "page" : undefined}
                    title={page.name}
                    className={cn(
                      "focus-visible:ring-sidebar-ring flex min-h-10 items-center gap-2.5 rounded-lg px-2.5 text-sm transition-colors outline-none focus-visible:ring-2",
                      active
                        ? "bg-primary/10 text-primary font-medium"
                        : "text-sidebar-foreground/80 hover:bg-foreground/5 hover:text-foreground"
                    )}
                  >
                    <Icon
                      className={cn(
                        "size-4 shrink-0",
                        active ? "text-primary" : "text-muted-foreground"
                      )}
                    />
                    <span className="truncate">{page.name}</span>
                  </Link>
                );
              })}
            </div>
          );
        })}
      </nav>
    </>
  );
}
