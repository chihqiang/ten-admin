/** 当前用户资产流水接口。 */
import { client } from "@/lib/client";

/** 资产类型：1 积分，2 余额。 */
export const AssetType = {
  Points: 1,
  Balance: 2,
} as const;

export type AssetType = (typeof AssetType)[keyof typeof AssetType];

/** 一条资产变动记录。 */
export interface AssetLog {
  id: number;
  userId: number;
  assetType: AssetType;
  changeAmount: number;
  beforeAmount: number;
  afterAmount: number;
  reason: string;
  bizType: string;
  bizId: string;
  operatorType: number;
  operatorId: number;
  createdAt: string;
}

/** 分页结果。 */
export interface AssetPage {
  list: AssetLog[];
  page: number;
  size: number;
  total: number;
}

/** 资产流水接口。 */
export const assetApi = {
  list(page = 1, size = 10, assetType?: AssetType) {
    const params = new URLSearchParams({ page: String(page), size: String(size) });
    if (assetType) params.set("assetType", String(assetType));
    return client.get<AssetPage>(`/user/assets/logs?${params.toString()}`);
  },
};
