"use client";

import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { toast } from "sonner";

import { ApiError } from "@/lib/client";
import { createChannel, updateChannel } from "@/api/channels";
import type { ChannelItem, ChannelPayload } from "@/api/channels";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

interface ChannelFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  channel?: ChannelItem | null;
  onSaved: () => void;
}

/** 渠道新增/编辑弹窗。 */
export function ChannelFormDialog({ open, onOpenChange, channel, onSaved }: ChannelFormDialogProps) {
  const [values, setValues] = useState<ChannelPayload>(() => ({
    code: channel?.code ?? "",
    name: channel?.name ?? "",
    sort: channel?.sort ?? 0,
    status: channel?.status ?? 1,
  }));

  const save = useMutation({
    mutationFn: () => channel ? updateChannel(channel.id, values) : createChannel(values),
    onSuccess: () => {
      toast.success(channel ? "渠道已更新" : "渠道已创建");
      onSaved();
      onOpenChange(false);
    },
    onError: (error) => toast.error("保存失败", {
      description: error instanceof ApiError ? error.message : "请稍后重试",
    }),
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader><DialogTitle>{channel ? "编辑渠道" : "新增渠道"}</DialogTitle></DialogHeader>
        <div className="grid gap-4">
          <div className="grid gap-2">
            <Label>渠道名称</Label>
            <Input value={values.name} onChange={(event) => setValues((current) => ({ ...current, name: event.target.value }))} placeholder="微信" />
          </div>
          <div className="grid gap-2">
            <Label>渠道编码</Label>
            <Input value={values.code} onChange={(event) => setValues((current) => ({ ...current, code: event.target.value }))} placeholder="wechat" />
          </div>
          <div className="grid gap-2">
            <Label>排序</Label>
            <Input type="number" min={0} value={values.sort} onChange={(event) => setValues((current) => ({ ...current, sort: Number(event.target.value) }))} />
          </div>
          <div className="flex items-center justify-between rounded-lg border p-3">
            <div>
              <Label>启用渠道</Label>
              <p className="text-muted-foreground mt-1 text-xs">停用后订单和内容将不能选择该渠道。</p>
            </div>
            <Switch
              checked={values.status === 1}
              onCheckedChange={(checked) => setValues((current) => ({ ...current, status: checked ? 1 : 0 }))}
              aria-label="启用渠道"
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
          <Button onClick={() => save.mutate()} disabled={save.isPending}>{save.isPending ? "保存中..." : "保存"}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
