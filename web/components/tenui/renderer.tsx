"use client";

/**
 * TenUI 协议渲染入口。
 *
 * 拉取页面协议、解析变量、维护页面级表单状态，并按节点类型递归渲染。
 */

import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { useQuery, useQueryClient } from "@tanstack/react-query";

import { client, ApiError } from "@/lib/client";
import { ListPage } from "@/components/common/list-page";
import { LoadingState } from "@/components/common/loading-state";
import { PageHeader } from "@/components/common/page-header";
import { formatNumber } from "@/lib/format";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { TenUINode, TenUIPage } from "@/components/tenui/types";
import { TenUIFormDialog } from "@/components/tenui/form";
import { TenUIFormContext, useTenUIForm } from "@/components/tenui/form-context";
import { TenUIGrid } from "@/components/tenui/grid";
import { TenUITree } from "@/components/tenui/tree";

interface TenUIRuntimePageProps {
  /** 协议接口路径，例如 /checkin/ui/protocol。 */
  path: string;
  /** 替换协议中的 {key} 占位符。 */
  variables?: Record<string, string | number>;
}

/** 拉取并渲染 UI 协议页面。 */
export function TenUIRuntimePage({ path, variables }: TenUIRuntimePageProps) {
  const query = useQuery({
    queryKey: ["protocol", path],
    queryFn: () => client.get<TenUIPage>(path.replace(/^\/+/, "")),
  });
  const resolved = useMemo(() => resolveVariables(query.data, variables), [query.data, variables]);
  if (query.isPending) {
    return <LoadingState label="加载页面..." />;
  }
  if (query.isError) {
    const message = query.error instanceof ApiError ? query.error.message : "页面加载失败";
    return <div className="text-destructive py-16 text-center text-sm">{message}</div>;
  }
  return <TenUIPageRenderer page={resolved!} />;
}

/** 页面协议渲染器：负责页头、数据源和表单上下文。 */
function TenUIPageRenderer({ page }: { page: TenUIPage }) {
  const queryClient = useQueryClient();
  const form = findForm(page.layout);
  const [formOpen, setFormOpen] = useState(false);
  const [formRow, setFormRow] = useState<Record<string, unknown> | null>(null);
  const [formPreset, setFormPreset] = useState<Record<string, unknown> | undefined>();
  const formContext = useMemo(() => ({
    form,
    preset: formPreset,
    openCreate: (preset?: Record<string, unknown>) => { setFormRow(null); setFormPreset(preset); setFormOpen(true); },
    openEdit: (row: Record<string, unknown>) => { setFormRow(row); setFormPreset(undefined); setFormOpen(true); },
  }), [form, formPreset]);
  const dataQuery = useQuery({
    queryKey: ["protocol-data", page.dataSource?.url],
    queryFn: () => page.dataSource?.url
      ? client.get<Record<string, unknown>>(page.dataSource.url.replace(/^\/+/, ""))
      : Promise.resolve({}),
    enabled: Boolean(page.dataSource?.url),
  });
  if (dataQuery.isPending && page.dataSource) {
    return <LoadingState label="加载数据..." />;
  }
  if (dataQuery.isError) {
    const message = dataQuery.error instanceof ApiError ? dataQuery.error.message : "数据加载失败";
    return <div className="text-destructive py-16 text-center text-sm">{message}</div>;
  }
  const toolbar = page.layout.slots?.toolbar ?? [];
  return (
    <TenUIFormContext.Provider value={formContext}>
      <ListPage
        header={(
          <PageHeader
            title={page.title ?? "页面"}
            refreshing={dataQuery.isFetching}
            onRefresh={() => {
              void queryClient.invalidateQueries({ queryKey: ["protocol-grid"] });
              void queryClient.invalidateQueries({ queryKey: ["protocol-tree"] });
              void dataQuery.refetch();
            }}
          >
            {toolbar.length > 0 ? (
              <div role="toolbar" aria-label="页面操作" className="flex items-center gap-2">
                {toolbar.map((child, index) => <NodeRenderer key={child.id ?? `${child.type}-${index}`} node={child} data={dataQuery.data ?? {}} />)}
              </div>
            ) : null}
          </PageHeader>
        )}
      >
        <NodeRenderer node={page.layout} data={dataQuery.data ?? {}} />
      </ListPage>
      {form && formOpen ? (
        <TenUIFormDialog
          key={formRow ? `edit-${String(formRow.id)}` : `create-${JSON.stringify(formPreset ?? {})}`}
          open
          onOpenChange={setFormOpen}
          form={form}
          row={formRow}
          preset={formPreset}
          onSaved={() => {
            if (page.dataSource?.url) void dataQuery.refetch();
            void queryClient.invalidateQueries({ queryKey: ["protocol-grid"] });
            void queryClient.invalidateQueries({ queryKey: ["protocol-tree"] });
          }}
        />
      ) : null}
    </TenUIFormContext.Provider>
  );
}

