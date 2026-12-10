/** 行政区划级联接口。 */
import { client } from "@/lib/client";

/** 行政区划节点。 */
export interface Region {
  /** 区划 ID。 */
  id: number;
  /** 区划编码。 */
  code: string;
  /** 父级编码；根节点为 0。 */
  parentCode: string;
  /** 区划名称。 */
  name: string;
  /** 层级：1 省，2 市，3 区县。 */
  level: number;
  /** 是否还有下一级。 */
  hasChildren?: boolean;
}

/** 行政区划接口。 */
export const regionApi = {
  /** 查询指定父级的下一级区划；默认查省级。 */
  children(parentCode = "0") {
    return client.get<Region[]>(`/regions?parentCode=${encodeURIComponent(parentCode)}`);
  },
};
