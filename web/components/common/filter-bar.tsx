"use client";

import * as React from "react";
import { RotateCcw } from "lucide-react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface FilterBarProps {
  /** 搜索框、下拉框等筛选控件。 */
  children: React.ReactNode;
  /** 右侧额外操作，例如刷新。 */
  actions?: React.ReactNode;
  /** 传入后显示统一的重置按钮。 */
  onReset?: () => void;
  /** 重置按钮是否禁用。 */
  resetDisabled?: boolean;
  className?: string;
}

/**
 * 列表页筛选栏：横向布局。
 *
 * 搜索/筛选控件作为 children，重置和刷新统一放在右侧；
 * 具体筛选字段仍由各页面自己维护。
 */
/** 列表筛选栏容器。 */
export function FilterBar({
  children,
  actions,
  onReset,
  resetDisabled,
  className,
}: FilterBarProps) {
  return (
    <div
      className={cn(
        "flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center",
        className
      )}
    >
      {children}
      {onReset || actions ? (
        <div className="flex items-center gap-2 sm:ml-auto">
          {onReset ? (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={resetDisabled}
              onClick={onReset}
            >
              <RotateCcw className="size-4" />
              重置
            </Button>
          ) : null}
          {actions}
        </div>
      ) : null}
    </div>
  );
}
