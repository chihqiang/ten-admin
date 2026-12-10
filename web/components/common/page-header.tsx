import { RefreshCw } from "lucide-react";

import { Button } from "@/components/ui/button";

interface PageHeaderProps {
  title: string;
  description?: string;
  refreshing?: boolean;
  onRefresh?: () => void;
  children?: React.ReactNode;
}

/** 列表页统一头部：标题、刷新和右侧操作。 */
export function PageHeader({ title, description, refreshing = false, onRefresh, children }: PageHeaderProps) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-3">
      <div className="min-w-0">
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        {description ? <p className="text-muted-foreground mt-1 text-sm">{description}</p> : null}
      </div>
      {onRefresh || children ? (
        <div className="flex flex-wrap items-center gap-2">
          {onRefresh ? (
            <Button variant="outline" size="sm" onClick={onRefresh} disabled={refreshing}>
              <RefreshCw className={`size-4 ${refreshing ? "animate-spin" : ""}`} />
              刷新
            </Button>
          ) : null}
          {children}
        </div>
      ) : null}
    </div>
  );
}
