"use client";

import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { ChevronDown, ChevronRight, Loader2, Search } from "lucide-react";

import { getPermissionOptions } from "@/api/permissions";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

interface PermissionSelectProps {
  /** 已选权限 ID 列表。 */
  value: number[];
  /** 选中变化回调。 */
  onChange: (value: number[]) => void;
}

/** 按权限目录勾选角色权限；禁用的权限展示但不可勾选。 */
export function PermissionSelect({ value, onChange }: PermissionSelectProps) {
  const [keyword, setKeyword] = useState("");
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set());
  const query = useQuery({
    queryKey: ["permissions", "options"],
    queryFn: getPermissionOptions,
    staleTime: 30_000,
  });

  const selected = useMemo(() => new Set(value), [value]);
  const filtered = useMemo(() => {
    const options = query.data ?? [];
    const kw = keyword.trim().toLowerCase();
    if (!kw) return options;
    return options.filter(
      (item) =>
        item.name.toLowerCase().includes(kw) || item.code.toLowerCase().includes(kw)
    );
  }, [query.data, keyword]);

  const searching = keyword.trim() !== "";
  const hasSelectable = filtered.some((item) => item.status === 1);

  const grouped = useMemo(() => {
    const groups = new Map<string, typeof filtered>();
    for (const item of filtered) {
      const key = item.groupName || "未分组";
      const list = groups.get(key);
      if (list) list.push(item);
      else groups.set(key, [item]);
    }
    return Array.from(groups.entries());
  }, [filtered]);

  const toggleGroup = (groupName: string) => {
    setExpandedGroups((current) => {
      const next = new Set(current);
      if (next.has(groupName)) next.delete(groupName);
      else next.add(groupName);
      return next;
    });
  };

  const anyExpanded = grouped.some(([groupName]) => expandedGroups.has(groupName));
  const toggleAllGroups = () => {
    if (anyExpanded) {
      setExpandedGroups(new Set());
      return;
    }
    setExpandedGroups(new Set(grouped.map(([groupName]) => groupName)));
  };

  const toggle = (id: number, checked: boolean) => {
    const next = new Set(selected);
    if (checked) next.add(id);
    else next.delete(id);
    onChange(Array.from(next));
  };

  const selectVisible = () => {
    const next = new Set(selected);
    for (const item of filtered) {
      if (item.status === 1) next.add(item.id);
    }
    onChange(Array.from(next));
  };

  if (query.isPending) {
    return (
      <div className="text-muted-foreground flex h-32 items-center justify-center gap-2 rounded-md border text-sm">
        <Loader2 className="size-4 animate-spin" />
        正在加载权限目录...
      </div>
    );
  }
  if (query.isError) {
    return (
      <div className="text-destructive flex h-32 items-center justify-center rounded-md border text-sm">
        权限目录加载失败，请稍后重试
      </div>
    );
  }

  return (
    <div className="min-w-0 space-y-2">
      <div className="flex items-center gap-2">
        <div className="relative min-w-0 flex-1">
          <Search className="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2" />
          <Input
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            placeholder="搜索权限名称或权限码"
            aria-label="搜索权限"
            className="pl-9"
          />
        </div>
        {hasSelectable ? (
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={selectVisible}
          >
            全选
          </Button>
        ) : null}
        {selected.size > 0 ? (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            onClick={() => onChange([])}
          >
            清空
          </Button>
        ) : null}
      </div>

      <div className="max-h-64 space-y-2 overflow-y-auto rounded-md border p-1.5">
        {grouped.length === 0 ? (
          <p className="text-muted-foreground py-8 text-center text-sm">没有匹配的权限</p>
        ) : (
          grouped.map(([groupName, items]) => {
            const expanded = searching || expandedGroups.has(groupName);
            const selectedCount = items.filter((item) => selected.has(item.id)).length;
            return (
              <div key={groupName} className="space-y-0.5">
                <button
                  type="button"
                  aria-expanded={expanded}
                  className="hover:bg-accent/50 flex w-full items-center justify-between gap-2 rounded-md px-2 py-1.5 text-left text-xs font-medium transition-colors"
                  onClick={() => toggleGroup(groupName)}
                >
                  <span className="text-muted-foreground flex min-w-0 items-center gap-1">
                    {expanded ? (
                      <ChevronDown className="size-3.5 shrink-0" />
                    ) : (
                      <ChevronRight className="size-3.5 shrink-0" />
                    )}
                    <span className="truncate">{groupName}</span>
                  </span>
                  <span className="text-muted-foreground shrink-0">
                    {selectedCount > 0 ? `${selectedCount}/${items.length}` : `${items.length} 项`}
                  </span>
                </button>
                {expanded
                  ? items.map((option) => {
                      const disabled = option.status !== 1;
                      const checked = selected.has(option.id);
                      return (
                        <label
                          key={option.id}
                          title={option.code}
                          className={cn(
                            "flex items-start gap-2 rounded-md px-2 py-1.5 text-sm transition-colors",
                            disabled
                              ? "cursor-not-allowed opacity-60"
                              : "hover:bg-accent/60 cursor-pointer"
                          )}
                        >
                          <Checkbox
                            checked={checked}
                            disabled={disabled}
                            className="mt-0.5"
                            onCheckedChange={(checkedState) =>
                              toggle(option.id, checkedState === true)
                            }
                          />
                          <span className="min-w-0 flex-1">
                            <span className="flex min-w-0 items-center gap-1.5">
                              <span className="truncate font-medium">{option.name}</span>
                              {disabled ? (
                                <Badge
                                  variant="destructive"
                                  className="shrink-0 px-1.5 py-0 text-[10px]"
                                >
                                  禁用
                                </Badge>
                              ) : null}
                            </span>
                            <span className="text-muted-foreground mt-0.5 block truncate font-mono text-xs">
                              {option.code}
                            </span>
                          </span>
                        </label>
                      );
                    })
                  : null}
              </div>
            );
          })
        )}
      </div>

      <div className="text-muted-foreground flex items-center justify-between gap-2 text-xs">
        <span>已选择 {selected.size} 项</span>
        {grouped.length > 0 ? (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            className="h-6 px-2 text-xs"
            disabled={searching}
            onClick={toggleAllGroups}
          >
            {searching || anyExpanded ? "收起分组" : "展开分组"}
          </Button>
        ) : null}
      </div>
    </div>
  );
}
