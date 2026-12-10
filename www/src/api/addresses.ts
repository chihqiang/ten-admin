/** 当前用户的收货地址接口。 */
import { client } from "@/lib/client";

/** 收货地址；省市区名称由后端根据编码生成快照。 */
export interface UserAddress {
  /** 地址 ID。 */
  id: number;
  /** 所属用户 ID。 */
  userId: number;
  /** 省代码。 */
  provinceCode: string;
  /** 市代码。 */
  cityCode: string;
  /** 区县代码。 */
  districtCode: string;
  /** 省名称快照。 */
  province: string;
  /** 市名称快照。 */
  city: string;
  /** 区县名称快照。 */
  district: string;
  /** 收货人。 */
  receiver: string;
  /** 联系电话。 */
  phone: string;
  /** 详细地址。 */
  detail: string;
  /** 邮政编码。 */
  postalCode: string;
  /** 是否默认地址。 */
  isDefault: boolean;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 新增/编辑收货地址的请求体。 */
export interface AddressPayload {
  /** 收货人。 */
  receiver: string;
  /** 联系电话。 */
  phone: string;
  /** 省代码。 */
  provinceCode: string;
  /** 市代码。 */
  cityCode: string;
  /** 区县代码。 */
  districtCode: string;
  /** 详细地址。 */
  detail: string;
  /** 邮政编码。 */
  postalCode: string;
  /** 是否设为默认地址；仅新增时使用。 */
  isDefault?: boolean;
}

/** 当前用户收货地址接口。 */
export const addressApi = {
  /** 查询全部收货地址，默认地址排在最前。 */
  list() {
    return client.get<UserAddress[]>("/user/addresses");
  },
  /** 新增收货地址。 */
  create(payload: AddressPayload) {
    return client.post<UserAddress>("/user/addresses", payload);
  },
  /** 编辑指定收货地址。 */
  update(id: number, payload: AddressPayload) {
    return client.put<UserAddress>(`/user/addresses/${id}`, payload);
  },
  /** 删除指定收货地址。 */
  remove(id: number) {
    return client.delete<{ ok: boolean }>(`/user/addresses/${id}`);
  },
  /** 设为默认收货地址。 */
  setDefault(id: number) {
    return client.put<{ ok: boolean }>(`/user/addresses/${id}/default`);
  },
};
