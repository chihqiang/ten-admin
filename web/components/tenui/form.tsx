"use client";

/**
 * TenUI 协议表单弹窗。
 *
 * 根据 form 节点的 children 递归生成字段，统一处理默认值、可见条件、
 * 数值字段归一化和提交。
 */

import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { client, ApiError } from "@/lib/client";
import { uploadAttachment } from "@/api/attachments";
import { ImagePreview } from "@/components/common/image-preview";
import { ImageUploadButton } from "@/components/common/image-upload-button";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SearchableSelect } from "@/components/common/searchable-select";
import { TreeSelect } from "@/components/common/tree-select";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import type { TenUINode } from "@/components/tenui/types";

interface TenUIFormDialogProps {
  /** 是否打开弹窗。 */
  open: boolean;
  /** 打开状态变化。 */
  onOpenChange: (open: boolean) => void;
  /** 协议 form 节点。 */
  form: TenUINode;
  /** 编辑行；为空表示新增。 */
  row?: Record<string, unknown> | null;
  /** 新增时的预填值，例如父级 ID。 */
  preset?: Record<string, unknown>;
  /** 保存成功后的刷新回调。 */
  onSaved: () => void;
}

/** 协议表单弹窗。 */
export function TenUIFormDialog({ open, onOpenChange, form, row, preset, onSaved }: TenUIFormDialogProps) {
  const fields = (form.children ?? []).filter((field) => field.type !== "form");
  const [values, setValues] = useState<Record<string, unknown>>(() => initialValues(fields, row, preset));
  const save = useMutation({
    mutationFn: async () => {
      const payload: Record<string, unknown> = {};
      for (const field of fields) {
        const key = String(field.props?.field ?? "");
        const raw = values[key];
        if (field.props?.required && (raw === "" || raw == null)) {
          throw new Error(`请填写${String(field.props?.label ?? key)}`);
        }
        if (field.type === "datetime" && (raw === "" || raw == null)) {
          payload[key] = null;
          continue;
        }
        const numeric = field.type === "number" || typeof field.props?.default === "number";
        payload[key] = numeric && (raw === "" || raw == null) ? 0 : raw;
      }
      const createAPI = String(form.props?.createApi ?? "");
      const updateAPI = String(form.props?.updateApi ?? "");
      const path = row ? updateAPI.replace("{id}", String(row.id)) : createAPI;
      if (row) return client.put(normalize(path), payload);
      return client.post(normalize(path), payload);
    },
    onSuccess: () => {
      toast.success(row ? "保存成功" : "创建成功");
      onSaved();
      onOpenChange(false);
    },
    onError: (error) => toast.error("保存失败", {
      description: error instanceof ApiError ? error.message : error instanceof Error ? error.message : "请稍后重试",
    }),
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader><DialogTitle>{row ? "编辑" : "新增"}</DialogTitle></DialogHeader>
        <form
          onSubmit={(event) => {
            event.preventDefault();
            save.mutate();
          }}
        >
          <fieldset className="m-0 grid gap-4 border-0 p-0 sm:grid-cols-2" disabled={save.isPending}>
          {fields.filter((field) => isVisible(field, values)).map((field) => {
            const key = String(field.props?.field ?? "");
            const label = String(field.props?.label ?? key);
            const labelId = `tenui-field-${key.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
            return (
              <div
                key={key}
                role="group"
                aria-labelledby={labelId}
                className={field.type === "textarea" ? "grid gap-2 sm:col-span-2" : "grid gap-2"}
              >
                <Label id={labelId}>{label}{field.props?.required ? <span className="text-destructive"> *</span> : null}</Label>
                <FieldInput
                  field={field}
                  rowId={row?.id}
                  value={values[key]}
                  onChange={(value) => setValues((current) => ({ ...current, [key]: value }))}
                />
              </div>
            );
          })}
          </fieldset>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)} disabled={save.isPending}>取消</Button>
            <Button type="submit" disabled={save.isPending}>
              {save.isPending ? <Loader2 className="mr-1 size-4 animate-spin" /> : null}保存
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

/** 按字段类型渲染表单控件。 */
function FieldInput({ field, rowId, value, onChange }: { field: TenUINode; rowId?: unknown; value: unknown; onChange: (value: unknown) => void }) {
  const props = field.props ?? {};
  const optionsAPI = String(props.optionsApi ?? "");
  const [optionsPath] = useState(() => {
    if (!optionsAPI) return "";
    if (String(props.field ?? "") === "parentId" && rowId != null) {
      return `${optionsAPI}${optionsAPI.includes("?") ? "&" : "?"}excludeId=${encodeURIComponent(String(rowId))}`;
    }
    return optionsAPI;
  });
  const optionsQuery = useQuery({
    queryKey: ["protocol-options", optionsPath],
    queryFn: () => client.get<Array<{ label: string; value: string | number; parentId?: number }>>(normalize(optionsPath)),
    enabled: Boolean(optionsPath),
  });
  if (field.type === "switch") {
    return <Switch checked={Boolean(value)} onCheckedChange={(checked) => onChange(checked ? (props.onValue ?? true) : (props.offValue ?? false))} />;
  }
  if (field.type === "select") {
    const options = props.options as Array<{ label: string; value: string | number; parentId?: number }> | undefined;
    const dynamic = optionsQuery.data ?? options ?? [];
    const numeric = dynamic.some((option) => typeof option.value === "number");
    if (props.tree && numeric) {
      return (
        <TreeSelect
          value={Number(value) || 0}
          options={dynamic.map((option) => ({
            value: Number(option.value), label: option.label, parentId: option.parentId,
          }))}
          onChange={onChange}
          placeholder={String(props.placeholder ?? "请选择")}
          searchPlaceholder="搜索名称"
        />
      );
    }
    if (props.searchable && numeric) {
      return (
        <SearchableSelect
          value={Number(value) || 0}
          options={dynamic.map((option) => ({ value: Number(option.value), label: option.label }))}
          onChange={onChange}
          placeholder={String(props.placeholder ?? "请选择")}
        />
      );
    }
    return (
      <Select value={String(value ?? "") || undefined} onValueChange={(next) => onChange(numeric ? Number(next) : next)}>
        <SelectTrigger><SelectValue placeholder={String(props.placeholder ?? "请选择")} /></SelectTrigger>
        <SelectContent>{dynamic.map((option) => <SelectItem key={String(option.value)} value={String(option.value)}>{option.label}</SelectItem>)}</SelectContent>
      </Select>
    );
  }
  if (field.type === "textarea") {
    return <Textarea value={String(value ?? "")} onChange={(event) => onChange(event.target.value)} />;
  }
  if (field.type === "image") {
    return <ImageField value={String(value ?? "")} onChange={onChange} />;
  }
  if (field.type === "datetime") {
    return <Input type="datetime-local" value={toLocal(String(value ?? ""))} onChange={(event) => onChange(event.target.value ? new Date(event.target.value).toISOString() : "")} />;
  }
  return (
    <Input
      type={field.type === "number" ? "number" : "text"}
      value={String(value ?? "")}
      onChange={(event) => onChange(field.type === "number" ? Number(event.target.value) : event.target.value)}
      placeholder={String(props.placeholder ?? "")}
    />
  );
}

/** 表单图片上传与预览。 */
function ImageField({ value, onChange }: { value: string; onChange: (value: unknown) => void }) {
  const [uploading, setUploading] = useState(false);
  const upload = async (file: File) => {
    setUploading(true);
    try {
      const result = await uploadAttachment(file);
      onChange(result.url);
    } catch (error) {
      toast.error("图片上传失败", { description: error instanceof ApiError ? error.message : "请稍后重试" });
    } finally {
      setUploading(false);
    }
  };
  return (
    <div className="space-y-2">
      <ImagePreview src={value} alt="字段图片预览" className="max-h-32 rounded border" />
      <ImageUploadButton label="上传图片" uploading={uploading} onFile={(file) => void upload(file)} />
    </div>
  );
}

/** 合并行数据、预填值和字段默认值。 */
function initialValues(fields: TenUINode[], row?: Record<string, unknown> | null, preset?: Record<string, unknown>) {
  const values: Record<string, unknown> = {};
  for (const field of fields) {
    const key = String(field.props?.field ?? "");
    values[key] = row?.[key] ?? preset?.[key] ?? field.props?.default ?? (field.type === "switch" ? false : "");
  }
  return values;
}

/** 判断字段是否满足 visibleWhen 条件。 */
function isVisible(field: TenUINode, values: Record<string, unknown>) {
  const condition = field.props?.visibleWhen as { field?: string; equals?: unknown } | undefined;
  if (!condition?.field) return true;
  return String(values[condition.field] ?? "") === String(condition.equals ?? "");
}

function normalize(path: string) { return path.replace(/^\/+/, ""); }

function toLocal(value: string) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const offset = date.getTimezoneOffset() * 60000;
  return new Date(date.getTime() - offset).toISOString().slice(0, 16);
}
