import { Badge } from "@/components/ui/badge";

/** 支付状态文案。 */
const LABELS: Record<string, string> = {
  pending: "待支付",
  paying: "支付中",
  paid: "已支付",
  closed: "已关闭",
  expired: "已过期",
  partially_refunded: "部分退款",
  refunded: "已退款",
  created: "已创建",
  failed: "失败",
  succeeded: "退款成功",
};

/** 支付状态徽标。 */
export function PaymentStatusBadge({ status }: { status: string }) {
  const variant = status === "paid" || status === "succeeded"
    ? "default"
    : status === "failed" || status === "expired"
      ? "destructive"
      : "secondary";
  return <Badge variant={variant}>{LABELS[status] ?? status}</Badge>;
}
