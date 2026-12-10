"use client";

import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2, Link2 } from "lucide-react";
import { toast } from "sonner";

import { importImageFromRemote } from "@/api/attachments";
import { ApiError } from "@/lib/client";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";

interface ImportImageFromRemoteDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/** 远程图片导入框：由后端下载并转存为附件。 */
export function ImportImageFromRemoteDialog({ open, onOpenChange }: ImportImageFromRemoteDialogProps) {
  const queryClient = useQueryClient();
  const [url, setUrl] = useState("");
  const mutation = useMutation({
    mutationFn: () => importImageFromRemote(url.trim()),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["attachments"] });
      toast.success("图片已导入");
      setUrl("");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "导入失败，请检查图片地址";
      toast.error("导入失败", { description: message });
    },
  });

  const submit = () => {
    if (!url.trim()) {
      toast.error("请输入图片地址");
      return;
    }
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>导入远程图片</DialogTitle>
          <DialogDescription>
            输入公网图片地址，服务端会下载并转存为附件。
          </DialogDescription>
        </DialogHeader>
        <div className="space-y-2">
          <label htmlFor="remote-image-url" className="text-sm font-medium">图片地址</label>
          <Input
            id="remote-image-url"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com/image.png"
            onKeyDown={(event) => {
              if (event.key === "Enter") submit();
            }}
          />
        </div>
        <DialogFooter>
          <Button variant="outline" disabled={mutation.isPending} onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button disabled={mutation.isPending} onClick={submit}>
            {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : <Link2 className="size-4" />}
            导入
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
