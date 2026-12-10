"use client";

import { useRef } from "react";
import type { ReactNode } from "react";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";

/** 图片 MIME 类型选项。 */
export interface MimeOption {
  value: string;
  label: string;
}

/** 允许上传的图片类型，与后端 storage.allowedTypes 的默认值保持一致。 */
export const MIME_OPTIONS: readonly MimeOption[] = [
  { value: "image/jpeg", label: "JPEG" },
  { value: "image/png", label: "PNG" },
  { value: "image/gif", label: "GIF" },
  { value: "image/webp", label: "WebP" },
];

/** 图片上传控件接受的 MIME 类型字符串。 */
export const IMAGE_UPLOAD_ACCEPT = MIME_OPTIONS.map((option) => option.value).join(",");

/** 单张图片上传大小上限（5MB）。 */
export const MAX_IMAGE_UPLOAD_BYTES = 5 * 1024 * 1024;

const DEFAULT_UPLOAD_HINT = "支持 JPG、PNG、GIF、WebP，最大 5MB";

interface ImageUploadButtonProps {
  /** 校验通过后的文件回调。 */
  onFile: (file: File) => void;
  /** 按钮文案。 */
  label: string;
  /** 上传中状态。 */
  uploading?: boolean;
  /** 按钮左侧图标。 */
  icon?: ReactNode;
  /** 是否禁用。 */
  disabled?: boolean;
  /** 按钮尺寸。 */
  size?: "default" | "sm";
  /** 按钮样式。 */
  variant?: "default" | "outline" | "ghost";
  /** 外层按钮样式。 */
  className?: string;
  /** 按钮下方提示；传空字符串可隐藏。 */
  hint?: string;
}

/** 通用图片上传按钮：内置文件选择、类型和大小校验。 */
export function ImageUploadButton({
  onFile, label, uploading, icon, disabled, size = "sm", variant = "default", className,
  hint = DEFAULT_UPLOAD_HINT,
}: ImageUploadButtonProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  const handleFile = (file: File | undefined) => {
    if (!file) return;
    if (!MIME_OPTIONS.some((option) => option.value === file.type)) {
      toast.error("文件类型不支持", { description: "请选择 JPG、PNG、GIF 或 WebP 图片。" });
      return;
    }
    if (file.size > MAX_IMAGE_UPLOAD_BYTES) {
      toast.error("文件过大", { description: "图片不能超过 5MB。" });
      return;
    }
    onFile(file);
  };

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        size={size}
        variant={variant}
        className={className}
        disabled={disabled || uploading}
        onClick={() => inputRef.current?.click()}
      >
        {uploading ? <Loader2 className="size-4 animate-spin" /> : icon}
        {uploading ? "上传中..." : label}
      </Button>
      <input
        ref={inputRef}
        type="file"
        accept={IMAGE_UPLOAD_ACCEPT}
        className="hidden"
        onChange={(event) => {
          handleFile(event.target.files?.[0]);
          event.target.value = "";
        }}
      />
      {hint ? <span className="text-muted-foreground text-xs">{hint}</span> : null}
    </div>
  );
}