/** 递归渲染协议节点。 */
function NodeRenderer({ node, data }: { node?: TenUINode; data: Record<string, unknown> }) {
  if (!node) return null;
  switch (node.type) {
    case "page":
      return <section className="space-y-4">{children(node, data)}</section>;
    case "section":
      return <section className="space-y-4">{children(node, data)}</section>;
    case "card":
      return <section><Card><CardContent className="space-y-4 pt-6">{children(node, data)}</CardContent></Card></section>;
    case "row":
      return <div className="grid grid-cols-12 gap-4">{children(node, data)}</div>;
    case "column": {
      const span = Number(node.props?.span ?? 12);
      return <div style={{ gridColumn: `span ${Math.min(12, Math.max(1, span))}` }}>{children(node, data)}</div>;
    }
    case "toolbar":
      return <div role="toolbar" aria-label="工具栏" className="flex flex-wrap items-center gap-2">{children(node, data)}</div>;
    case "header":
      return <header><h2 className="text-lg font-semibold">{String(node.props?.title ?? "")}</h2></header>;
    case "grid":
      return <TenUIGrid node={node} />;
    case "tree":
      return <TenUITree node={node} />;
    case "form":
      return null;
    case "stats":
      return <StatsNode node={node} data={data} />;
    case "chart":
      return <ChartNode node={node} data={data} />;
    case "button":
      return <ButtonNode node={node} />;
    case "tabs":
      return <section aria-label="标签页" className="space-y-3">{children(node, data)}</section>;
    case "tab":
      return <section className="space-y-3">{children(node, data)}</section>;
    default:
      return <div className="text-muted-foreground rounded-lg border border-dashed p-4 text-sm">组件 {node.type} 尚未注册</div>;
  }
}

function children(node: TenUINode, data: Record<string, unknown>) {
  return (node.children ?? []).map((child, index) => <NodeRenderer key={child.id ?? `${child.type}-${index}`} node={child} data={data} />);
}

/** 协议按钮，创建操作交给页面表单控制器。 */
function ButtonNode({ node }: { node: TenUINode }) {
  const router = useRouter();
  const form = useTenUIForm();
  const action = node.actions?.[0];
  return (
    <Button
      variant={action?.type === "create" ? "default" : "outline"}
      type="button"
      onClick={() => {
        if (action?.type === "create") form?.openCreate();
        else if (action?.navigate) router.push(action.navigate);
      }}
    >
      {String(node.props?.label ?? node.id ?? "按钮")}
    </Button>
  );
}

/** 在布局和插槽中寻找第一个 form 节点。 */
function findForm(node?: TenUINode): TenUINode | undefined {
  if (!node) return undefined;
  if (node.type === "form") return node;
  for (const child of node.children ?? []) {
    const found = findForm(child);
    if (found) return found;
  }
  for (const children of Object.values(node.slots ?? {})) {
    for (const child of children) {
      const found = findForm(child);
      if (found) return found;
    }
  }
  return undefined;
}

/** 渲染页面数据源中的指标卡。 */
function StatsNode({ node, data }: { node: TenUINode; data: Record<string, unknown> }) {
  const stats = Array.isArray(node.props?.stats) ? node.props.stats as Array<{ label: string; field: string }> : [];
  return (
    <div className="grid gap-3 sm:grid-cols-3">
      {stats.map((stat) => (
        <Card key={stat.field}>
          <CardContent className="p-4">
            <p className="text-muted-foreground text-xs">{stat.label}</p>
            <p className="mt-1 text-xl font-semibold">{formatNumber(Number(data[stat.field]) || 0)}</p>
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

/** 渲染协议柱状趋势图。 */
function ChartNode({ node, data }: { node: TenUINode; data: Record<string, unknown> }) {
  const chart = (node.props?.chart ?? {}) as { title?: string; dataField?: string; labelField?: string; valueField?: string };
  if (!chart.dataField || !chart.labelField || !chart.valueField) return null;
  const rows = Array.isArray(data[chart.dataField]) ? data[chart.dataField] as Array<Record<string, unknown>> : [];
  const max = Math.max(1, ...rows.map((item) => Number(item[chart.valueField!]) || 0));
  return (
    <Card>
      <CardHeader><CardTitle className="text-base">{chart.title || "趋势"}</CardTitle></CardHeader>
      <CardContent>
        {rows.length === 0 ? <p className="text-muted-foreground text-sm">暂无趋势数据</p> : (
          <div className="flex h-32 items-end gap-2">
            {rows.map((item, index) => {
              const value = Number(item[chart.valueField!]) || 0;
              return (
                <div key={String(item[chart.labelField!] ?? index)} className="flex min-w-0 flex-1 flex-col items-center gap-1">
                  <span className="text-muted-foreground text-[10px]">{value}</span>
                  <div className="bg-muted/50 flex h-20 w-full items-end rounded-sm">
                    <div className="bg-primary/70 w-full rounded-sm" style={{ height: `${Math.max(4, (value / max) * 100)}%` }} />
                  </div>
                  <span className="text-muted-foreground text-[10px]">{String(item[chart.labelField!] ?? "").slice(5)}</span>
                </div>
              );
            })}
          </div>
        )}
      </CardContent>
    </Card>
  );
}


/** 递归替换协议中的 {key} 变量。 */
function resolveVariables<T>(value: T, variables?: Record<string, string | number>): T {
  if (!variables || value == null) return value;
  if (typeof value === "string") {
    let result = value as unknown as string;
    for (const [key, replacement] of Object.entries(variables)) {
      result = result.split(`{${key}}`).join(String(replacement));
    }
    return result as unknown as T;
  }
  if (Array.isArray(value)) return value.map((item) => resolveVariables(item, variables)) as T;
  if (typeof value === "object") {
    return Object.fromEntries(Object.entries(value as Record<string, unknown>).map(([key, item]) => [key, resolveVariables(item, variables)])) as T;
  }
  return value;
}
