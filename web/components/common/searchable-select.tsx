"use client";

import { useEffect, useId, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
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
  emptyText?: string;
  disabled?: boolean;
  id?: string;
  className?: string;
  triggerClassName?: string;
  /** 是否挂载到 body；弹窗内关闭可避免 Radix 滚动锁导致下拉列表无法滚动。 */
  portal?: boolean;
}

/** 可输入关键词过滤的下拉选择器；下拉层使用 portal，避免被弹窗裁剪。 */
export function SearchableSelect({
  value,
  options,
  onChange,
  placeholder = "请选择",
  searchPlaceholder = "搜索",
  emptyText = "没有匹配项",
  disabled,
  id,
  className,
  triggerClassName,
  portal = true,
}: SearchableSelectProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const dropdownRef = useRef<HTMLDivElement>(null);
  const searchRef = useRef<HTMLInputElement>(null);
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [position, setPosition] = useState<{
    top?: number;
    bottom?: number;
    left: number;
    width: number;
  }>({ left: 0, width: 0 });

  const selected = options.find((option) => option.value === value);
  const filtered = useMemo(() => {
    const keyword = query.trim().toLowerCase();
    if (!keyword) return options;
    return options.filter((option) =>
      (option.searchText || option.label).toLowerCase().includes(keyword)
    );
  }, [options, query]);

  useEffect(() => {
    if (!open) return;
    const trigger = triggerRef.current;
    if (!trigger) return;

    let updatePosition = () => undefined as void;
    if (portal) {
      updatePosition = () => {
        const rect = trigger.getBoundingClientRect();
        const spaceBelow = window.innerHeight - rect.bottom;
        const placeAbove = spaceBelow < 280 && rect.top > spaceBelow;
        setPosition(
          placeAbove
            ? { bottom: window.innerHeight - rect.top + 4, left: rect.left, width: rect.width }
            : { top: rect.bottom + 4, left: rect.left, width: rect.width }
        );
      };
      updatePosition();
    }
    setQuery("");
    const timer = window.setTimeout(() => searchRef.current?.focus(), 0);

    const onPointerDown = (event: MouseEvent) => {
      const target = event.target as Node;
      if (containerRef.current?.contains(target) || dropdownRef.current?.contains(target)) {
        return;
      }
      setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };

    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    if (portal) {
      window.addEventListener("resize", updatePosition);
      window.addEventListener("scroll", updatePosition);
    }
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
      if (portal) {
        window.removeEventListener("resize", updatePosition);
        window.removeEventListener("scroll", updatePosition);
      }
    };
  }, [open, portal]);

  const choose = (option: SearchableOption) => {
    if (option.disabled) return;
    onChange(option.value);
    setOpen(false);
    setQuery("");
  };

  const dropdown = (
    <div
      ref={dropdownRef}
      id={listId}
      role="listbox"
      className={cn(
        "bg-popover text-popover-foreground overflow-hidden rounded-md border shadow-md",
        portal
          ? "fixed z-[100]"
          : "absolute top-full right-0 left-0 z-50 mt-1"
      )}
      style={
        portal
          ? {
              top: position.top,
              bottom: position.bottom,
              left: position.left,
              width: position.width,
            }
          : undefined
      }
    >
      <div className="border-b p-2">
        <div className="relative">
          <Search className="text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2" />
          <Input
            ref={searchRef}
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
            aria-label={searchPlaceholder}
            className="h-8 pl-8"
          />
        </div>
      </div>
      <div className="max-h-60 overflow-y-auto p-1">
        {filtered.length === 0 ? (
          <div className="text-muted-foreground py-6 text-center text-xs">{emptyText}</div>
        ) : (
          filtered.map((option) => (
            <button
              key={option.value}
              type="button"
              role="option"
              aria-selected={option.value === value}
              disabled={option.disabled}
              className={cn(
                "hover:bg-accent hover:text-accent-foreground flex w-full items-center justify-between gap-2 rounded-sm px-2 py-1.5 text-left text-sm transition-colors disabled:opacity-50",
                option.value === value && "bg-accent/60 font-medium"
              )}
              onClick={() => choose(option)}
            >
              <span className="min-w-0 flex-1 truncate">{option.label}</span>
              {option.value === value ? (
                <Check className="text-primary size-3.5 shrink-0" />
              ) : null}
            </button>
          ))
        )}
      </div>
    </div>
  );

  return (
    <div ref={containerRef} className={cn("relative w-full", className)}>
      <button
        ref={triggerRef}
        id={id}
        type="button"
        role="combobox"
        aria-controls={listId}
        aria-expanded={open}
        disabled={disabled}
        className={cn(
          "border-input dark:bg-input/30 dark:hover:bg-input/50 focus-visible:border-ring focus-visible:ring-ring/50 flex h-9 w-full items-center justify-between gap-2 rounded-md border bg-transparent px-3 py-2 text-sm whitespace-nowrap shadow-xs transition-[color,box-shadow] outline-none focus-visible:ring-[3px] disabled:cursor-not-allowed disabled:opacity-50",
          triggerClassName
        )}
        onClick={() => setOpen((current) => !current)}
      >
        <span className={cn("min-w-0 flex-1 truncate text-left", !selected && "text-muted-foreground")}>
          {selected?.label || placeholder}
        </span>
        <ChevronDown className="text-muted-foreground size-4 shrink-0 opacity-50" />
      </button>

      {open
        ? portal && typeof document !== "undefined"
          ? createPortal(dropdown, document.body)
          : dropdown
        : null}
    </div>
  );
}
