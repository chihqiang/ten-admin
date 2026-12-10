"use client";

import { useEffect, useId, useMemo, useRef, useState } from "react";
import { Check, ChevronDown, Search } from "lucide-react";

import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

export interface MultiSelectOption {
  value: number;
  label: string;
  disabled?: boolean;
}

interface MultiSelectProps {
  value: number[];
  options: MultiSelectOption[];
  onChange: (value: number[]) => void;
  placeholder?: string;
  searchPlaceholder?: string;
  disabled?: boolean;
  className?: string;
}

/** 可搜索的多选下拉，值为数字 ID。 */
export function MultiSelect({
  value, options, onChange, placeholder = "请选择", searchPlaceholder = "搜索...",
  disabled, className,
}: MultiSelectProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const selected = useMemo(() => new Set(value), [value]);
  const selectedOptions = useMemo(() => options.filter((option) => selected.has(option.value)), [options, selected]);
  const filtered = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    return keyword ? options.filter((option) => option.label.toLowerCase().includes(keyword)) : options;
  }, [options, query]);

  useEffect(() => {
    if (!open) return;
    const close = (event: MouseEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", close);
    return () => document.removeEventListener("mousedown", close);
  }, [open]);

  const toggle = (option: MultiSelectOption) => {
    if (option.disabled) return;
    onChange(selected.has(option.value)
      ? value.filter((item) => item !== option.value)
      : [...value, option.value]);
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
          "border-input bg-background flex min-h-9 w-full items-center justify-between gap-2 rounded-md border px-3 py-1.5 text-sm shadow-xs outline-none",
          "focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] disabled:cursor-not-allowed disabled:opacity-50",
        )}
        onClick={() => setOpen((current) => !current)}
      >
        <span className="flex min-w-0 flex-wrap items-center gap-1 text-left">
          {selectedOptions.length === 0 ? (
            <span className="text-muted-foreground">{placeholder}</span>
          ) : selectedOptions.slice(0, 3).map((option) => (
            <span key={option.value} className="bg-muted rounded px-1.5 py-0.5 text-xs">{option.label}</span>
          ))}
          {selectedOptions.length > 3 ? (
            <span className="text-muted-foreground text-xs">+{selectedOptions.length - 3}</span>
          ) : null}
        </span>
        <ChevronDown className="size-4 shrink-0 opacity-50" />
      </button>

      {open ? (
        <div id={listId} role="listbox" aria-multiselectable="true" className="bg-popover absolute z-50 mt-1 w-full overflow-hidden rounded-md border shadow-md">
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
                    toggle(filtered[0]);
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
                role="option"
                aria-selected={selected.has(option.value)}
                disabled={option.disabled}
                className={cn(
                  "hover:bg-muted flex w-full items-center justify-between gap-2 rounded-sm px-2 py-1.5 text-left text-sm disabled:opacity-50",
                  selected.has(option.value) && "bg-muted/60",
                )}
                onClick={() => toggle(option)}
              >
                <span className="truncate">{option.label}</span>
                {selected.has(option.value) ? <Check className="text-primary size-3.5 shrink-0" /> : null}
              </button>
            ))}
          </div>
          {value.length > 0 ? (
            <div className="border-t p-1">
              <button type="button" className="text-muted-foreground hover:bg-muted w-full rounded-sm px-2 py-1.5 text-left text-xs" onClick={() => onChange([])}>
                清空已选
              </button>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
