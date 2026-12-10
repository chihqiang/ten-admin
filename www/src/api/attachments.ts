/** 当前用户附件接口。 */
import { client } from "@/lib/client";

/** 当前用户上传的附件。 */
export interface UserAttachment {
  id: number;
  name: string;
  path: string;
  url: string;
  driver: string;
  bucket: string;
  mime: string;
  size: number;
  hash: string;
  width: number;
  height: number;
  uploaderType: number;
  uploaderId: number;
  uploaderName?: string;
  createdAt: string;
}

/** 当前用户附件接口。 */
export const attachmentApi = {
  upload(file: File) {
    const body = new FormData();
    body.append("file", file);
    return client.requestRaw<UserAttachment>("/attachments/upload", {
      method: "POST",
      body,
    });
  },
};
