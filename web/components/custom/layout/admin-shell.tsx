"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { normalizeAppPath } from "@/lib/app-path";
import { useRouter } from "nextjs-toploader/app";
import {
  ChevronDown,
  ChevronRight,
  GalleryVerticalEnd,
  KeyRound,
  LogOut,
  Menu as MenuToggleIcon,
  Search,
  UserRound,
  X,
} from "lucide-react";

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Sheet, SheetClose, SheetContent, SheetTitle } from "@/components/ui/sheet";
import { SidebarPanel } from "@/components/custom/layout/sidebar-nav";
import { SidebarRail } from "@/components/custom/layout/sidebar-rail";
import { NavSearchDialog } from "@/components/custom/layout/nav-search-dialog";
import { ChangePasswordDialog } from "@/components/custom/auth/change-password-dialog";
import { RouteTabs } from "@/components/custom/layout/route-tabs";
import { ThemeToggle } from "@/theme/theme-toggle";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useLogout } from "@/hooks/use-logout";
import {
  buildNavSections,
  findNavTrail,
  isNavActive,
  ROUTES,
  routeTitle,
  type NavNode,
  type NavSectionEntry,
} from "@/lib/nav";
import { buildVisibleNav } from "@/lib/permissions";
import { useAuthStore } from "@/lib/stores";
import { cn } from "@/lib/utils";

const SIDEBAR_COLLAPSED_KEY = "ten-admin-sidebar-collapsed";

function readSidebarCollapsed(): boolean {
  if (typeof window === "undefined") return false;
  try {
    return window.localStorage.getItem(SIDEBAR_COLLAPSED_KEY) === "1";
  } catch {
    return false;
  }
}

interface Crumb {
  key: string;
  label: string;
  href?: string;
}

function buildBreadcrumbs(trail: NavNode[], pathname: string, pageTitle: string): Crumb[] {
  const root: Crumb =
    pathname === ROUTES.dashboard
      ? { key: "root", label: "控制台" }
      : { key: "root", label: "控制台", href: ROUTES.dashboard };
  const crumbs: Crumb[] = [root];
  if (pathname === ROUTES.dashboard) return crumbs;

  for (const node of trail) {
    // 分组名与页面名相同时去重（如权限管理分组下的权限管理页面）。
    if (crumbs[crumbs.length - 1]?.label === node.name) continue;
    crumbs.push({ key: node.id, label: node.name });
  }
  if (trail.length === 0 && pageTitle !== "控制台" && crumbs.at(-1)?.label !== pageTitle) {
    crumbs.push({ key: "title", label: pageTitle });
  }
  return crumbs;
}

