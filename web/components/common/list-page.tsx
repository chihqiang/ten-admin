import { cn } from "@/lib/utils";

interface ListPageProps {
  /** 第一行：标题和右侧操作。 */
  header?: React.ReactNode;
  /** 第二行：Tab 选项卡。 */
  tabs?: React.ReactNode;
  /** 第三行：搜索和筛选。 */
  filters?: React.ReactNode;
  /** 列表、统计卡片等主体内容。 */
  children: React.ReactNode;
  className?: string;
}

/**
 * 列表页统一布局。
 *
 * 固定顺序：标题/操作 → Tab → 搜索筛选 → 列表。
 */
export function ListPage({ header, tabs, filters, children, className }: ListPageProps) {
  return (
    <div className={cn("space-y-4", className)}>
      {header}
      {tabs ? <div className="flex flex-wrap items-center gap-2">{tabs}</div> : null}
      {filters ? <div className="flex flex-wrap items-center gap-2">{filters}</div> : null}
      <div className="min-w-0">{children}</div>
    </div>
  );
}
