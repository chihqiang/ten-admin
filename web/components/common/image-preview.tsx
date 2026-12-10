"use client";

import { useState } from "react";
import { ImageOff } from "lucide-react";

import { cn } from "@/lib/utils";

interface ImagePreviewProps {
  src?: string;
  alt: string;
  className?: string;
}

/** 后台图片预览：懒加载、失败兜底，不使用 Next Image 以兼容任意上传地址。 */
export function ImagePreview({ src, alt, className }: ImagePreviewProps) {
  const [failed, setFailed] = useState(false);
  if (!src) return null;
  if (failed) {
    return (
      <div className={cn("text-muted-foreground flex items-center justify-center rounded border border-dashed", className)}>
        <ImageOff className="size-5" />
        <span className="sr-only">{alt}加载失败</span>
      </div>
    );
  }
  return (
    // eslint-disable-next-line @next/next/no-img-element -- 后台预览需要兼容任意上传地址
    <img
      src={src}
      alt={alt}
      loading="lazy"
      decoding="async"
      className={cn("object-contain", className)}
      onError={() => setFailed(true)}
    />
  );
}
