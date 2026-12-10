"use client";

import { Copy, ExternalLink } from "lucide-react";
import { toast } from "sonner";

import type { AttachmentItem } from "@/api/attachments";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { copyURL } from "@/lib/clipboard";
import { formatBytes, formatDateTime } from "@/lib/format";

interface AttachmentDetailDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  attachment: AttachmentItem | null;
}

export function AttachmentDetailDialog({
  open,
  onOpenChange,
  attachment,
}: AttachmentDetailDialogProps) {
  const copy = async () => {
    if (!attachment) return;
    if (await copyURL(attachment.url)) {
      toast.success("链接已复制");
    } else {
      toast.error("复制失败", { description: "浏览器不允许访问剪贴板。" });
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle className="break-all">{attachment?.name ?? "附件详情"}</DialogTitle>
          <DialogDescription>附件的存储、尺寸和上传信息。</DialogDescription>
        </DialogHeader>

        {attachment ? (
          <div className="space-y-4">
            <div className="bg-muted flex max-h-48 items-center justify-center overflow-hidden rounded-lg border">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img
                src={attachment.url}
                alt={attachment.name}
                className="max-h-48 w-full object-contain"
              />
            </div>

            <div className="flex flex-wrap gap-2">
              <Badge variant="outline">{attachment.mime}</Badge>
              <Badge variant="secondary">{formatBytes(attachment.size)}</Badge>
              <Badge variant="outline">{attachment.driver}</Badge>
              {attachment.bucket ? <Badge variant="outline">{attachment.bucket}</Badge> : null}
              {attachment.deduplicated ? <Badge variant="secondary">秒传</Badge> : null}
            </div>

            <dl className="grid gap-3 text-sm">
              <Detail label="附件 ID" value={`#${attachment.id}`} mono />
              <Detail
                label="图片尺寸"
                value={
                  attachment.width && attachment.height
                    ? `${attachment.width}×${attachment.height}`
                    : "-"
                }
              />
              <Detail label="上传人" value={attachment.uploaderName || `#${attachment.uploaderId}`} />
              <Detail label="来源" value={attachment.uploaderType === 2 ? "C 端用户" : "后台账号"} />
              <Detail label="上传时间" value={formatDateTime(attachment.createdAt)} />
              <Detail label="存储桶" value={attachment.bucket || "-"} mono />
              <Detail label="存储路径" value={attachment.path || "-"} mono />
              <Detail label="文件哈希" value={attachment.hash || "-"} mono />
              <Detail label="访问地址" value={attachment.url || "-"} mono />
            </dl>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => void copy()}>
                <Copy className="size-4" />
                复制链接
              </Button>
              <Button asChild>
                <a href={attachment.url} target="_blank" rel="noreferrer">
                  <ExternalLink className="size-4" />
                  打开原图
                </a>
              </Button>
            </DialogFooter>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}

function Detail({
  label,
  value,
  mono = false,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div className="grid gap-1 border-b pb-3 last:border-0">
      <dt className="text-muted-foreground text-xs">{label}</dt>
      <dd className={`break-all ${mono ? "font-mono text-xs" : ""}`}>{value}</dd>
    </div>
  );
}