/** 管理台整体布局：两级侧栏 + 顶栏 + 页签栏 + 内容卡片。 */
export function AdminShell({ children }: { children: React.ReactNode }) {
  const pathname = normalizeAppPath(usePathname());
  const permissions = useAuthStore((state) => state.permissions);
  const isSuper = useAuthStore((state) => state.isSuper);
  const navNodes = useMemo(() => buildVisibleNav(permissions, isSuper), [permissions, isSuper]);
  const sections = useMemo(() => buildNavSections(navNodes), [navNodes]);
  const dashboard = useMemo(
    () => navNodes.find((node) => node.path === ROUTES.dashboard && !node.children),
    [navNodes]
  );

  const [mobileOpen, setMobileOpen] = useState(false);
  const [passwordOpen, setPasswordOpen] = useState(false);
  const [searchOpen, setSearchOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(readSidebarCollapsed);
  // 手动切换主段只在当前路径有效，跳转后自动回到当前页面所在主段。
  const [manualSection, setManualSection] = useState<{ key: string; path: string } | null>(null);

  const toggleSidebar = useCallback(() => {
    const next = !sidebarCollapsed;
    setSidebarCollapsed(next);
    try {
      window.localStorage.setItem(SIDEBAR_COLLAPSED_KEY, next ? "1" : "0");
    } catch {
      // localStorage 不可用时只保留当前会话状态。
    }
  }, [sidebarCollapsed]);

  const closeMobile = useCallback(() => setMobileOpen(false), []);
  const openSearch = useCallback(() => setSearchOpen(true), []);

  useEffect(() => {
    const down = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setSearchOpen((current) => !current);
      }
    };
    document.addEventListener("keydown", down);
    return () => document.removeEventListener("keydown", down);
  }, []);

  const routeSection = useMemo(
    () =>
      sections.find(({ groups }) =>
        groups.some((group) =>
          (group.children ?? []).some((child) => child.path && isNavActive(pathname, child.path))
        )
      ),
    [sections, pathname]
  );
  const activeSection =
    (manualSection?.path === pathname
      ? sections.find(({ section }) => section.key === manualSection.key)
      : undefined) ??
    routeSection ??
    sections[0];
  const activeSectionKey = activeSection?.section.key;
  const panelTitle = activeSection
    ? activeSection.groups.length === 1
      ? activeSection.groups[0].name
      : activeSection.section.label
    : "导航";

  const handleSelectSection = useCallback(
    (key: string) => setManualSection({ key, path: pathname }),
    [pathname]
  );

  const trail = findNavTrail(navNodes, pathname);
  const pageTitle = trail.at(-1)?.name ?? routeTitle(pathname) ?? "控制台";
  const breadcrumbs = buildBreadcrumbs(trail, pathname, pageTitle);

  useDocumentTitle(pageTitle);

  return (
    <div className="bg-muted dark:bg-sidebar flex h-svh overflow-hidden">
      <aside
        className={cn(
          "hidden shrink-0 overflow-hidden transition-[width] duration-300 ease-[cubic-bezier(0.32,0.72,0,1)] lg:block",
          sidebarCollapsed ? "w-[4.5rem]" : "w-[17.5rem]"
        )}
      >
        <SidebarBody
          collapsed={sidebarCollapsed}
          sections={sections}
          activeSection={activeSection}
          activeSectionKey={activeSectionKey}
          dashboard={dashboard}
          pathname={pathname}
          panelTitle={panelTitle}
          onSelectSection={handleSelectSection}
          onToggleCollapse={toggleSidebar}
        />
      </aside>

      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <header className="flex h-14 shrink-0 items-center gap-1 px-2 lg:h-17 lg:pr-3 lg:pl-0">
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="size-9 rounded-lg lg:hidden"
            aria-label="打开导航"
            onClick={() => setMobileOpen(true)}
          >
            <MenuToggleIcon className="size-5" />
          </Button>

          <nav aria-label="面包屑" className="flex min-w-0 flex-1 items-center gap-1.5 text-sm">
            {breadcrumbs.map((crumb, index) => {
              const last = index === breadcrumbs.length - 1;
              return (
                <span
                  key={crumb.key}
                  className={cn("flex min-w-0 items-center gap-1.5", !last && "hidden lg:flex")}
                >
                  {index > 0 ? (
                    <ChevronRight className="text-muted-foreground/60 hidden size-3.5 shrink-0 lg:block" />
                  ) : null}
                  {crumb.href ? (
                    <Link
                      href={crumb.href}
                      title={crumb.label}
                      className="text-muted-foreground hover:bg-foreground/5 hover:text-foreground max-w-40 truncate rounded px-1 py-1 transition-colors"
                    >
                      {crumb.label}
                    </Link>
                  ) : (
                    <span
                      title={crumb.label}
                      className={cn(
                        "max-w-52 truncate px-1 py-1",
                        last ? "font-semibold" : "text-muted-foreground"
                      )}
                    >
                      {crumb.label}
                    </span>
                  )}
                </span>
              );
            })}
          </nav>

          <button
            type="button"
            aria-label="搜索菜单"
            aria-keyshortcuts="Meta+K Control+K"
            onClick={openSearch}
            className="text-muted-foreground hover:bg-foreground/5 hover:text-foreground focus-visible:ring-ring bg-background ring-border/70 hidden h-9 w-44 shrink-0 cursor-pointer items-center gap-2 rounded-lg px-3 text-sm shadow-xs ring-1 transition-colors outline-none focus-visible:ring-2 lg:flex xl:w-60"
          >
            <Search className="size-4" />
            <span>搜索菜单</span>
            <kbd className="ml-auto font-sans text-xs">⌘ K</kbd>
          </button>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="size-9 lg:hidden"
            aria-label="搜索菜单"
            onClick={openSearch}
          >
            <Search className="size-4" />
          </Button>

          <ThemeToggle />
          <div className="bg-border mx-0.5 hidden h-5 w-px sm:block" />
          <UserMenu onChangePassword={() => setPasswordOpen(true)} />
        </header>

        <div className="bg-background dark:bg-card relative mx-2 mb-2 flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl shadow-[0_2px_12px_#00000006] lg:mt-0 lg:mr-3 lg:mb-3 lg:ml-0 dark:shadow-none">
          <RouteTabs />
          <main className="min-h-0 flex-1 overflow-y-auto p-4 md:p-6">
            <div
              key={pathname}
              className="animate-in fade-in-0 w-full duration-200 motion-reduce:animate-none"
            >
              {children}
            </div>
          </main>
        </div>
      </div>

      <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
        <SheetContent
          side="left"
          className="bg-muted dark:bg-sidebar w-80 max-w-[85vw] gap-0 border-0 p-0 [&>button]:hidden"
        >
          <SheetTitle className="sr-only">导航</SheetTitle>
          <SidebarBody
            collapsed={false}
            sections={sections}
            activeSection={activeSection}
            activeSectionKey={activeSectionKey}
            dashboard={dashboard}
            pathname={pathname}
            panelTitle={panelTitle}
            onSelectSection={handleSelectSection}
            onNavigate={closeMobile}
            showClose
          />
        </SheetContent>
      </Sheet>

      <ChangePasswordDialog open={passwordOpen} onOpenChange={setPasswordOpen} />
      <NavSearchDialog
        open={searchOpen}
        onOpenChange={setSearchOpen}
        nodes={navNodes}
        pathname={pathname}
      />
    </div>
  );
}

