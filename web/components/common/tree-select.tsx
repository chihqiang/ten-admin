"use client";

import { useEffect, useId, useMemo, useRef, useState } from "react";
import { Check, ChevronDown, Search } from "lucide-react";

import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

export interface TreeSelectOption {
  value: number;
  label: string;
  parentId?: number;
  disabled?: boolean;
  children?: TreeSelectOption[];
}

interface TreeSelectProps {
  value: number;
  options: TreeSelectOption[];
  onChange: (value: number) => void;
  placeholder?: string;
  searchPlaceholder?: string;
  disabled?: boolean;
  clearable?: boolean;
  className?: string;
}

interface FlatOption {
  option: TreeSelectOption;
  depth: number;
  path: string;
}

/** 把扁平 parentId 选项组装成树。 */
function buildTree(options: TreeSelectOption[]): TreeSelectOption[] {
  if (options.some((option) => option.children?.length)) return options;
  const nodes = new Map<number, TreeSelectOption>();
  for (const option of options) nodes.set(option.value, { ...option, children: [] });
  const roots: TreeSelectOption[] = [];
  for (const option of options) {
    const node = nodes.get(option.value)!;
    const parent = option.parentId ? nodes.get(option.parentId) : undefined;
    if (parent) parent.children!.push(node);
    else roots.push(node);
  }
  return roots;
}

/** 拍平树，保留层级和路径用于搜索。 */
function flattenTree(options: TreeSelectOption[], depth = 0, parentPath = ""): FlatOption[] {
  return options.flatMap((option) => {
    const path = parentPath ? `${parentPath} / ${option.label}` : option.label;
    return [
      { option, depth, path },
      ...flattenTree(option.children ?? [], depth + 1, path),
    ];
  });
}

/** 无限层级、可搜索的树形下拉。 */
export function TreeSelect({
  value, options, onChange, placeholder = "请选择", searchPlaceholder = "搜索...",
  disabled, clearable = true, className,
}: TreeSelectProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const rows = useMemo(() => flattenTree(buildTree(options)), [options]);
  const selected = rows.find((row) => row.option.value === value);
  const filtered = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    return keyword ? rows.filter((row) => row.path.toLowerCase().includes(keyword)) : rows;
  }, [rows, query]);

  useEffect(() => {
    if (!open) return;
    const close = (event: MouseEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [open]);

  const choose = (option: TreeSelectOption) => {
    if (option.disabled) return;
    onChange(option.value);
    setOpen(false);
    setQuery("");
  };

  return (
    <div ref={containerRef} className={cn("relative", className)}>
      <button
        type="button"
        role="combobox"
        aria-controls={listId}
        aria-expanded={open}
        disabled={disabled}
        className={cn(
          "border-input bg-background flex h-10 w-full items-center justify-between gap-2 rounded-lg border px-3 text-sm shadow-xs outline-none transition-colors",
          "hover:border-ring/60 focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] disabled:cursor-not-allowed disabled:opacity-50",
        )}
        onClick={() => setOpen((current) => !current)}
      >
        <span className={cn("truncate text-left", !selected && "text-muted-foreground")} title={selected?.path}>
          {selected ? selected.option.label : placeholder}
        </span>
        <ChevronDown className={cn("size-4 shrink-0 text-muted-foreground transition-transform", open && "rotate-180")} />
      </button>

      {open ? (
        <div id={listId} role="listbox" className="bg-popover absolute z-50 mt-1.5 w-full min-w-56 overflow-hidden rounded-lg border shadow-lg">
          <div className="sticky top-0 z-10 border-b bg-popover p-2">
            <div className="relative">
              <Search className="text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2" />
              <Input
                autoFocus
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === "Escape") setOpen(false);
                  if (event.key === "Enter" && filtered.length > 0) {
                    event.preventDefault();
                    choose(filtered[0].option);
                  }
                }}
                placeholder={searchPlaceholder}
                className="h-8 rounded-md border-border/50 bg-muted/30 pl-8 shadow-none focus-visible:border-ring/50 focus-visible:ring-1 focus-visible:ring-ring/30"
              />
            </div>
          </div>
          <div className="max-h-72 overflow-y-auto p-1.5">
            {filtered.length === 0 ? (
              <div className="text-muted-foreground py-8 text-center text-xs">没有匹配项</div>
            ) : filtered.map((row) => (
              <button
                key={row.option.value}
                type="button"
                role="option"
                aria-selected={row.option.value === value}
                disabled={row.option.disabled}
                className={cn(
                  "group relative flex w-full items-center justify-between gap-2 overflow-hidden rounded-md py-1.5 pr-2 text-left text-sm transition-colors disabled:opacity-50",
                  row.option.value === value ? "bg-primary/10 text-primary font-medium" : "hover:bg-muted/70",
                )}
                style={{ paddingLeft: `${10 + row.depth * 18}px` }}
                onClick={() => choose(row.option)}
              >
                {row.depth > 0 ? (
                  <>
                    <span
                      aria-hidden="true"
                      className="bg-border pointer-events-none absolute top-0 h-1/2 w-px"
                      style={{ left: `${15 + (row.depth - 1) * 18}px` }}
                    />
                    <span
                      aria-hidden="true"
                      className="bg-border pointer-events-none absolute top-1/2 h-px w-2.5"
                      style={{ left: `${15 + (row.depth - 1) * 18}px` }}
                    />
                  </>
                ) : null}
                <span className="relative flex min-w-0 items-center gap-1.5">
                  <span className={cn("truncate", row.depth === 0 && "font-medium")}>{row.option.label}</span>
                </span>
                {row.option.value === value ? <Check className="text-primary size-4 shrink-0" /> : null}
              </button>
            ))}
          </div>
          {clearable && value > 0 ? (
            <div className="border-t p-1.5">
              <button type="button" className="text-muted-foreground hover:bg-muted hover:text-foreground w-full rounded-md px-2 py-1.5 text-left text-xs transition-colors" onClick={() => { onChange(0); setOpen(false); }}>
                设为顶级
              </button>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
