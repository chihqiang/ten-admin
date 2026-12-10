"use client";

import { useCallback, useLayoutEffect, useRef, useState, type ClipboardEvent } from "react";
import { marked } from "marked";
import DOMPurify from "dompurify";
import TurndownService from "turndown";
import {
  Bold,
  Code2,
  Eye,
  Heading2,
  ImagePlus,
  Italic,
  Link2,
  List,
  ListOrdered,
  Loader2,
  Pencil,
  Quote,
} from "lucide-react";
import { toast } from "sonner";

import { ApiError } from "@/lib/client";
import { importImageFromRemote, uploadAttachment } from "@/api/attachments";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

// ---------------------------------------------------------------------------
// 类型
// ---------------------------------------------------------------------------

interface MarkdownEditorProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  minHeight?: number;
  /** 是否填满父容器，由父级控制高度。 */
  fill?: boolean;
  className?: string;
}

interface MarkdownToolbarProps {
  uploading: boolean;
  disabled: boolean;
  preview: boolean;
  onSurround: (prefix: string, suffix?: string) => void;
  onPrefixLine: (prefix: string) => void;
  onImage: () => void;
  onLink: () => void;
  onPreview: () => void;
}

interface MarkdownLinkDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  text: string;
  url: string;
  onTextChange: (value: string) => void;
  onURLChange: (value: string) => void;
  onSubmit: () => void;
}

// ---------------------------------------------------------------------------
// 编辑器
// ---------------------------------------------------------------------------

