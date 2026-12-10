/**
 * 通用支付管理 API。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 支付意图。 */
export interface PaymentIntent {
  id: number;
  intentNo: string;
  bizType: string;
  bizId: number;
  bizNo: string;
  bizTitle: string;
  payerType: number;
  payerId: number;
  amount: number;
  paidAmount: number;
  refundedAmount: number;
  currency: string;
  subject: string;
  status: string;
  expiresAt: string | null;
  paidAt: string | null;
  createdAt: string;
}

/** 支付交易。 */
export interface PaymentTransaction {
  id: number;
  transactionNo: string;
  intentId: number;
  intentNo: string;
  bizType: string;
  bizNo: string;
  channel: string;
  amount: number;
  status: string;
  createdAt: string;
  paidAt: string | null;
}

/** 支付退款。 */
export interface PaymentRefund {
  id: number;
  refundNo: string;
  intentId: number;
  intentNo: string;
  bizType: string;
  bizNo: string;
  channel: string;
  amount: number;
  reason: string;
  status: string;
  createdAt: string;
  succeededAt: string | null;
}

/** 支付审计事件。 */
export interface PaymentEvent {
  id: number;
  intentId: number;
  event: string;
  actorType: number;
  actorId: number;
  message: string;
  createdAt: string;
}

/** 支付意图详情。 */
export interface PaymentIntentDetail {
  intent: PaymentIntent;
  transactions: PaymentTransaction[];
  refunds: PaymentRefund[];
  events: PaymentEvent[];
}

/** 发起退款参数。 */
export interface PaymentRefundParams {
  amount: number;
  reason: string;
  requestId: string;
}

/** 支付列表查询参数。 */
export interface PaymentListParams {
  page: number;
  size: number;
  keyword?: string;
  status?: string;
  bizType?: string;
}

function queryString(params: PaymentListParams) {
  const search = new URLSearchParams({ page: String(params.page), size: String(params.size) });
  if (params.keyword) search.set("keyword", params.keyword);
  if (params.status) search.set("status", params.status);
  if (params.bizType) search.set("bizType", params.bizType);
  return search.toString();
}

/** 支付意图列表。 */
export function listPaymentIntents(params: PaymentListParams) {
  return client.get<PageResult<PaymentIntent>>(`payments/intents?${queryString(params)}`);
}

/** 支付意图详情。 */
export function getPaymentIntent(id: number) {
  return client.get<PaymentIntentDetail>(`payments/intents/${id}`);
}

/** 从支付意图发起退款。 */
export function refundPaymentIntent(id: number, params: PaymentRefundParams) {
  return client.post<PaymentRefund>(`payments/intents/${id}/refund`, params);
}

/** 支付交易列表。 */
export function listPaymentTransactions(params: PaymentListParams) {
  return client.get<PageResult<PaymentTransaction>>(`payments/transactions?${queryString(params)}`);
}

/** 支付退款列表。 */
export function listPaymentRefunds(params: PaymentListParams) {
  return client.get<PageResult<PaymentRefund>>(`payments/refunds?${queryString(params)}`);
}
