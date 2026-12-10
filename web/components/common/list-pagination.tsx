"use client";

import { useEffect } from "react";

import { Button } from "@/components/ui/button";

interface ListPaginationProps {
  page: number;
  size: number;
  total: number;
  unit?: string;
  onPageChange: (page: number) => void;
}

/** 统一列表分页。 */
export function ListPagination({ page, size, total, unit = "条", onPageChange }: ListPaginationProps) {
  const pages = Math.max(1, Math.ceil(total / size));
  useEffect(() => {
    if (page > pages) onPageChange(pages);
  }, [page, pages, onPageChange]);
  return (
    <div className="mt-4 flex flex-col gap-2 text-sm sm:flex-row sm:items-center sm:justify-between">
      <span className="text-muted-foreground">共 {total} {unit} · 第 {page} / {pages} 页</span>
      <div className="flex gap-2">
        <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>上一页</Button>
        <Button variant="outline" size="sm" disabled={page >= pages} onClick={() => onPageChange(page + 1)}>下一页</Button>
      </div>
    </div>
  );
}