/** Markdown 编辑器：编辑/预览切换，支持图片上传和粘贴。 */
export function MarkdownEditor({ value, onChange, placeholder = "支持 Markdown 语法", minHeight = 80, fill = false, className }: MarkdownEditorProps) {
  // source 是编辑器内的 Markdown；对外仍通过 onChange 回传 HTML，兼容现有后端。
  const [source, setSource] = useState(() => htmlToMarkdown(value));
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const imageInputRef = useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = useState(false);
  const [linkOpen, setLinkOpen] = useState(false);
  const [linkURL, setLinkURL] = useState("");
  const [linkText, setLinkText] = useState("");
  const [mode, setMode] = useState<"edit" | "preview">("edit");

  // 非 fill 模式下按内容增长输入框，fill 模式由父容器和滚动区控制高度。
  const resizeTextarea = useCallback(() => {
    const textarea = textareaRef.current;
    if (!textarea) return;
    textarea.style.height = "auto";
    textarea.style.height = `${Math.max(textarea.scrollHeight, minHeight)}px`;
  }, [minHeight]);

  useLayoutEffect(() => {
    if (!fill && mode === "edit") resizeTextarea();
  }, [source, resizeTextarea, fill, mode]);

  const update = (next: string) => {
    setSource(next);
    onChange(markdownToHtml(next));
  };

  // 在选中文本两侧插入 Markdown 标记；没有选中时插入占位文本。
  const surround = (prefix: string, suffix = prefix, fallback = "文本") => {
    const textarea = textareaRef.current;
    if (!textarea) return;
    const start = textarea.selectionStart;
    const end = textarea.selectionEnd;
    const selected = source.slice(start, end) || fallback;
    update(source.slice(0, start) + prefix + selected + suffix + source.slice(end));
    requestAnimationFrame(() => {
      textarea.focus();
      textarea.setSelectionRange(start + prefix.length, start + prefix.length + selected.length);
    });
  };

  // 在当前行行首插入标题、列表或引用前缀。
  const prefixLine = (prefix: string) => {
    const textarea = textareaRef.current;
    if (!textarea) return;
    const start = source.lastIndexOf("\n", textarea.selectionStart - 1) + 1;
    update(source.slice(0, start) + prefix + source.slice(start));
    requestAnimationFrame(() => textarea.focus());
  };

  // 在当前光标处插入文本，并把光标移到插入内容之后。
  const insertText = (text: string) => {
    const textarea = textareaRef.current;
    if (!textarea) {
      update(`${source}${source.trim() ? "\n\n" : ""}${text}`);
      return;
    }
    const start = textarea.selectionStart;
    const end = textarea.selectionEnd;
    update(source.slice(0, start) + text + source.slice(end));
    requestAnimationFrame(() => {
      textarea.focus();
      textarea.setSelectionRange(start + text.length, start + text.length);
    });
  };

  // 上传本地图片或剪贴板图片文件，按 Markdown 图片语法插入。
  const uploadImages = async (files: File[]) => {
    if (files.length === 0) return;
    setUploading(true);
    try {
      const results = await mapWithLimit(files, 4, async (file) => (await uploadAttachment(file)).url);
      const urls = results.flatMap((result) => result.status === "fulfilled" ? [result.value] : []);
      const failed = results.filter((result) => result.status === "rejected");
      if (failed.length > 0) toast.warning(`${failed.length} 张图片上传失败`);
      if (urls.length > 0) insertText(urls.map((url) => `![](${url})`).join("\n"));
    } catch (error) {
      toast.error("图片上传失败", {
        description: error instanceof ApiError ? error.message : "请检查图片格式和大小",
      });
    } finally {
      setUploading(false);
    }
  };

  // 把粘贴 Markdown 中的 data:image 图片转存，并替换为附件地址。
  const uploadDataMarkdown = async (markdown: string) => {
    const matches = Array.from(markdown.matchAll(/!\[([^\]]*)\]\((data:image\/[^)]+)\)/gi));
    if (matches.length === 0) return;
    setUploading(true);
    try {
      const results = await mapWithLimit(matches, 4, async ([whole, alt, dataURL]) => {
        const file = dataURLToFile(dataURL, "pasted-image.png");
        if (!file) throw new Error("图片无法解析");
        return { whole, alt, url: (await uploadAttachment(file)).url };
      });
      let result = markdown;
      let failed = 0;
      for (const entry of results) {
        if (entry.status === "rejected") {
          failed += 1;
          continue;
        }
        result = result.replace(entry.value.whole, `![${entry.value.alt}](${entry.value.url})`);
      }
      if (failed > 0) toast.warning(`${failed} 张图片无法解析或上传，已保留原内容`);
      insertText(result);
    } catch (error) {
      toast.error("图片上传失败", {
        description: error instanceof ApiError ? error.message : "请检查图片格式和大小",
      });
    } finally {
      setUploading(false);
    }
  };

  // 把粘贴 Markdown 中的远程图片交给后端下载转存，失败时保留原地址。
  const uploadRemoteMarkdown = async (markdown: string) => {
    const matches = Array.from(markdown.matchAll(/!\[([^\]]*)\]\((https?:\/\/[^)]+)\)/gi));
    if (matches.length === 0) return;
    setUploading(true);
    try {
      const results = await mapWithLimit(matches, 4, async ([whole, alt, remoteURL]) => {
        const attachment = await importImageFromRemote(remoteURL);
        return { whole, alt, url: attachment.url };
      });
      let result = markdown;
      let failed = 0;
      for (const entry of results) {
        if (entry.status === "rejected") {
          failed += 1;
          continue;
        }
        result = result.replace(entry.value.whole, `![${entry.value.alt}](${entry.value.url})`);
      }
      if (failed > 0) toast.warning(`${failed} 张远程图片转存失败，已保留原地址`);
      insertText(result);
    } finally {
      setUploading(false);
    }
  };

  // 按优先级处理粘贴：图片文件 → HTML 内 data 图 → Markdown 图片地址。
  const handlePaste = (event: ClipboardEvent<HTMLTextAreaElement>) => {
    const imageFiles = Array.from(event.clipboardData.files).filter((file) => file.type.startsWith("image/"));
    if (imageFiles.length > 0) {
      event.preventDefault();
      void uploadImages(imageFiles);
      return;
    }

    const html = event.clipboardData.getData("text/html");
    if (html) {
      const dataImages = Array.from(new DOMParser().parseFromString(html, "text/html").querySelectorAll("img"))
        .map((image) => image.getAttribute("src") ?? "")
        .filter((src) => src.startsWith("data:image/"));
      if (dataImages.length > 0) {
        event.preventDefault();
        const files = dataImages.map((src, index) => dataURLToFile(src, `pasted-${index + 1}.png`));
        if (files.some((file) => file === null)) toast.warning("部分图片无法解析，已跳过");
        void uploadImages(files.filter((file): file is File => file !== null));
        return;
      }
    }

    const text = event.clipboardData.getData("text/plain");
    if (/!\[[^\]]*\]\(data:image\//i.test(text)) {
      event.preventDefault();
      void uploadDataMarkdown(text);
      return;
    }
    if (/!\[[^\]]*\]\(https?:\/\//i.test(text)) {
      event.preventDefault();
      void uploadRemoteMarkdown(text);
      return;
    }
    if (/!\[[^\]]*\]\((?!https?:|data:|\/uploads\/)[^)]+\)/i.test(text)) {
      toast.warning("检测到本地图片路径", {
        description: "浏览器不能读取本地文件，请重新上传图片或使用可访问的 URL。",
      });
    }
  };

  // 打开链接弹窗时保存当前选区文字，便于后续替换。
  const openLink = () => {
    const textarea = textareaRef.current;
    setLinkText(textarea ? source.slice(textarea.selectionStart, textarea.selectionEnd) : "");
    setLinkURL("");
    setLinkOpen(true);
  };

  // 插入 Markdown 链接；无选区时使用链接地址作为显示文字。
  const applyLink = () => {
    const url = linkURL.trim();
    if (!url) {
      toast.error("请输入链接地址");
      return;
    }
    const label = linkText.trim() || url;
    const textarea = textareaRef.current;
    if (!textarea) {
      update(`${source}[${label}](${url})`);
      setLinkOpen(false);
      return;
    }
    const start = textarea.selectionStart;
    const end = textarea.selectionEnd;
    const insert = `[${label}](${url})`;
    update(source.slice(0, start) + insert + source.slice(end));
    setLinkOpen(false);
    requestAnimationFrame(() => {
      textarea.focus();
      textarea.setSelectionRange(start + insert.length, start + insert.length);
    });
  };

  return (
    <>
      <div className={cn("relative overflow-hidden rounded-lg border", fill && "flex h-full min-h-0 flex-col", className)} aria-busy={uploading}>
        <MarkdownToolbar
          uploading={uploading}
          disabled={uploading}
          preview={mode === "preview"}
          onSurround={surround}
          onPrefixLine={prefixLine}
          onImage={() => imageInputRef.current?.click()}
          onLink={openLink}
          onPreview={() => setMode("preview")}
        />
        {uploading ? (
          <div className="bg-background/70 absolute inset-0 z-10 flex flex-col items-center justify-center gap-2 backdrop-blur-[1px]">
            <Loader2 className="text-muted-foreground size-5 animate-spin" />
            <span className="text-muted-foreground text-xs">图片处理中...</span>
          </div>
        ) : null}
        {/* 同一时间只渲染编辑或预览，避免左右分屏。 */}
        <div className={cn(fill ? "min-h-0 flex-1" : "")}>
          {mode === "edit" ? (
            <textarea
              ref={textareaRef}
              value={source}
              onChange={(event) => update(event.target.value)}
              onPaste={handlePaste}
              disabled={uploading}
              placeholder={placeholder}
              className={cn(
                "border-input w-full border-0 p-4 font-mono text-sm outline-none",
                fill ? "h-full min-h-0 resize-none overflow-y-auto" : "resize-none overflow-hidden",
              )}
              style={fill ? undefined : { minHeight: `${minHeight}px` }}
              spellCheck={false}
            />
          ) : (
            <div className={cn("flex flex-col", fill && "h-full")}>
              <div className="flex items-center justify-between border-b px-3 py-2">
                <span className="text-muted-foreground text-xs">预览</span>
                <Button type="button" variant="outline" size="sm" onClick={() => setMode("edit")}>
                  <Pencil className="size-3.5" /> 继续编辑
                </Button>
              </div>
              <div
                className={cn(
                  "prose prose-sm max-w-none p-4 [&_img]:max-h-80 [&_img]:max-w-full [&_img]:rounded-md [&_img]:object-contain",
                  fill ? "min-h-0 flex-1 overflow-y-auto" : "overflow-auto",
                )}
                style={fill ? undefined : { minHeight: `${minHeight}px` }}
                dangerouslySetInnerHTML={{ __html: markdownToHtml(source) }}
              />
            </div>
          )}
        </div>
      </div>
      <input
        ref={imageInputRef}
        type="file"
        accept="image/*"
        className="hidden"
        onChange={(event) => {
          const file = event.target.files?.[0];
          event.target.value = "";
          if (file) void uploadImages([file]);
        }}
      />
      <MarkdownLinkDialog
        open={linkOpen}
        onOpenChange={setLinkOpen}
        text={linkText}
        url={linkURL}
        onTextChange={setLinkText}
        onURLChange={setLinkURL}
        onSubmit={applyLink}
      />
    </>
  );
}

