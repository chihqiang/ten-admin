"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft } from "lucide-react";

import { getPaymentIntent } from "@/api/payment";
import { PermissionButton } from "@/components/common/permission-button";
import { RefundPaymentDialog } from "@/components/custom/payment/refund-payment-dialog";
import { PERMISSIONS } from "@/types/auth";
import { ListPage } from "@/components/common/list-page";
import { PageHeader } from "@/components/common/page-header";
import { PaymentStatusBadge } from "@/components/custom/payment/payment-status";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { formatDateTime, formatMoney } from "@/lib/format";

const EVENT_LABELS: Record<string, string> = {
  created: "创建支付意图",
  paid: "支付成功",
  pay_failed: "支付失败",
  closed: "支付关闭",
  expired: "支付过期",
  refund_created: "发起退款",
  refund_failed: "退款失败",
  refund_succeeded: "退款成功",
};
import { useState } from "react";

/** 支付意图详情。 */
export default function PaymentIntentDetailPage() {
  const params = useParams<{ id: string }>();
  const id = Number(params.id);
  const queryClient = useQueryClient();
  const [refundOpen, setRefundOpen] = useState(false);
  const query = useQuery({
    queryKey: ["payment", "intent", id],
    queryFn: () => getPaymentIntent(id),
    enabled: Number.isFinite(id) && id > 0,
  });
  const detail = query.data;
  const intent = detail?.intent;

  return (
    <ListPage
      header={
        <div className="space-y-3">
          <Link href="/payment/intents" className="text-muted-foreground hover:text-foreground inline-flex items-center gap-1 text-sm"><ArrowLeft className="size-4" /> 返回支付意图</Link>
          <PageHeader title="支付详情" description={intent?.intentNo} refreshing={query.isFetching} onRefresh={() => void query.refetch()}>
            {intent && (intent.status === "paid" || intent.status === "partially_refunded") ? (
              <PermissionButton type="button" size="sm" variant="destructive" permission={PERMISSIONS.paymentRefundCreate} onClick={() => setRefundOpen(true)}>发起退款</PermissionButton>
            ) : null}
          </PageHeader>
        </div>
      }
    >
      {query.isPending ? <Card><CardContent className="text-muted-foreground py-10 text-center">加载中...</CardContent></Card>
        : query.isError || !intent ? <Card><CardContent className="text-destructive py-10 text-center">支付意图加载失败</CardContent></Card>
        : (
          <div className="space-y-4">
            <Card>
              <CardHeader><CardTitle className="text-base">基本信息</CardTitle></CardHeader>
              <CardContent className="grid gap-4 text-sm sm:grid-cols-2 lg:grid-cols-4">
                <div><div className="text-muted-foreground text-xs">状态</div><div className="mt-1"><PaymentStatusBadge status={intent.status} /></div></div>
                <div><div className="text-muted-foreground text-xs">业务单号</div><div className="mt-1 font-mono">{intent.bizNo}</div></div>
                <div><div className="text-muted-foreground text-xs">业务类型</div><div className="mt-1">{intent.bizType}</div></div>
                <div><div className="text-muted-foreground text-xs">标题</div><div className="mt-1">{intent.subject || intent.bizTitle || "-"}</div></div>
                <div><div className="text-muted-foreground text-xs">应付金额</div><div className="mt-1 font-medium">{formatMoney(intent.amount)}</div></div>
                <div><div className="text-muted-foreground text-xs">已支付</div><div className="mt-1">{formatMoney(intent.paidAmount)}</div></div>
                <div><div className="text-muted-foreground text-xs">已退款</div><div className="mt-1 text-red-500">{formatMoney(intent.refundedAmount)}</div></div>
                <div><div className="text-muted-foreground text-xs">创建时间</div><div className="mt-1">{formatDateTime(intent.createdAt)}</div></div>
                <div><div className="text-muted-foreground text-xs">过期时间</div><div className="mt-1">{intent.expiresAt ? formatDateTime(intent.expiresAt) : "-"}</div></div>
                <div><div className="text-muted-foreground text-xs">支付时间</div><div className="mt-1">{intent.paidAt ? formatDateTime(intent.paidAt) : "-"}</div></div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader><CardTitle className="text-base">支付交易</CardTitle></CardHeader>
              <CardContent>
                <Table>
                  <TableHeader><TableRow><TableHead>交易号</TableHead><TableHead>渠道</TableHead><TableHead>金额</TableHead><TableHead>状态</TableHead><TableHead>时间</TableHead></TableRow></TableHeader>
                  <TableBody>
                    {(detail?.transactions ?? []).length === 0 ? <TableRow><TableCell colSpan={5} className="text-muted-foreground py-8 text-center">暂无支付交易</TableCell></TableRow>
                      : (detail?.transactions ?? []).map((item) => (
                        <TableRow key={item.id}>
                          <TableCell className="font-mono text-xs">{item.transactionNo}</TableCell>
                          <TableCell>{item.channel === "balance" ? "余额" : item.channel}</TableCell>
                          <TableCell>{formatMoney(item.amount)}</TableCell>
                          <TableCell><PaymentStatusBadge status={item.status} /></TableCell>
                          <TableCell className="text-muted-foreground text-xs">{formatDateTime(item.createdAt)}</TableCell>
                        </TableRow>
                      ))}
                  </TableBody>
                </Table>
              </CardContent>
            </Card>

            <Card>
              <CardHeader><CardTitle className="text-base">支付时间线</CardTitle></CardHeader>
              <CardContent>
                {(detail?.events ?? []).length === 0 ? <p className="text-muted-foreground py-6 text-center text-sm">暂无审计事件</p> : (
                  <ol className="relative space-y-5 border-l border-border pl-5">
                    {(detail?.events ?? []).map((event) => (
                      <li key={event.id} className="relative">
                        <span className="bg-primary absolute -left-[25px] top-1.5 size-2 rounded-full" />
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <span className="text-sm font-medium">{EVENT_LABELS[event.event] ?? event.event}</span>
                          <span className="text-muted-foreground text-xs">{formatDateTime(event.createdAt)}</span>
                        </div>
                        {event.message ? <p className="text-muted-foreground mt-1 text-xs">{event.message}</p> : null}
                      </li>
                    ))}
                  </ol>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader><CardTitle className="text-base">退款记录</CardTitle></CardHeader>
              <CardContent>
                <Table>
                  <TableHeader><TableRow><TableHead>退款单号</TableHead><TableHead>金额</TableHead><TableHead>原因</TableHead><TableHead>状态</TableHead><TableHead>时间</TableHead></TableRow></TableHeader>
                  <TableBody>
                    {(detail?.refunds ?? []).length === 0 ? <TableRow><TableCell colSpan={5} className="text-muted-foreground py-8 text-center">暂无退款记录</TableCell></TableRow>
                      : (detail?.refunds ?? []).map((item) => (
                        <TableRow key={item.id}>
                          <TableCell className="font-mono text-xs">{item.refundNo}</TableCell>
                          <TableCell>{formatMoney(item.amount)}</TableCell>
                          <TableCell className="max-w-[240px] truncate">{item.reason || "-"}</TableCell>
                          <TableCell><PaymentStatusBadge status={item.status} /></TableCell>
                          <TableCell className="text-muted-foreground text-xs">{formatDateTime(item.createdAt)}</TableCell>
                        </TableRow>
                      ))}
                  </TableBody>
                </Table>
              </CardContent>
            </Card>
          </div>
        )}
      <RefundPaymentDialog
        key={`${id}-${refundOpen}`}
        open={refundOpen}
        onOpenChange={setRefundOpen}
        intent={intent ?? null}
        onSuccess={() => void queryClient.invalidateQueries({ queryKey: ["payment"] })}
      />
    </ListPage>
  );
}
