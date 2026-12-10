"use client";

import { useEffect, useId, useMemo, useRef, useState } from "react";
import { Check, ChevronDown, Search } from "lucide-react";

import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

export interface SearchableOption {
  value: number;
  label: string;
  searchText?: string;
  disabled?: boolean;
}

interface SearchableSelectProps {
  value: number;
  options: SearchableOption[];
  onChange: (value: number) => void;
  placeholder?: string;
  searchPlaceholder?: string;
  disabled?: boolean;
  className?: string;
  triggerClassName?: string;
}

/** 可输入关键词过滤的下拉选择器。 */
export function SearchableSelect({
  value, options, onChange, placeholder = "请选择", searchPlaceholder = "搜索...",
  disabled, className, triggerClassName,
}: SearchableSelectProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");

  const selected = options.find((option) => option.value === value);
  const filtered = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    if (!keyword) return options;
    return options.filter((option) => (option.searchText || option.label).toLowerCase().includes(keyword));
  }, [options, query]);

  useEffect(() => {
    if (!open) return;
    const close = (event: MouseEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [open]);

  const choose = (option: SearchableOption) => {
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
          "border-input bg-background flex h-9 w-full items-center justify-between gap-2 rounded-md border px-3 text-sm shadow-xs outline-none",
          "focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] disabled:cursor-not-allowed disabled:opacity-50",
          triggerClassName
        )}
        onClick={() => setOpen((current) => !current)}
      >
        <span className={cn("truncate text-left", !selected && "text-muted-foreground")}>
          {selected?.label || placeholder}
        </span>
        <ChevronDown className="size-4 shrink-0 opacity-50" />
      </button>

      {open ? (
        <div id={listId} role="listbox" className="bg-popover absolute z-50 mt-1 w-full overflow-hidden rounded-md border shadow-md">
          <div className="border-b p-2">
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
                    choose(filtered[0]);
                  }
                }}
                placeholder={searchPlaceholder}
                className="h-8 pl-8"
              />
            </div>
          </div>
          <div className="max-h-60 overflow-y-auto p-1">
            {filtered.length === 0 ? (
              <div className="text-muted-foreground py-6 text-center text-xs">没有匹配项</div>
            ) : filtered.map((option) => (
              <button
                key={option.value}
                type="button"
                disabled={option.disabled}
                className={cn(
                  "hover:bg-muted flex w-full items-center justify-between gap-2 rounded-sm px-2 py-1.5 text-left text-sm disabled:opacity-50",
                  option.value === value && "bg-muted/60"
                )}
                onClick={() => choose(option)}
              >
                <span className="truncate">{option.label}</span>
                {option.value === value ? <Check className="text-primary size-3.5 shrink-0" /> : null}
              </button>
            ))}
          </div>
        </div>
      ) : null}
    </div>
  );
}
