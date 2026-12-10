"use client";

import { ChevronLeft, ChevronRight, Loader2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { formatNumber } from "@/lib/format";

interface DataPaginationProps {
  page: number;
  size: number;
  total: number;
  isFetching: boolean;
  onPageChange: (page: number) => void;
  onSizeChange: (size: number) => void;
}

/** 分页控件。 */
export function DataPagination({
  page,
  size,
  total,
  isFetching,
  onPageChange,
  onSizeChange,
}: DataPaginationProps) {
  const totalPages = Math.max(1, Math.ceil(total / size));

  return (
    <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
      <div className="text-muted-foreground flex items-center gap-2 text-xs">
        <span>共 {formatNumber(total)} 条</span>
        {isFetching ? <Loader2 className="size-3.5 animate-spin" /> : null}
      </div>

      <div className="flex items-center gap-2">
        <Select value={String(size)} onValueChange={(value) => onSizeChange(Number(value))}>
          <SelectTrigger size="sm" className="w-[110px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="10">10 条/页</SelectItem>
            <SelectItem value="20">20 条/页</SelectItem>
            <SelectItem value="50">50 条/页</SelectItem>
            <SelectItem value="100">100 条/页</SelectItem>
          </SelectContent>
        </Select>

        <span className="text-muted-foreground whitespace-nowrap text-xs">
          第 {page} / {totalPages} 页
        </span>

        <Button
          type="button"
          variant="outline"
          size="icon"
          className="size-8"
          aria-label="上一页"
          disabled={page <= 1 || isFetching}
          onClick={() => onPageChange(page - 1)}
        >
          <ChevronLeft className="size-4" />
        </Button>
        <Button
          type="button"
          variant="outline"
          size="icon"
          className="size-8"
          aria-label="下一页"
          disabled={page >= totalPages || isFetching}
          onClick={() => onPageChange(page + 1)}
        >
          <ChevronRight className="size-4" />
        </Button>
      </div>
    </div>
  );
}
