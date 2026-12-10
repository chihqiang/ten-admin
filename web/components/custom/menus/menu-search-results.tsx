"use client";

import { LayoutPanelTop, MousePointerClick } from "lucide-react";

import type { MenuOption, MenuSearchHit } from "@/api/menus";
import { MenuType } from "@/api/menus";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { MenuActions } from "@/components/custom/menus/menu-actions";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

interface MenuSearchResultsProps {
  hits: MenuSearchHit[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  /** 本次搜索的条数上限，命中数达到上限时提示细化关键词。 */
  limit: number;
  onRetry: () => void;
  onAddChild: (menu: MenuOption) => void;
  onEdit: (menu: MenuOption) => void;
  onDelete: (menu: MenuOption) => void;
}

/**
 * 搜索结果以扁平表展示，命中节点下方显示从根到父节点的路径，
 * 避免为了「定位到树」而把整棵树加载下来。
 */
export function MenuSearchResults({
  hits,
  isPending,
  isError,
  errorMessage,
  limit,
  onRetry,
  onAddChild,
  onEdit,
  onDelete,
}: MenuSearchResultsProps) {
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>名称</TableHead>
          <TableHead>类型</TableHead>
          <TableHead className="hidden md:table-cell">权限码</TableHead>
          <TableHead className="hidden md:table-cell">路径</TableHead>
          <TableHead>状态</TableHead>
          <TableHead className="text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {isPending ? (
          <TableLoadingRows colSpan={6} rows={4} />
        ) : isError ? (
          <TableErrorRow colSpan={6} message={errorMessage} onRetry={onRetry} />
        ) : !hits?.length ? (
          <TableEmptyRow
            colSpan={6}
            title="没有匹配的菜单"
            description="换个关键词试试，支持名称、权限码与路径。"
          />
        ) : (
          <>
            {hits.map((hit) => {
              const isButton = hit.type === MenuType.Button;
              return (
                <TableRow key={hit.id}>
                  <TableCell>
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        {isButton ? (
                          <MousePointerClick className="text-muted-foreground size-4 shrink-0" />
                        ) : (
                          <LayoutPanelTop className="text-muted-foreground size-4 shrink-0" />
                        )}
                        <span className="truncate font-medium">{hit.name}</span>
                        {hit.hidden ? (
                          <Badge variant="outline" className="text-[10px] font-normal">
                            隐藏
                          </Badge>
                        ) : null}
                      </div>
                      <p className="text-muted-foreground mt-1 truncate text-xs">
                        {(hit.ancestors ?? []).length > 0
                          ? (hit.ancestors ?? []).map((ancestor) => ancestor.name).join(" / ")
                          : "顶级菜单"}
                      </p>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge variant={isButton ? "secondary" : "outline"}>
                      {isButton ? "按钮" : "菜单"}
                    </Badge>
                  </TableCell>
                  <TableCell className="hidden md:table-cell">
                    <span className="text-muted-foreground font-mono text-xs">
                      {hit.permission || "-"}
                    </span>
                  </TableCell>
                  <TableCell className="hidden md:table-cell">
                    <span className="text-muted-foreground font-mono text-xs">
                      {hit.path || "-"}
                    </span>
                  </TableCell>
                  <TableCell>
                    <Badge variant={hit.status === 1 ? "secondary" : "destructive"}>
                      {hit.status === 1 ? "启用" : "禁用"}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-right">
                    <MenuActions
                      menu={hit}
                      onAddChild={onAddChild}
                      onEdit={onEdit}
                      onDelete={onDelete}
                    />
                  </TableCell>
                </TableRow>
              );
            })}
            {hits.length >= limit ? (
              <TableRow>
                <TableCell colSpan={6} className="text-muted-foreground text-xs">
                  仅显示前 {limit} 条匹配结果，请细化关键词后重试。
                </TableCell>
              </TableRow>
            ) : null}
          </>
        )}
      </TableBody>
    </Table>
  );
}
