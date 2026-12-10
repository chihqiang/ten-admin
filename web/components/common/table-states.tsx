"use client";

import type { LucideIcon } from "lucide-react";

import { EmptyState } from "@/components/common/empty-state";
import { ErrorState } from "@/components/common/error-state";
import { Skeleton } from "@/components/ui/skeleton";
import { TableCell, TableRow } from "@/components/ui/table";

/** 表格加载占位行。 */
export function TableLoadingRows({
  colSpan,
  rows = 5,
}: {
  colSpan: number;
  rows?: number;
}) {
  return (
    <>
      {Array.from({ length: rows }).map((_, index) => (
        <TableRow key={index}>
          <TableCell colSpan={colSpan}>
            <Skeleton className="h-9 w-full" />
          </TableCell>
        </TableRow>
      ))}
    </>
  );
}

/** 表格空状态行。 */
export function TableEmptyRow({
  colSpan,
  title,
  description,
  icon,
}: {
  colSpan: number;
  title: string;
  description?: string;
  icon?: LucideIcon;
}) {
  return (
    <TableRow>
      <TableCell colSpan={colSpan}>
        <EmptyState title={title} description={description} icon={icon} compact />
      </TableCell>
    </TableRow>
  );
}

/** 表格错误状态行。 */
export function TableErrorRow({
  colSpan,
  message,
  onRetry,
}: {
  colSpan: number;
  message: string;
  onRetry: () => void;
}) {
  return (
    <TableRow>
      <TableCell colSpan={colSpan}>
        <ErrorState message={message} onRetry={onRetry} compact />
      </TableCell>
    </TableRow>
  );
}
