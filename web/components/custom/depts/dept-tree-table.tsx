"use client";

import { useState } from "react";
import { Building2, ChevronDown, ChevronRight } from "lucide-react";

import type { DeptItem } from "@/api/depts";
import { filterDeptTree } from "@/api/depts";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { DeptActions } from "@/components/custom/depts/dept-actions";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime } from "@/lib/format";

interface DeptRow {
  dept: DeptItem;
  depth: number;
}

interface DeptTreeTableProps {
  tree: DeptItem[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  search: string;
  onRetry: () => void;
  onAddChild: (dept: DeptItem) => void;
  onEdit: (dept: DeptItem) => void;
  onDelete: (dept: DeptItem) => void;
}

function buildRows(
  nodes: DeptItem[],
  collapsed: Set<number>,
  depth = 0
): DeptRow[] {
  return nodes.flatMap((dept) => [
    { dept, depth },
    ...(collapsed.has(dept.id) ? [] : buildRows(dept.children ?? [], collapsed, depth + 1)),
  ]);
}

export function DeptTreeTable({
  tree,
  isPending,
  isError,
  errorMessage,
  search,
  onRetry,
  onAddChild,
  onEdit,
  onDelete,
}: DeptTreeTableProps) {
  const [collapsed, setCollapsed] = useState<Set<number>>(new Set());
  const searchActive = search.trim().length > 0;
  const filteredTree = filterDeptTree(tree ?? [], search);
  const rows = buildRows(filteredTree, searchActive ? new Set() : collapsed);

  const toggle = (id: number) => {
    setCollapsed((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>部门名称</TableHead>
          <TableHead className="hidden md:table-cell">负责人</TableHead>
          <TableHead className="hidden md:table-cell">排序</TableHead>
          <TableHead>状态</TableHead>
          <TableHead className="hidden md:table-cell">创建时间</TableHead>
          <TableHead className="text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {isPending ? (
          <TableLoadingRows colSpan={6} rows={5} />
        ) : isError ? (
          <TableErrorRow colSpan={6} message={errorMessage} onRetry={onRetry} />
        ) : rows.length === 0 ? (
          <TableEmptyRow
            colSpan={6}
            title={searchActive ? "没有匹配的部门" : "暂无部门"}
            description={searchActive ? "换个关键词试试。" : "先创建一个顶级部门"}
          />
        ) : (
          rows.map(({ dept, depth }) => {
            const hasChildren = Boolean(dept.children?.length);
            const isCollapsed = collapsed.has(dept.id);
            return (
              <TableRow key={dept.id}>
                <TableCell>
                  <div
                    className="flex items-center gap-2"
                    style={{ paddingLeft: `${depth * 20}px` }}
                  >
                    {hasChildren ? (
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="size-6"
                        aria-label={isCollapsed ? "展开" : "收起"}
                        disabled={searchActive}
                        onClick={() => toggle(dept.id)}
                      >
                        {isCollapsed ? (
                          <ChevronRight className="size-3.5" />
                        ) : (
                          <ChevronDown className="size-3.5" />
                        )}
                      </Button>
                    ) : (
                      <span className="size-6" />
                    )}
                    <Building2 className="text-muted-foreground size-4" />
                    <span className="font-medium">{dept.name}</span>
                  </div>
                </TableCell>
                <TableCell className="text-muted-foreground hidden md:table-cell">
                  {dept.leader || "-"}
                </TableCell>
                <TableCell className="text-muted-foreground hidden md:table-cell">
                  {dept.sort}
                </TableCell>
                <TableCell>
                  <Badge variant={dept.status === 1 ? "secondary" : "destructive"}>
                    {dept.status === 1 ? "启用" : "禁用"}
                  </Badge>
                </TableCell>
                <TableCell className="text-muted-foreground hidden text-xs md:table-cell">
                  {formatDateTime(dept.createdAt)}
                </TableCell>
                <TableCell className="text-right">
                  <DeptActions
                    dept={dept}
                    onAddChild={onAddChild}
                    onEdit={onEdit}
                    onDelete={onDelete}
                  />
                </TableCell>
              </TableRow>
            );
          })
        )}
      </TableBody>
    </Table>
  );
}
