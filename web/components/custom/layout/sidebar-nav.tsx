"use client";

import { useCallback, useMemo, useSyncExternalStore } from "react";
import { ChevronDown } from "lucide-react";
import Link from "next/link";

import { isNavActive, type NavNode } from "@/lib/nav";
import { cn } from "@/lib/utils";

const GROUP_STATE_KEY = "ten-admin-expanded-menus";
const GROUP_STATE_EVENT = "ten-admin-group-state";

function parseGroupOverrides(raw: string): Record<string, boolean> {
  if (!raw) return {};
  try {
    const parsed: unknown = JSON.parse(raw);
    if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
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

function subscribeGroupState(onChange: () => void) {
  window.addEventListener("storage", onChange);
  window.addEventListener(GROUP_STATE_EVENT, onChange);
  return () => {
    window.removeEventListener("storage", onChange);
    window.removeEventListener(GROUP_STATE_EVENT, onChange);
  };
}

let memoryState = "";

function getGroupStateSnapshot(): string {
  try {
    return window.localStorage.getItem(GROUP_STATE_KEY) ?? memoryState;
  } catch {
    return memoryState;
  }
}

function getGroupServerSnapshot(): string {
  return "";
}

function writeGroupState(raw: string) {
  memoryState = raw;
  try {
    window.localStorage.setItem(GROUP_STATE_KEY, raw);
  } catch {
    // localStorage 不可用时降级为内存状态。
  }
  window.dispatchEvent(new Event(GROUP_STATE_EVENT));
}

interface SidebarPanelProps {
  title: string;
  groups: NavNode[];
  pathname: string;
  onNavigate?: () => void;
}

/** 二级侧栏面板：列出当前主段下的导航分组与页面。 */
export function SidebarPanel({ title, groups, pathname, onNavigate }: SidebarPanelProps) {
  // 显式展开/收起覆盖自动状态；默认只展开当前页面所在分组。
  const rawState = useSyncExternalStore(
    subscribeGroupState,
    getGroupStateSnapshot,
    getGroupServerSnapshot
  );
  const groupOverrides = useMemo(() => parseGroupOverrides(rawState), [rawState]);

  const toggleGroup = useCallback(
    (key: string, open: boolean) => {
      writeGroupState(JSON.stringify({ ...groupOverrides, [key]: !open }));
    },
    [groupOverrides]
  );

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
          const toggleable = groups.length > 1;
          const containsActive = pages.some((page) => isNavActive(pathname, page.path));
          const expanded = toggleable
            ? (groupOverrides[group.id] ?? containsActive)
            : true;
          const GroupIcon = group.icon;
          return (
            <div key={group.id} className="space-y-0.5">
              {toggleable ? (
                <button
                  type="button"
                  aria-expanded={expanded}
                  onClick={() => toggleGroup(group.id, expanded)}
                  className="text-muted-foreground hover:bg-foreground/5 hover:text-foreground flex w-full cursor-pointer items-center gap-2 rounded-lg px-2.5 py-2 text-left text-xs font-medium transition-colors outline-none focus-visible:ring-2 focus-visible:ring-sidebar-ring"
                >
                  <GroupIcon className="size-3.5 shrink-0" />
                  <span className="flex-1 truncate">{group.name}</span>
                  <ChevronDown
                    className={cn(
                      "size-3.5 shrink-0 transition-transform",
                      !expanded && "-rotate-90"
                    )}
                  />
                </button>
              ) : null}

              {expanded
                ? pages.map((page) => {
                    const active = isNavActive(pathname, page.path);
                    return (
                      <Link
                        key={page.id}
                        href={page.path}
                        onClick={onNavigate}
                        aria-current={active ? "page" : undefined}
                        title={page.name}
                        className={cn(
                          "focus-visible:ring-sidebar-ring relative flex min-h-9 items-center rounded-lg text-[13px] leading-5 transition-colors outline-none focus-visible:ring-2",
                          toggleable ? "pr-2.5 pl-8" : "px-2.5",
                          active
                            ? "bg-primary/10 text-primary font-medium"
                            : "text-sidebar-foreground/80 hover:bg-foreground/5 hover:text-foreground"
                        )}
                      >
                        {active ? (
                          <span
                            aria-hidden="true"
                            className="bg-primary absolute left-3.5 size-1.5 rounded-full"
                          />
                        ) : null}
                        <span className="truncate">{page.name}</span>
                      </Link>
                    );
                  })
                : null}
            </div>
          );
        })}
      </nav>
    </>
  );
}
