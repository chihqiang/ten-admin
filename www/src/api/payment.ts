import { client } from "@/lib/client";

/** 公开支付页可展示的脱敏信息。 */
export interface PublicPayment {
  intentNo: string;
  bizType: string;
  bizNo: string;
  bizTitle: string;
  subject: string;
  amount: number;
  currency: string;
  status: string;
  expiresAt: string | null;
  paidAt: string | null;
  refundedAmount: number;
  returnUrl: string;
}

/** 公开支付接口。 */
export const paymentApi = {
  summary(token: string) {
    return client.get<PublicPayment>(`/pay/${encodeURIComponent(token)}`);
  },
  /** 登录用户使用余额支付公开支付单。 */
  payBalance(token: string) {
    return client.post<{ status: string }>(`/user/pay/${encodeURIComponent(token)}/balance`);
  },
};