// ---------------------------------------------------------------------------
// 工具栏
// ---------------------------------------------------------------------------

function MarkdownToolbar({ uploading, disabled, preview, onSurround, onPrefixLine, onImage, onLink, onPreview }: MarkdownToolbarProps) {
  return (
    <div className="bg-muted/40 flex flex-wrap items-center gap-0.5 border-b p-1.5">
      <ToolButton disabled={disabled} label="加粗" icon={Bold} onClick={() => onSurround("**")} />
      <ToolButton disabled={disabled} label="斜体" icon={Italic} onClick={() => onSurround("*")} />
      <ToolButton disabled={disabled} label="二级标题" icon={Heading2} onClick={() => onPrefixLine("## ")} />
      <ToolButton disabled={disabled} label="无序列表" icon={List} onClick={() => onPrefixLine("- ")} />
      <ToolButton disabled={disabled} label="有序列表" icon={ListOrdered} onClick={() => onPrefixLine("1. ")} />
      <ToolButton disabled={disabled} label="引用" icon={Quote} onClick={() => onPrefixLine("> ")} />
      <ToolButton disabled={disabled} label="行内代码" icon={Code2} onClick={() => onSurround("`")} />
      <ToolButton disabled={disabled} label="链接" icon={Link2} onClick={onLink} />
      <ToolButton disabled={disabled} label={uploading ? "上传中..." : "上传图片"} icon={ImagePlus} onClick={onImage} />
      <div className="bg-border mx-1 h-5 w-px" />
      <button
        type="button"
        className={cn("hover:bg-muted inline-flex h-8 items-center gap-1 rounded-md px-2 text-xs disabled:cursor-not-allowed disabled:opacity-50", preview && "bg-muted")}
        disabled={disabled}
        onClick={onPreview}
      >
        <Eye className="size-3.5" /> 预览
      </button>
    </div>
  );
}

