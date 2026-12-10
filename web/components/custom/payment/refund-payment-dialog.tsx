"use client";

import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";

import { refundPaymentIntent } from "@/api/payment";
import type { PaymentIntent } from "@/api/payment";
import { ApiError } from "@/lib/client";
import { formatMoney } from "@/lib/format";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

interface RefundPaymentDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  intent: PaymentIntent | null;
  onSuccess: () => void;
}

/** 记录支付退款流水弹窗。 */
export function RefundPaymentDialog({ open, onOpenChange, intent, onSuccess }: RefundPaymentDialogProps) {
  const remaining = Math.max(0, (intent?.amount ?? 0) - (intent?.refundedAmount ?? 0));
  const [amount, setAmount] = useState(() => (remaining / 100).toFixed(2));
  const [reason, setReason] = useState("");
  const [requestId] = useState(() => crypto.randomUUID());
  const cents = Math.round(Number(amount || 0) * 100);
  const invalid = cents <= 0 || cents > remaining || !reason.trim();

  const refund = useMutation({
    mutationFn: () => {
      if (!intent) throw new Error("支付意图不存在");
      if (invalid) throw new Error("请填写有效的退款金额和原因");
      return refundPaymentIntent(intent.id, { amount: cents, reason: reason.trim(), requestId });
    },
    onSuccess: () => {
      toast.success("退款流水已记录");
      onOpenChange(false);
      onSuccess();
    },
    onError: (error) => {
      toast.error("退款失败", { description: error instanceof ApiError ? error.message : "请稍后重试" });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>记录支付退款</DialogTitle>
          <DialogDescription>可退金额 {formatMoney(remaining)}。此操作只记录退款流水，实际资金退款由业务模块完成。</DialogDescription>
        </DialogHeader>
        <div className="space-y-4">
          <div className="grid gap-2">
            <Label htmlFor="payment-refund-amount">退款金额（元）</Label>
            <Input id="payment-refund-amount" type="number" min={0} step="0.01" max={remaining / 100} value={amount} onChange={(event) => setAmount(event.target.value)} />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="payment-refund-reason">退款原因 <span className="text-destructive">*</span></Label>
            <Textarea id="payment-refund-reason" value={reason} onChange={(event) => setReason(event.target.value)} maxLength={255} placeholder="请填写退款原因" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
          <Button variant="destructive" disabled={refund.isPending || invalid} onClick={() => refund.mutate()}>确认记录</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
