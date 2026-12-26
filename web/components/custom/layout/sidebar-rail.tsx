"use client";

import Link from "next/link";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { isNavActive, type NavNode, type NavSectionEntry } from "@/lib/nav";
import { cn } from "@/lib/utils";

const railButton =
  "relative flex min-h-14 w-full shrink-0 cursor-pointer flex-col items-center justify-center gap-1 rounded-xl px-1 text-xs font-medium transition-colors outline-none focus-visible:ring-2 focus-visible:ring-sidebar-ring";
const idleButton = "text-sidebar-foreground/75 hover:bg-foreground/5 hover:text-foreground";
const selectedButton = "bg-primary/10 font-semibold text-primary";

interface SidebarRailProps {
  sections: NavSectionEntry[];
  activeSectionKey?: string;
  dashboard?: NavNode;
  pathname: string;
  collapsed?: boolean;
  onSelectSection: (key: string) => void;
  onNavigate?: () => void;
  onToggleCollapse?: () => void;
}

/** 一级导航 Rail：概览、主段切换与侧栏折叠按钮。 */
export function SidebarRail({
  sections,
  activeSectionKey,
  dashboard,
  pathname,
  collapsed = false,
  onSelectSection,
  onNavigate,
  onToggleCollapse,
}: SidebarRailProps) {
  return (
    <div className="flex w-[4.5rem] shrink-0 flex-col">
      <nav
        aria-label="主导航"
        className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto overscroll-contain px-2 py-1 [scrollbar-width:thin]"
      >
        {dashboard ? (
          <Link
            href={dashboard.path}
            onClick={onNavigate}
            aria-current={isNavActive(pathname, dashboard.path) ? "page" : undefined}
            className={cn(
              railButton,
              idleButton,
              "aria-[current=page]:text-primary aria-[current=page]:font-semibold"
            )}
          >
            <dashboard.icon className="size-5" />
            <span>概览</span>
          </Link>
        ) : null}

        {sections.map(({ section, groups }) => {
          const Icon = section.icon;
          const active = section.key === activeSectionKey;
          const buttonClass = cn(railButton, active ? selectedButton : idleButton);

          if (collapsed) {
            // 折叠态点击主段图标弹出该主段下的页面列表。
            return (
              <DropdownMenu key={section.key}>
                <DropdownMenuTrigger asChild>
                  <button
                    type="button"
                    aria-label={section.label}
                    title={section.label}
                    className={buttonClass}
                  >
                    <Icon className="size-5" />
                    <span>{section.label}</span>
                  </button>
                </DropdownMenuTrigger>
                <DropdownMenuContent side="right" align="start" sideOffset={8} className="min-w-48">
                  {groups.map((group) => (
                    <div key={group.id} className="space-y-0.5">
                      {groups.length > 1 ? (
                        <DropdownMenuLabel className="text-muted-foreground text-xs font-medium">
                          {group.name}
                        </DropdownMenuLabel>
                      ) : null}
                      {(group.children ?? []).map((page) => {
                        const pageActive = isNavActive(pathname, page.path);
                        const PageIcon = page.icon;
                        return (
                          <DropdownMenuItem key={page.id} asChild>
                            <Link
                              href={page.path}
                              onClick={onNavigate}
                              aria-current={pageActive ? "page" : undefined}
                              className={cn(pageActive && "text-primary font-medium")}
                            >
                              <PageIcon className="size-4" />
                              <span className="truncate">{page.name}</span>
                            </Link>
                          </DropdownMenuItem>
                        );
                      })}
                    </div>
                  ))}
                </DropdownMenuContent>
              </DropdownMenu>
            );
          }

          return (
            <button
              key={section.key}
              type="button"
              aria-label={section.label}
              aria-pressed={active}
              onClick={() => onSelectSection(section.key)}
              className={buttonClass}
            >
              <Icon className="size-5" />
              <span>{section.label}</span>
            </button>
          );
        })}
      </nav>

      {onToggleCollapse ? (
        <div className="px-2 pt-2">
          <button
            type="button"
            aria-expanded={!collapsed}
            aria-label={collapsed ? "展开侧边栏" : "收起侧边栏"}
            title={collapsed ? "展开侧边栏" : "收起侧边栏"}
            onClick={onToggleCollapse}
            className={cn(railButton, idleButton, "text-muted-foreground")}
          >
            {collapsed ? <PanelLeftOpen className="size-5" /> : <PanelLeftClose className="size-5" />}
            <span>{collapsed ? "展开" : "收起"}</span>
          </button>
        </div>
      ) : null}
    </div>
  );
}