function ToolButton({ label, icon: Icon, disabled, onClick }: { label: string; icon: typeof Bold; disabled?: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      className="hover:bg-muted inline-flex size-8 items-center justify-center rounded-md disabled:cursor-not-allowed disabled:opacity-50"
      disabled={disabled}
      title={label}
      aria-label={label}
      onMouseDown={(event) => event.preventDefault()}
      onClick={onClick}
    >
      {Icon === ImagePlus && label === "上传中..." ? <Loader2 className="size-4 animate-spin" /> : <Icon className="size-4" />}
    </button>
  );
}

// ---------------------------------------------------------------------------
// 链接弹窗
// ---------------------------------------------------------------------------

function MarkdownLinkDialog({ open, onOpenChange, text, url, onTextChange, onURLChange, onSubmit }: MarkdownLinkDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader><DialogTitle>插入链接</DialogTitle></DialogHeader>
        <div className="grid gap-3">
          <Input autoFocus value={text} onChange={(event) => onTextChange(event.target.value)} placeholder="链接文字" />
          <Input value={url} onChange={(event) => onURLChange(event.target.value)} placeholder="https://example.com" onKeyDown={(event) => { if (event.key === "Enter") onSubmit(); }} />
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>取消</Button>
          <Button type="button" onClick={onSubmit}>插入</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

// 分批并发执行，保持结果顺序；避免一次性打满上传接口。
async function mapWithLimit<T, R>(items: T[], limit: number, task: (item: T, index: number) => Promise<R>) {
  const results: PromiseSettledResult<R>[] = new Array(items.length);
  let cursor = 0;
  const workers = Array.from({ length: Math.min(limit, items.length) }, async () => {
    while (true) {
      const index = cursor;
      cursor += 1;
      if (index >= items.length) return;
      try {
        results[index] = { status: "fulfilled", value: await task(items[index], index) };
      } catch (reason) {
        results[index] = { status: "rejected", reason };
      }
    }
  });
  await Promise.all(workers);
  return results;
}

// ---------------------------------------------------------------------------
// Markdown 转换
// ---------------------------------------------------------------------------

/** 把剪贴板里的 data:image 转成上传文件，支持 base64 和百分号编码。 */
function dataURLToFile(dataURL: string, filename: string): File | null {
  try {
    const match = /^data:([^;,]+)((?:;[^,]*)?),(.*)$/s.exec(dataURL);
    if (!match) return null;
    const mime = match[1] || "image/png";
    const content = match[3];
    const binary = /;base64/i.test(match[2])
      ? atob(content.replace(/\s/g, ""))
      : decodeURIComponent(content);
    const buffer = new ArrayBuffer(binary.length);
    const bytes = new Uint8Array(buffer);
    for (let index = 0; index < binary.length; index += 1) bytes[index] = binary.charCodeAt(index);
    return new File([buffer], filename, { type: mime });
  } catch {
    return null;
  }
}

/** HTML 转 Markdown，兼容历史富文本内容。 */
function htmlToMarkdown(value: string) {
  if (!value.trim()) return "";
  if (typeof window === "undefined") return value;
  if (!/<\/?[a-z][\s\S]*>/i.test(value)) return value;
  try {
    return new TurndownService({ headingStyle: "atx", codeBlockStyle: "fenced" }).turndown(value);
  } catch {
    return value;
  }
}

/** Markdown 转清洗后的 HTML；空内容返回空字符串。 */
export function markdownToHtml(markdown: string) {
  if (!markdown.trim()) return "";
  if (typeof window === "undefined") return "";
  return DOMPurify.sanitize(marked.parse(markdown, { gfm: true, breaks: true }) as string);
}

/** 从 Markdown 中去掉标记，用于列表摘要。 */
export function plainMarkdownText(markdown: string | undefined) {
  if (!markdown) return "";
  return markdown
    .replace(/!\[[^\]]*\]\([^)]*\)/g, "")
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
    .replace(/[#>*_`~-]/g, "")
    .replace(/\s+/g, " ")
    .trim();
}
