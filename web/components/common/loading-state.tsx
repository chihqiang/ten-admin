"use client";

import { Loader2 } from "lucide-react";

import { cn } from "@/lib/utils";

interface LoadingStateProps {
  label?: string;
  className?: string;
}

/** 统一的页面/区块加载状态。 */
export function LoadingState({ label = "加载中...", className }: LoadingStateProps) {
  return (
    <output aria-live="polite" className={cn("text-muted-foreground flex items-center justify-center gap-2 py-16 text-sm", className)}>
      <Loader2 className="size-4 animate-spin" />
      <span>{label}</span>
    </output>
  );
}
