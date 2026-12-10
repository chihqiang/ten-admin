"use client";

import {
  ChevronDown,
  ChevronRight,
  LayoutPanelTop,
  Loader2,
  MousePointerClick,
} from "lucide-react";

import type { MenuOption } from "@/api/menus";
import { MenuType } from "@/api/menus";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { MenuActions } from "@/components/custom/menus/menu-actions";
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

type MenuRow =
  | { kind: "menu"; menu: MenuOption; depth: number }
  | { kind: "loading"; parentId: number; depth: number }
  | { kind: "error"; parentId: number; depth: number }
  | { kind: "more"; parentId: number; depth: number; loaded: number; total: number };

interface TreeState {
  expanded: Set<number>;
  childrenByParent: Map<number, MenuOption[]>;
  totals: Map<number, number>;
  loadingParents: Set<number>;
  errorParents: Set<number>;
}

interface MenuTreeTableProps extends TreeState {
  roots: MenuOption[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onRetryParent: (parentId: number) => void;
  onToggle: (id: number) => void;
  onLoadMore: (parentId: number) => void;
  /** 单层最多加载的节点数，达到后提示改用搜索。 */
  maxLoaded: number;
  onAddChild: (menu: MenuOption) => void;
  onEdit: (menu: MenuOption) => void;
  onDelete: (menu: MenuOption) => void;
}

// buildRows 把已加载的层级展开成扁平行；未加载的层先占一行 loading。
function buildRows(nodes: MenuOption[], depth: number, state: TreeState): MenuRow[] {
  return nodes.flatMap((menu) => {
    const rows: MenuRow[] = [{ kind: "menu", menu, depth }];
    if (!state.expanded.has(menu.id)) return rows;

    if (state.loadingParents.has(menu.id)) {
      rows.push({ kind: "loading", parentId: menu.id, depth: depth + 1 });
      return rows;
    }
    if (state.errorParents.has(menu.id)) {
      rows.push({ kind: "error", parentId: menu.id, depth: depth + 1 });
      return rows;
    }

    const children = state.childrenByParent.get(menu.id) ?? [];
    rows.push(...buildRows(children, depth + 1, state));

    const total = state.totals.get(menu.id) ?? children.length;
    if (total > children.length) {
      rows.push({
        kind: "more",
        parentId: menu.id,
        depth: depth + 1,
        loaded: children.length,
        total,
      });
    }
    return rows;
  });
}

// 已加载的层渲染为菜单行，未加载/失败/超出单页的层渲染为提示行。
export function MenuTreeTable({
  roots,
  childrenByParent,
  totals,
  expanded,
  loadingParents,
  errorParents,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onRetryParent,
  onToggle,
  onLoadMore,
  maxLoaded,
  onAddChild,
  onEdit,
  onDelete,
}: MenuTreeTableProps) {
  const state: TreeState = {
    expanded,
    childrenByParent,
    totals,
    loadingParents,
    errorParents,
  };
  const rows = buildRows(roots ?? [], 0, state);

  // 顶级节点也可能超出单页数量。
  const rootTotal = totals.get(0) ?? rows.length;
  const rootLoaded = roots?.length ?? 0;
  if (rootTotal > rootLoaded) {
    rows.push({
      kind: "more",
      parentId: 0,
      depth: 0,
      loaded: rootLoaded,
      total: rootTotal,
    });
  }

  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>名称</TableHead>
          <TableHead>类型</TableHead>
          <TableHead className="hidden md:table-cell">权限码</TableHead>
          <TableHead className="hidden md:table-cell">路径</TableHead>
          <TableHead className="hidden md:table-cell">排序</TableHead>
          <TableHead>状态</TableHead>
          <TableHead className="text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {isPending ? (
          <TableLoadingRows colSpan={7} rows={5} />
        ) : isError ? (
          <TableErrorRow colSpan={7} message={errorMessage} onRetry={onRetry} />
        ) : rows.length === 0 ? (
          <TableEmptyRow
            colSpan={7}
            title="暂无菜单"
            description="先创建一个顶级菜单。"
          />
        ) : (
          rows.map((row) => {
            if (row.kind !== "menu") {
              return (
                <TableRow key={`${row.kind}-${row.parentId}`}>
                  <TableCell
                    colSpan={7}
                    style={{ paddingLeft: `${row.depth * 20 + 44}px` }}
                    className="text-muted-foreground text-sm"
                  >
                    {row.kind === "loading" ? (
                      <span className="inline-flex items-center gap-2">
                        <Loader2 className="size-3.5 animate-spin" />
                        正在加载下级菜单...
                      </span>
                    ) : row.kind === "error" ? (
                      <span className="inline-flex items-center gap-2">
                        下级菜单加载失败
                        <Button
                          type="button"
                          variant="link"
                          size="sm"
                          className="h-auto p-0"
                          onClick={() => onRetryParent(row.parentId)}
                        >
                          重试
                        </Button>
                      </span>
                    ) : row.loaded >= maxLoaded ? (
                      <span>
                        仅显示前 {row.loaded} 项（共 {row.total} 项），请使用搜索定位其余菜单。
                      </span>
                    ) : (
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => onLoadMore(row.parentId)}
                      >
                        加载更多（已显示 {row.loaded} / {row.total}）
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              );
            }

            const { menu, depth } = row;
            const hasChildren =
              (menu.childrenCount ?? 0) > 0 || Boolean(menu.children?.length);
            const isExpanded = expanded.has(menu.id);
            const isButton = menu.type === MenuType.Button;
            return (
              <TableRow key={menu.id}>
                <TableCell>
                  <div
                    className="flex min-w-0 items-center gap-2"
                    style={{ paddingLeft: `${depth * 20}px` }}
                  >
                    {hasChildren ? (
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="size-6"
                        aria-label={isExpanded ? "收起" : "展开"}
                        onClick={() => onToggle(menu.id)}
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
                    {isButton ? (
                      <MousePointerClick className="text-muted-foreground size-4" />
                    ) : (
                      <LayoutPanelTop className="text-muted-foreground size-4" />
                    )}
                    <span className="truncate font-medium">{menu.name}</span>
                    {menu.hidden ? (
                      <Badge variant="outline" className="text-[10px] font-normal">
                        隐藏
                      </Badge>
                    ) : null}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant={isButton ? "secondary" : "outline"}>
                    {isButton ? "按钮" : "菜单"}
                  </Badge>
                </TableCell>
                <TableCell className="hidden md:table-cell">
                  <span className="text-muted-foreground font-mono text-xs">
                    {menu.permission || "-"}
                  </span>
                </TableCell>
                <TableCell className="hidden md:table-cell">
                  <span className="text-muted-foreground font-mono text-xs">
                    {menu.path || "-"}
                  </span>
                </TableCell>
                <TableCell className="text-muted-foreground hidden md:table-cell">
                  {menu.sort}
                </TableCell>
                <TableCell>
                  <Badge variant={menu.status === 1 ? "secondary" : "destructive"}>
                    {menu.status === 1 ? "启用" : "禁用"}
                  </Badge>
                </TableCell>
                <TableCell className="text-right">
                  <MenuActions
                    menu={menu}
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
