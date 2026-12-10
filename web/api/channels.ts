import { client } from "@/lib/client";

/** 全局渠道。 */
export interface ChannelItem {
  id: number;
  code: string;
  name: string;
  sort: number;
  status: number;
  createdAt: string;
  updatedAt: string;
}

/** 新增/编辑渠道请求。 */
export interface ChannelPayload {
  code: string;
  name: string;
  sort: number;
  status: number;
}

/** 渠道列表。 */
export function listChannels() {
  return client.get<ChannelItem[]>("system/channels");
}

/** 新增渠道。 */
export function createChannel(payload: ChannelPayload) {
  return client.post<ChannelItem>("system/channels", payload);
}

/** 编辑渠道。 */
export function updateChannel(id: number, payload: ChannelPayload) {
  return client.put<ChannelItem>(`system/channels/${id}`, payload);
}

/** 删除渠道。 */
export function deleteChannel(id: number) {
  return client.delete<{ ok: boolean }>(`system/channels/${id}`);
}
