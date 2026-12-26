"use client";

import { useMemo, useState } from "react";
import { useRouter } from "nextjs-toploader/app";
import { Search } from "lucide-react";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from "@/components/ui/dialog";
import { isNavActive, type NavNode } from "@/lib/nav";
import { cn } from "@/lib/utils";

interface NavSearchItem {
  node: NavNode;
  group: string;
  searchText: string;
}

function collectSearchItems(nodes: NavNode[], ancestors: string[] = []): NavSearchItem[] {
  return nodes.flatMap((node) => {
    const nextAncestors = [...ancestors, node.name];
    const children = (node.children ?? []).filter((child) => !child.hidden);
    if (children.length > 0) return collectSearchItems(children, nextAncestors);
    if (!node.path) return [];
    return [
      {
        node,
        group: ancestors.join(" / "),
        searchText: [...nextAncestors, node.path].join(" ").toLowerCase(),
      },
    ];
  });
}

interface NavSearchDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  nodes: NavNode[];
  pathname: string;
}

/** 顶部菜单搜索弹层：Cmd/Ctrl + K 打开。 */
export function NavSearchDialog({ open, onOpenChange, nodes, pathname }: NavSearchDialogProps) {
  const router = useRouter();
  const [query, setQuery] = useState("");
  const items = useMemo(() => collectSearchItems(nodes), [nodes]);
  const keyword = query.trim().toLowerCase();
  const results = useMemo(() => {
    const matched = keyword
      ? items.filter((item) => item.searchText.includes(keyword))
      : items;
    return matched.slice(0, 30);
  }, [items, keyword]);

  const handleOpenChange = (next: boolean) => {
    if (!next) setQuery("");
    onOpenChange(next);
  };

  const go = (path: string) => {
    setQuery("");
    onOpenChange(false);
    router.push(path);
  };

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent
        showCloseButton={false}
        className="top-[14%] translate-y-0 gap-0 overflow-hidden p-0 sm:max-w-xl"
      >
        <DialogTitle className="sr-only">搜索菜单</DialogTitle>
        <DialogDescription className="sr-only">输入关键字搜索并跳转到菜单页面</DialogDescription>

        <div className="border-border/70 flex items-center gap-2.5 border-b px-4">
          <Search className="text-muted-foreground size-4 shrink-0" />
          <input
            autoFocus
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter" && results[0]) {
                event.preventDefault();
                go(results[0].node.path);
              }
            }}
            placeholder="搜索菜单页面..."
            aria-label="搜索菜单"
            className="placeholder:text-muted-foreground h-12 w-full bg-transparent text-sm outline-none"
          />
          <kbd className="text-muted-foreground hidden shrink-0 font-sans text-[11px] sm:inline">
            ESC
          </kbd>
        </div>

        <div className="max-h-[min(60svh,24rem)] overflow-y-auto p-2">
          {results.length === 0 ? (
            <p className="text-muted-foreground py-10 text-center text-sm">没有找到匹配的页面</p>
          ) : (
            <div className="space-y-0.5">
              {results.map((item) => {
                const active = isNavActive(pathname, item.node.path);
                const Icon = item.node.icon;
                return (
                  <button
                    key={item.node.id}
                    type="button"
                    onClick={() => go(item.node.path)}
                    className={cn(
                      "flex min-h-11 w-full cursor-pointer items-center gap-2.5 rounded-lg px-3 text-left text-sm transition-colors",
                      active
                        ? "bg-primary/10 text-primary font-medium"
                        : "text-foreground hover:bg-foreground/5"
                    )}
                  >
                    <Icon
                      className={cn(
                        "size-4 shrink-0",
                        active ? "text-primary" : "text-muted-foreground"
                      )}
                    />
                    <span className="min-w-0 flex-1 truncate">{item.node.name}</span>
                    {item.group ? (
                      <span className="text-muted-foreground hidden max-w-40 shrink-0 truncate text-xs sm:inline">
                        {item.group}
                      </span>
                    ) : null}
                  </button>
                );
              })}
            </div>
          )}
        </div>

        <div className="text-muted-foreground bg-muted/40 flex items-center justify-between border-t px-4 py-2 text-[11px]">
          <span>输入关键字搜索，回车打开第一个结果</span>
          <span>{results.length} 个结果</span>
        </div>
      </DialogContent>
    </Dialog>
  );
}
