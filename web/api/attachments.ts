/**
 * 附件管理 API。
 *
 * 提供附件列表、上传和删除；附件元数据包含存储驱动、类型、尺寸和上传人。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 附件列表项。 */
export interface AttachmentItem {
  /** 附件 ID。 */
  id: number;
  /** 原始文件名。 */
  name: string;
  /** 存储路径。 */
  path: string;
  /** 可访问 URL。 */
  url: string;
  /** 存储驱动，例如 local / s3。 */
  driver: string;
  /** 存储桶；local 驱动为空。 */
  bucket: string;
  /** MIME 类型。 */
  mime: string;
  /** 文件大小，单位字节。 */
  size: number;
  /** 文件内容哈希，用于去重。 */
  hash: string;
  /** 图片宽度；非图片为 0。 */
  width: number;
  /** 图片高度；非图片为 0。 */
  height: number;
  /** 上传人类型：1 后台账号，2 C 端用户。 */
  uploaderType: number;
  /** 上传人 ID。 */
  uploaderId: number;
  /** 上传人名称。 */
  uploaderName?: string;
  /** 是否命中已有附件去重。 */
  deduplicated?: boolean;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 附件列表查询参数。 */
export interface AttachmentListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配文件名。 */
  keyword?: string;
  /** 按 MIME 类型筛选。 */
  mime?: string;
}

/** 分页查询附件列表。 */
export function listAttachments(params: AttachmentListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.mime) searchParams.set("mime", params.mime);

  return client.get<PageResult<AttachmentItem>>(`attachments?${searchParams.toString()}`);
}

/** 上传附件。 */
export function uploadAttachment(file: File) {
  const body = new FormData();
  body.append("file", file);
  return client.post<AttachmentItem>("attachments/upload", body);
}

/** 删除附件。 */
export function deleteAttachment(id: number) {
  return client.delete<{ ok: boolean }>(`attachments/${id}`);
}


/** 后端下载远程图片并转存为附件。 */
export function importImageFromRemote(url: string) {
  return client.post<AttachmentItem>("attachments/remote", { url });
}
