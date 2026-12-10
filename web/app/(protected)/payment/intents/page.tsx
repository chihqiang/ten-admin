"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { listPaymentIntents } from "@/api/payment";
import { ListPage } from "@/components/common/list-page";
import { ListPagination } from "@/components/common/list-pagination";
import { PageHeader } from "@/components/common/page-header";
import { SearchInput } from "@/components/common/search-input";
import { PaymentStatusBadge } from "@/components/custom/payment/payment-status";
import { Card, CardContent } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { formatDateTime, formatMoney } from "@/lib/format";

/** 支付意图列表。 */
export default function PaymentIntentsPage() {
  const [keyword, setKeyword] = useState("");
  const [status, setStatus] = useState("");
  const [page, setPage] = useState(1);
  const debouncedKeyword = useDebouncedValue(keyword);
  const params = useMemo(
    () => ({ page, size: 20, keyword: debouncedKeyword || undefined, status: status || undefined }),
    [page, debouncedKeyword, status]
  );
  const query = useQuery({
    queryKey: ["payment", "intents", params],
    queryFn: () => listPaymentIntents(params),
    placeholderData: keepPreviousData,
  });

  return (
    <ListPage
      header={
        <PageHeader
          title="支付意图"
          description="通用支付单与业务收款状态。"
          refreshing={query.isFetching}
          onRefresh={() => void query.refetch()}
        />
      }
      filters={
        <>
          <SearchInput
            value={keyword}
            onChange={(event) => {
              setKeyword(event.target.value);
              setPage(1);
            }}
            placeholder="支付单号、业务单号"
            containerClassName="w-64"
          />
          <Select value={status || "all"} onValueChange={(value) => { setStatus(value === "all" ? "" : value); setPage(1); }}>
            <SelectTrigger className="w-36"><SelectValue placeholder="状态" /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              <SelectItem value="pending">待支付</SelectItem>
              <SelectItem value="paid">已支付</SelectItem>
              <SelectItem value="closed">已关闭</SelectItem>
              <SelectItem value="expired">已过期</SelectItem>
              <SelectItem value="partially_refunded">部分退款</SelectItem>
              <SelectItem value="refunded">已退款</SelectItem>
            </SelectContent>
          </Select>
        </>
      }
    >
      <Card>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>支付意图号</TableHead>
                <TableHead>业务单号</TableHead>
                <TableHead>标题</TableHead>
                <TableHead>金额</TableHead>
                <TableHead>状态</TableHead>
                <TableHead className="hidden md:table-cell">创建时间</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <PaymentRows query={query} />
            </TableBody>
          </Table>
          <ListPagination page={page} size={20} total={query.data?.total ?? 0} onPageChange={setPage} />
        </CardContent>
      </Card>
    </ListPage>
  );
}

/** 支付意图数据行。 */
function PaymentRows({ query }: { query: ReturnType<typeof useQuery> }) {
  if (query.isPending) return <TableRow><TableCell colSpan={6} className="text-muted-foreground py-10 text-center">加载中...</TableCell></TableRow>;
  if (query.isError) return <TableRow><TableCell colSpan={6} className="text-destructive py-10 text-center">支付意图加载失败</TableCell></TableRow>;
  const list = (query.data as { list?: Array<Record<string, unknown>> } | undefined)?.list ?? [];
  if (list.length === 0) return <TableRow><TableCell colSpan={6} className="text-muted-foreground py-10 text-center">暂无支付意图</TableCell></TableRow>;
  return list.map((item) => (
    <TableRow key={String(item.id)}>
      <TableCell className="font-mono text-xs"><Link className="text-primary hover:underline" href={`/payment/intents/${String(item.id)}`}>{String(item.intentNo)}</Link></TableCell>
      <TableCell className="font-mono text-xs">{String(item.bizNo)}</TableCell>
      <TableCell>{String(item.subject || item.bizTitle || "-")}</TableCell>
      <TableCell>{formatMoney(Number(item.amount))}</TableCell>
      <TableCell><PaymentStatusBadge status={String(item.status)} /></TableCell>
      <TableCell className="text-muted-foreground hidden text-xs md:table-cell">{formatDateTime(String(item.createdAt))}</TableCell>
    </TableRow>
  ));
}
