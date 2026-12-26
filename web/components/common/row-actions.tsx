"use client";

import type { LucideIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** 单个行内操作。 */
export interface RowAction {
  label: string;
  icon: LucideIcon;
  onClick: () => void;
  disabled?: boolean;
  destructive?: boolean;
}

interface RowActionsProps {
  actions: RowAction[];
  emptyText?: string;
}

/** 表格行内操作按钮组，直接展示，不折叠到下拉列表。 */
export function RowActions({ actions, emptyText = "-" }: RowActionsProps) {
  if (actions.length === 0) {
    return <span className="text-muted-foreground block text-right">{emptyText}</span>;
  }
  return (
    <div className="flex items-center justify-end gap-0.5">
      {actions.map((action) => {
        const Icon = action.icon;
        return (
          <Button
            key={action.label}
            type="button"
            variant="ghost"
            size="icon"
            className={cn(
              "size-8 rounded-lg",
              action.destructive
                ? "text-destructive/80 hover:bg-destructive/10 hover:text-destructive"
                : "text-muted-foreground hover:bg-primary/10 hover:text-primary"
            )}
            title={action.label}
            aria-label={action.label}
            disabled={action.disabled}
            onClick={action.onClick}
          >
            <Icon className="size-4" />
          </Button>
        );
      })}
    </div>
  );
}
