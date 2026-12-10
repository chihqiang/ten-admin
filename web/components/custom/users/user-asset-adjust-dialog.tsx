"use client";

import { useEffect, useRef } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { adjustUserAsset } from "@/api/users";
import type { AdjustableAssetType, UserItem } from "@/api/users";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { ApiError } from "@/lib/client";
import { formatMoney, formatNumber } from "@/lib/format";

/** 后端单笔调账上限，余额单位为分，积分单位为个。 */
const MAX_AMOUNT = 1_000_000_000_000;

/**
 * 解析带符号的调账数量：
 * - balance：输入元，返回分（正数增加、负数扣减）；
 * - points：输入积分，返回积分（正数增加、负数扣减）。
 */
function parseSignedAmount(
  value: string,
  assetType: AdjustableAssetType
): number | null {
  const normalized = value.trim();
  if (assetType === "points") {
    if (!/^-?\d+$/.test(normalized)) return null;
    const points = Number(normalized);
    if (
      !Number.isSafeInteger(points) ||
      points === 0 ||
      Math.abs(points) > MAX_AMOUNT
    ) {
      return null;
    }
    return points;
  }

  if (!/^-?\d+(\.\d{1,2})?$/.test(normalized)) return null;
  const negative = normalized.startsWith("-");
  const unsigned = negative ? normalized.slice(1) : normalized;
  const [integer, decimal = ""] = unsigned.split(".");
  const cents = Number(integer) * 100 + Number((decimal + "00").slice(0, 2));
  if (!Number.isSafeInteger(cents) || cents === 0 || cents > MAX_AMOUNT) {
    return null;
  }
  return negative ? -cents : cents;
}

const assetAdjustSchema = z
  .object({
    assetType: z.enum(["balance", "points"]),
    amount: z.string().trim().min(1, "请输入调账数量"),
    reason: z
      .string()
      .trim()
      .min(1, "请填写调账原因")
      .max(255, "调账原因最多 255 个字符"),
  })
  .superRefine((values, ctx) => {
    if (parseSignedAmount(values.amount, values.assetType) !== null) return;
    ctx.addIssue({
      code: "custom",
      path: ["amount"],
      message:
        values.assetType === "balance"
          ? "请输入非 0 金额，最多两位小数；负数表示扣减"
          : "请输入非 0 整数积分；负数表示扣减",
    });
  });

type AssetAdjustValues = z.infer<typeof assetAdjustSchema>;

/** 生成一次调账使用的幂等键，避免网络重试导致重复入账。 */
function newIdempotencyKey() {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `asset-adjust-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

interface UserAssetAdjustDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: UserItem | null;
}

function formatAsset(value: number, assetType: AdjustableAssetType) {
  return assetType === "balance" ? formatMoney(value) : `${formatNumber(value)} 积分`;
}

export function UserAssetAdjustDialog({
  open,
  onOpenChange,
  user,
}: UserAssetAdjustDialogProps) {
  const queryClient = useQueryClient();
  const idempotencyKeyRef = useRef<string>(newIdempotencyKey());
  const form = useForm<AssetAdjustValues>({
    resolver: zodResolver(assetAdjustSchema),
    defaultValues: { assetType: "balance", amount: "", reason: "" },
  });

  useEffect(() => {
    if (!open) return;
    form.reset({ assetType: "balance", amount: "", reason: "" });
    idempotencyKeyRef.current = newIdempotencyKey();
  }, [open, form]);

  const assetType = useWatch({ control: form.control, name: "assetType" });
  const amountValue = useWatch({ control: form.control, name: "amount" });
  const signedAmount = parseSignedAmount(amountValue ?? "", assetType) ?? 0;
  const currentAmount =
    assetType === "balance" ? (user?.balance ?? 0) : (user?.points ?? 0);
  const afterAmount = currentAmount + signedAmount;
  const assetLabel = assetType === "balance" ? "余额" : "积分";

  const mutation = useMutation({
    mutationFn: (values: AssetAdjustValues) => {
      if (!user) throw new Error("用户不存在");
      const amount = parseSignedAmount(values.amount, values.assetType);
      if (amount === null) throw new Error("请输入正确的调账数量");
      return adjustUserAsset(user.id, {
        assetType: values.assetType,
        amount,
        reason: values.reason.trim(),
        idempotencyKey: idempotencyKeyRef.current,
      });
    },
    onSuccess: (result) => {
      void queryClient.invalidateQueries({ queryKey: ["users"] });
      void queryClient.invalidateQueries({ queryKey: ["user-asset-logs", user?.id] });
      const label = result.assetType === "balance" ? "余额" : "积分";
      const after = formatAsset(result.afterAmount, result.assetType);
      toast.success(`${label}已${result.changeAmount >= 0 ? "增加" : "扣减"}`, {
        description: `当前${label} ${after}`,
      });
      onOpenChange(false);
    },
    onError: (error) => {
      const message =
        error instanceof ApiError
          ? error.message
          : error instanceof Error
            ? error.message
            : "调账失败，请稍后重试";
      toast.error("调账失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>资产调账</DialogTitle>
          <DialogDescription>
            用户{" "}
            <span className="text-foreground font-medium">{user?.username ?? ""}</span>
            ，当前余额 {formatMoney(user?.balance ?? 0)}，积分{" "}
            {formatNumber(user?.points ?? 0)}。
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <FormField
              control={form.control}
              name="assetType"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>资产类型</FormLabel>
                  <Select
                    value={field.value}
                    onValueChange={(value) => {
                      field.onChange(value);
                      form.setValue("amount", "");
                      form.clearErrors("amount");
                    }}
                  >
                    <FormControl>
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="balance">余额</SelectItem>
                      <SelectItem value="points">积分</SelectItem>
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="amount"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>
                    调账{assetType === "balance" ? "金额（元）" : "积分"}
                  </FormLabel>
                  <FormControl>
                    <Input
                      inputMode={assetType === "balance" ? "decimal" : "numeric"}
                      autoComplete="off"
                      placeholder={
                        assetType === "balance" ? "100.00 或 -100.00" : "100 或 -100"
                      }
                      {...field}
                    />
                  </FormControl>
                  <FormDescription>
                    正数增加，负数扣减；
                    {assetType === "balance" ? "最多两位小数。" : "必须是整数。"}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="reason"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>调账原因</FormLabel>
                  <FormControl>
                    <Textarea
                      rows={2}
                      maxLength={255}
                      placeholder="例如：后台充值、活动补偿、积分修正"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="bg-muted/50 space-y-1 rounded-lg p-3 text-sm">
              <div className="flex items-center justify-between gap-4">
                <span className="text-muted-foreground">当前{assetLabel}</span>
                <span className="font-mono">{formatAsset(currentAmount, assetType)}</span>
              </div>
              <div className="flex items-center justify-between gap-4">
                <span className="text-muted-foreground">调账后{assetLabel}</span>
                <span
                  className={
                    afterAmount < 0 ? "text-destructive font-mono" : "font-mono"
                  }
                >
                  {formatAsset(afterAmount, assetType)}
                </span>
              </div>
              {afterAmount < 0 ? (
                <p className="text-destructive text-xs">
                  扣减后{assetLabel}为负，提交会被拒绝。
                </p>
              ) : null}
            </div>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={mutation.isPending}
                onClick={() => onOpenChange(false)}
              >
                取消
              </Button>
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
                确认调账
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
