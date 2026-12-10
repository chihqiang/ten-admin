"use client";

import { ExternalLink } from "lucide-react";

import type { AttachmentItem } from "@/api/attachments";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { formatBytes } from "@/lib/format";

interface AttachmentPreviewDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  attachment: AttachmentItem | null;
}

export function AttachmentPreviewDialog({
  open,
  onOpenChange,
  attachment,
}: AttachmentPreviewDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[95vh] overflow-y-auto p-0 sm:max-w-4xl">
        <DialogHeader className="border-b px-5 py-4">
          <div className="flex items-start justify-between gap-4 pr-8">
            <div className="min-w-0">
              <DialogTitle className="truncate">{attachment?.name}</DialogTitle>
              <DialogDescription>
                {attachment
                  ? `${attachment.mime} · ${formatBytes(attachment.size)}${
                      attachment.width && attachment.height
                        ? ` · ${attachment.width}×${attachment.height}`
                        : ""
                    }`
                  : ""}
              </DialogDescription>
            </div>
            {attachment ? (
              <Button asChild variant="outline" size="sm" className="shrink-0">
                <a href={attachment.url} target="_blank" rel="noreferrer">
                  <ExternalLink className="size-4" />
                  打开原图
                </a>
              </Button>
            ) : null}
          </div>
        </DialogHeader>

        <div className="bg-black/90 flex min-h-48 items-center justify-center p-3">
          {attachment ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img
              src={attachment.url}
              alt={attachment.name}
              className="max-h-[72vh] max-w-full object-contain"
            />
          ) : null}
        </div>
      </DialogContent>
    </Dialog>
  );
}