interface SidebarBodyProps {
  collapsed: boolean;
  sections: NavSectionEntry[];
  activeSection?: NavSectionEntry;
  activeSectionKey?: string;
  dashboard?: NavNode;
  pathname: string;
  panelTitle: string;
  showClose?: boolean;
  onSelectSection: (key: string) => void;
  onNavigate?: () => void;
  onToggleCollapse?: () => void;
}

function SidebarBody({
  collapsed,
  sections,
  activeSection,
  activeSectionKey,
  dashboard,
  pathname,
  panelTitle,
  showClose = false,
  onSelectSection,
  onNavigate,
  onToggleCollapse,
}: SidebarBodyProps) {
  return (
    <div className="bg-muted dark:bg-sidebar flex h-full flex-col">
      <div
        className={cn(
          "relative flex h-17 shrink-0 items-center gap-2 overflow-hidden",
          collapsed ? "justify-center px-2" : "pr-12 pl-3"
        )}
      >
        <Link
          href={ROUTES.dashboard}
          onClick={onNavigate}
          title="Ten Admin"
          className="group flex min-w-0 items-center gap-2.5"
        >
          <span className="brand-gradient flex size-9 shrink-0 items-center justify-center rounded-xl text-white shadow-lg shadow-blue-600/25 transition-transform group-hover:scale-[1.05]">
            <GalleryVerticalEnd className="size-4" />
          </span>
          {collapsed ? null : (
            <span className="flex min-w-0 flex-col leading-none">
              <span className="text-sm font-semibold tracking-tight">Ten Admin</span>
              <span className="text-muted-foreground mt-1 text-[10px]">管理控制台</span>
            </span>
          )}
        </Link>
        {showClose ? (
          <SheetClose
            aria-label="关闭侧边栏"
            className="text-muted-foreground hover:bg-foreground/5 hover:text-foreground absolute top-1/2 right-3 grid size-9 -translate-y-1/2 place-items-center rounded-lg transition-colors"
          >
            <X className="size-5" />
          </SheetClose>
        ) : null}
      </div>

      <div className="flex min-h-0 flex-1 gap-0 overflow-hidden pb-3">
        <SidebarRail
          sections={sections}
          activeSectionKey={activeSectionKey}
          dashboard={dashboard}
          pathname={pathname}
          collapsed={collapsed}
          onSelectSection={onSelectSection}
          onNavigate={onNavigate}
          onToggleCollapse={onToggleCollapse}
        />
        {collapsed ? null : (
          <div className="bg-background dark:bg-card mr-3 flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-2xl shadow-[0_2px_12px_#00000006] dark:shadow-none">
            <SidebarPanel
              title={panelTitle}
              groups={activeSection?.groups ?? []}
              pathname={pathname}
              onNavigate={onNavigate}
            />
          </div>
        )}
      </div>
    </div>
  );
}

function UserMenu({ onChangePassword }: { onChangePassword: () => void }) {
  const router = useRouter();
  const account = useAuthStore((state) => state.account);
  const { signOut, pending } = useLogout();

  const displayName = account?.nickname || account?.username || "账号";
  const initials = displayName.slice(0, 1).toUpperCase();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          className="hover:bg-muted/70 h-9 gap-2 rounded-full border border-transparent px-1.5 transition-colors hover:border-border/70 sm:pr-2.5"
        >
          <Avatar className="size-7">
            {account?.avatar ? <AvatarImage src={account.avatar} alt={displayName} /> : null}
            <AvatarFallback className="bg-primary/10 text-primary text-xs font-semibold">
              {initials}
            </AvatarFallback>
          </Avatar>
          <span className="hidden max-w-28 truncate text-sm font-medium sm:inline">
            {displayName}
          </span>
          <ChevronDown className="text-muted-foreground hidden size-3.5 sm:block" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuLabel className="font-normal">
          <div className="flex flex-col gap-1">
            <span className="truncate text-sm font-medium">{displayName}</span>
            <span className="text-muted-foreground truncate text-xs">
              {account?.username}
            </span>
          </div>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={() => router.push(ROUTES.profile)}>
          <UserRound className="size-4" />
          个人中心
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={onChangePassword}>
          <KeyRound className="size-4" />
          修改密码
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          variant="destructive"
          disabled={pending}
          onSelect={() => void signOut()}
        >
          <LogOut className="size-4" />
          {pending ? "退出中..." : "退出登录"}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
