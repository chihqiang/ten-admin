"use client";

import { useState } from "react";
import { ChevronDown, ChevronRight, MapPin } from "lucide-react";

import type { RegionItem } from "@/api/regions";
import { filterRegionTree, regionLevelLabel } from "@/api/regions";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { RegionActions } from "@/components/custom/regions/region-actions";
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

interface RegionRow {
  region: RegionItem;
  depth: number;
}

interface RegionTreeTableProps {
  tree: RegionItem[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  search: string;
  onRetry: () => void;
  onAddChild: (region: RegionItem) => void;
  onEdit: (region: RegionItem) => void;
  onDelete: (region: RegionItem) => void;
}

function buildRows(
  nodes: RegionItem[],
  expanded: Set<number>,
  depth = 0,
  forceExpand = false
): RegionRow[] {
  return nodes.flatMap((region) => [
    { region, depth },
    ...(forceExpand || expanded.has(region.id)
      ? buildRows(region.children ?? [], expanded, depth + 1, forceExpand)
      : []),
  ]);
}

export function RegionTreeTable({
  tree,
  isPending,
  isError,
  errorMessage,
  search,
  onRetry,
  onAddChild,
  onEdit,
  onDelete,
}: RegionTreeTableProps) {
  // 默认只展示省级；展开某个节点后才渲染其下级，避免一次性铺开所有区县。
  const [expanded, setExpanded] = useState<Set<number>>(new Set());
  const searchActive = search.trim().length > 0;
  const filteredTree = filterRegionTree(tree ?? [], search);
  // 搜索时直接展开命中路径，方便看到匹配的市/区县。
  const rows = buildRows(filteredTree, expanded, 0, searchActive);

  const toggle = (id: number) => {
    setExpanded((current) => {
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
          <TableHead>名称</TableHead>
          <TableHead className="hidden md:table-cell">代码</TableHead>
          <TableHead className="hidden md:table-cell">层级</TableHead>
          <TableHead className="hidden md:table-cell">排序</TableHead>
          <TableHead>状态</TableHead>
          <TableHead className="hidden md:table-cell">创建时间</TableHead>
          <TableHead className="text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {isPending ? (
          <TableLoadingRows colSpan={7} rows={6} />
        ) : isError ? (
          <TableErrorRow colSpan={7} message={errorMessage} onRetry={onRetry} />
        ) : rows.length === 0 ? (
          <TableEmptyRow
            colSpan={7}
            title={searchActive ? "没有匹配的行政区划" : "暂无行政区划"}
            description={searchActive ? "换个关键词试试。" : "先创建一个省份"}
          />
        ) : (
          rows.map(({ region, depth }) => {
            const hasChildren = Boolean(region.children?.length);
            const isExpanded = searchActive || expanded.has(region.id);
            return (
              <TableRow key={region.id}>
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
                        aria-label={isExpanded ? "收起" : "展开"}
                        disabled={searchActive}
                        onClick={() => toggle(region.id)}
                      >
                        {isExpanded ? (
                          <ChevronDown className="size-3.5" />
                        ) : (
                          <ChevronRight className="size-3.5" />
                        )}
                      </Button>
                    ) : (
                      <span className="size-6" />
                    )}
                    <MapPin className="text-muted-foreground size-4" />
                    <span className="font-medium">{region.name}</span>
                  </div>
                </TableCell>
                <TableCell className="text-muted-foreground hidden font-mono text-xs md:table-cell">
                  {region.code}
                </TableCell>
                <TableCell className="text-muted-foreground hidden md:table-cell">
                  {regionLevelLabel(region.level)}
                </TableCell>
                <TableCell className="text-muted-foreground hidden md:table-cell">
                  {region.sort}
                </TableCell>
                <TableCell>
                  <Badge variant={region.status === 1 ? "secondary" : "destructive"}>
                    {region.status === 1 ? "启用" : "停用"}
                  </Badge>
                </TableCell>
                <TableCell className="text-muted-foreground hidden text-xs md:table-cell">
                  {formatDateTime(region.createdAt)}
                </TableCell>
                <TableCell className="text-right">
                  <RegionActions
                    region={region}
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
