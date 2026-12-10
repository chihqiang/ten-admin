"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { listPaymentTransactions } from "@/api/payment";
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

/** 支付交易列表。 */
export default function PaymentTransactionsPage() {
  const [keyword, setKeyword] = useState("");
  const [status, setStatus] = useState("");
  const [page, setPage] = useState(1);
  const debouncedKeyword = useDebouncedValue(keyword);
  const params = useMemo(
    () => ({ page, size: 20, keyword: debouncedKeyword || undefined, status: status || undefined }),
    [page, debouncedKeyword, status]
  );
  const query = useQuery({
    queryKey: ["payment", "transactions", params],
    queryFn: () => listPaymentTransactions(params),
    placeholderData: keepPreviousData,
  });
  const rows = query.data?.list ?? [];

  return (
    <ListPage
      header={
        <PageHeader
          title="支付交易"
          description="每次渠道支付尝试和结果。"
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
            placeholder="交易号、支付单号、业务单号"
            containerClassName="w-72"
          />
          <Select value={status || "all"} onValueChange={(value) => { setStatus(value === "all" ? "" : value); setPage(1); }}>
            <SelectTrigger className="w-36"><SelectValue placeholder="状态" /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部状态</SelectItem>
              <SelectItem value="created">已创建</SelectItem>
              <SelectItem value="pending">支付中</SelectItem>
              <SelectItem value="paid">已支付</SelectItem>
              <SelectItem value="failed">失败</SelectItem>
              <SelectItem value="closed">已关闭</SelectItem>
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
                <TableHead>交易号</TableHead>
                <TableHead>支付意图号</TableHead>
                <TableHead>业务单号</TableHead>
                <TableHead>渠道</TableHead>
                <TableHead>金额</TableHead>
                <TableHead>状态</TableHead>
                <TableHead className="hidden md:table-cell">时间</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {query.isPending ? (
                <TableRow><TableCell colSpan={7} className="text-muted-foreground py-10 text-center">加载中...</TableCell></TableRow>
              ) : query.isError ? (
                <TableRow><TableCell colSpan={7} className="text-destructive py-10 text-center">支付交易加载失败</TableCell></TableRow>
              ) : rows.length === 0 ? (
                <TableRow><TableCell colSpan={7} className="text-muted-foreground py-10 text-center">暂无支付交易</TableCell></TableRow>
              ) : rows.map((item) => (
                <TableRow key={item.id}>
                  <TableCell className="font-mono text-xs">{item.transactionNo}</TableCell>
                  <TableCell className="font-mono text-xs"><Link className="text-primary hover:underline" href={`/payment/intents/${item.intentId}`}>{item.intentNo}</Link></TableCell>
                  <TableCell className="font-mono text-xs">{item.bizNo}</TableCell>
                  <TableCell>{item.channel === "balance" ? "余额" : item.channel}</TableCell>
                  <TableCell>{formatMoney(item.amount)}</TableCell>
                  <TableCell><PaymentStatusBadge status={item.status} /></TableCell>
                  <TableCell className="text-muted-foreground hidden text-xs md:table-cell">{formatDateTime(item.createdAt)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <ListPagination page={page} size={20} total={query.data?.total ?? 0} onPageChange={setPage} />
        </CardContent>
      </Card>
    </ListPage>
  );
}
